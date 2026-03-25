// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

import (
	"bytes"
	"context"
	"debug/elf"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"modernc.org/ace/lib"
	"modernc.org/cc/v4"
	"modernc.org/libqbe"
	"modernc.org/token"
)

// # Injecting position info into the .s file, used when the -g option is present
//
// The compiler inserts invalid lines into the QBE SSA. The line begins with a
// '!' character. After the SSA is complete, it is post-processed. The lines starting
// with '!' are transformed to
//
//	storew <num>, $__qbe_directive
//
// Where <num> is a number assigned to the content of the original,
// '!'-starting line with the prefix '!' stripped. Additionally a definition
//
//	data $__qbe_directive = { w 0 }
//
// is inserted somewhere into the post processed SSA. This is expected to force
// a sequence point in the final assembly, something like
//
//	mov dword [__qbe_directive], 1234
//
// After QBE transforms the SSA into an assembler, the assembler is
// post-processed as well.  Now we replace all lines that assign a constant
// number into __qbe_directive by the original '!'-prefixed line without the '!'. The intended
// use looks like this - compiler initial output:
//
//		%3 =w add %1, %2 # some previous SSA code
//	!.file 1 "foo.c"
//	!.loc 1 42
//		storew %3, $bar # code for foo.c:42 starts here.
//
// Post processed SSA becomes:
//
//		%3 =w add %1, %2 # some previous SSA code
//		storew 0, $__qbe_directive
//		storew 1, $__qbe_directive
//		storew %3, $bar # code for foo.c:42 starts here.
//
// And the assembler file will be something like:
//
//		add eax, ecx
//		mov dword [__qbe_directive], 0
//		mov dword [__qbe_directive], 1
//		mov dword [bar], eax
//
// And the final post processing produces:
//
//		add eax, ecx
//	.file 1 "foo.c"
//	.loc 1 42
//		mov dword [bar], eax
//
// The actual code can skip/join some of the steps. The description above
// defines only concept of the semantics, not the implementation.

// Compiler input.
type compilerFile struct {
	base    string // from 'name'
	in      []byte // nil: read from disk
	inType  fileType
	name    string
	out     any // string: disk file name
	outType fileType
	outSSA  []byte // Original, uncompressed SSA kept in memory for LTO
}

type complit struct {
	n        *cc.PostfixExpression // case cc.PostfixExpressionComplit: // '(' TypeName ')' '{' InitializerList ',' '}'
	variable *staticVar
}

// Translation unit context
type tux struct {
	ast              *cc.AST
	buf              // QBE SSA
	complexT         cc.Type
	complexfT        cc.Type
	complexlT        cc.Type
	complits         []*complit
	directives       map[string]int
	file             *compilerFile
	files            map[string]int // .file num path
	fn               *fnx
	fnCosts          map[*cc.Declarator]int // when in (0, maxInlineCost), -1: forced inline (static inline in header)
	inlineFns        map[*cc.Declarator]*cc.FunctionDefinition
	int128           cc.Type
	loopDepth        int
	nextID           int
	renameStatic     map[string]string
	strings          map[string]string // value: name
	t                *Task
	typeID2Name      map[string]string // id: name
	typesByID        map[string]*qtype // id: qtype
	typesByName      map[string]*qtype // name: qtype
	typesInDeclOrder []string          // name: qtype
	uid              uint32
	uint128          cc.Type
	unsupportedTypes map[cc.Type]bool
	vaListSize       int64
	variables        variables
	wordSize         int64
	wordTag          string

	failed      bool
	needAtomics bool
}

func (t *Task) newTux(ast *cc.AST, file *compilerFile) (r *tux) {
	file.base = filepath.Base(file.name)
	r = &tux{
		ast:          ast,
		directives:   map[string]int{},
		file:         file,
		files:        map[string]int{},
		fnCosts:      map[*cc.Declarator]int{},
		inlineFns:    map[*cc.Declarator]*cc.FunctionDefinition{},
		renameStatic: map[string]string{},
		t:            t,
		typeID2Name:  map[string]string{},
		typesByID:    map[string]*qtype{},
		typesByName:  map[string]*qtype{},
		uid:          t.uuidNew(),
		wordSize:     t.wordSize,
		wordTag:      t.wordTag,
	}
	for _, v := range ast.Scope.Nodes {
		for _, w := range v {
			switch x := w.(type) {
			case *cc.Declarator:
				if x.IsTypename() { // typedef int i;
					if x.Name() == "__builtin_va_list" {
						r.vaListSize = x.Type().Size()
					}
					break
				}

				if r.isUnsupportedType(x.Type()) && !x.IsExtern() {
					r.err(x, "unsupported type: %s", x.Type())
				}
				r.variables.register(x, nil, r, 0)
			case *cc.FunctionDefinition:
				r.variables.register(x.Declarator, nil, r, 0)
			case *cc.StructOrUnionSpecifier:
				nm := x.Token.SrcStr()
				t := x.Type()
				switch nm {
				case "__qbe_complex":
					r.complexT = t
				case "__qbe_complexf":
					r.complexfT = t
				case "__qbe_complexl":
					r.complexlT = t
				case "__qbe_int128":
					r.int128 = t
				case "__qbe_uint128":
					r.uint128 = t
				default:
					continue
				}

				r.registerQType(x, nm, t)
			}
		}
	}
	for n := ast.TranslationUnit; n != nil; n = n.TranslationUnit {
		switch ed := n.ExternalDeclaration; ed.Case {
		case cc.ExternalDeclarationFuncDef:
			d := ed.FunctionDefinition.Declarator
			if d.IsInline() {
				// trc("%v: %q forced", d.Position(), d.Name())
				r.fnCosts[d] = -1
				break
			}

			if cost := r.estimateAstCost(ed.FunctionDefinition); cost > 0 && cost <= maxInlineCost {
				r.fnCosts[ed.FunctionDefinition.Declarator] = cost
			}
		case cc.ExternalDeclarationDecl: // Declaration
			switch decl := ed.Declaration; decl.Case {
			case cc.DeclarationDecl: // DeclarationSpecifiers InitDeclaratorList AttributeSpecifierList ';'
				switch {
				case decl.InitDeclaratorList == nil:
					if decl.DeclarationSpecifiers != nil {
						r.registerQType(decl, "", decl.DeclarationSpecifiers.Type())
					}
				default:
					nm := ""
					d := decl.InitDeclaratorList.InitDeclarator.Declarator
					if d.IsTypename() {
						nm = d.Name()
					}
					r.registerQType(decl, nm, decl.DeclarationSpecifiers.Type())
				}
			case cc.DeclarationAuto: // "__auto_type" Declarator '=' Initializer ';'
				r.registerQType(decl, "", decl.Declarator.Type())
			}
		}
	}
	return r
}

func (c *tux) registerQType(n cc.Node, nm string, t cc.Type) {
	for {
		if t.Size() == 0 {
			c.err(n, "unsupported type: %s", t)
			return
		}

		switch x := t.Undecay().(type) {
		case *cc.ArrayType:
			t = x.Elem()
			continue
		case *cc.PointerType:
			t = x.Elem()
			continue
		case *cc.StructType:
			qt := c.newQtype(n, t)
			id := qt.id()
			if c.typesByID[id] == nil {
				if nm == "" {
					nm = fmt.Sprintf("__qbe_type%v", c.id())
				}
				c.typesByID[id] = &qt
				c.typesByName[nm] = &qt
				c.typesInDeclOrder = append(c.typesInDeclOrder, nm)
				c.typeID2Name[id] = nm
			}
		case *cc.UnionType:
			qt := c.newQtype(n, t)
			id := qt.id()
			if c.typesByID[id] == nil {
				if nm == "" {
					nm = fmt.Sprintf("__qbe_type%v", c.id())
				}
				c.typesByID[id] = &qt
				c.typesByName[nm] = &qt
				c.typesInDeclOrder = append(c.typesInDeclOrder, nm)
				c.typeID2Name[id] = nm
			}
		}
		return
	}
}

func (c *tux) isVLA(t cc.Type) (r bool) {
	switch x := t.Undecay().(type) {
	case *cc.ArrayType:
		if x.SizeExpression() != nil && x.SizeExpression().Value() == nil {
			return true
		}
	}
	return false
}

func (c *tux) isUnsupportedType(t cc.Type) (r bool) {
	t = c.normalizeType(t)
	r, ok := c.unsupportedTypes[t]
	if ok {
		return r
	}

	switch x := t.(type) {
	case *cc.ArrayType:
		r = x.Len() < 0 || c.isUnsupportedType(x.Elem()) || c.isVLA(x)
	case *cc.StructType:
		for i := 0; i < x.NumFields(); i++ {
			f := x.FieldByIndex(i)
			if f.IsFlexibleArrayMember() {
				if c.isUnsupportedType(f.Type().(*cc.ArrayType).Elem()) {
					r = true
					break
				}

				continue
			}

			if c.isUnsupportedType(f.Type()) {
				r = true
				break
			}
		}
	case *cc.UnionType:
		for i := 0; i < x.NumFields(); i++ {
			if c.isUnsupportedType(x.FieldByIndex(i).Type()) {
				r = true
				break
			}
		}
	default:
		switch t.Kind() {
		case
			cc.ComplexChar,
			cc.ComplexDouble,
			cc.ComplexFloat,
			cc.ComplexFloat16,
			cc.ComplexInt,
			cc.ComplexLong,
			cc.ComplexLongDouble,
			cc.ComplexLongLong,
			cc.ComplexShort,
			cc.ComplexUInt,
			cc.ComplexUShort,
			cc.Decimal128,
			cc.Decimal32,
			cc.Decimal64,
			cc.Float128,
			cc.Float128x,
			cc.Float16,
			cc.Float32,
			cc.Float32x,
			cc.Float64,
			cc.Float64x:

			r = true
		case cc.Int128, cc.UInt128:
			// ok
		}

		if t.VectorSize() > 0 {
			r = true
		}
	}
	if c.unsupportedTypes == nil {
		c.unsupportedTypes = map[cc.Type]bool{}
	}
	if t.Align() < 0 /* || t.Align() > 8 */ || t.Size() < 0 {
		r = true
	}
	c.unsupportedTypes[t] = r
	return r
}

func (c *tux) sizeof(n cc.Node, t cc.Type) int64 {
	if c.isUnsupportedType(t) {
		if n != nil {
			c.err(n, "unsupported type: %s", t)
			return 1
		}
	}

	return t.Size()
}

func (c *tux) err(n cc.Node, s string, args ...any) {
	// trc("%s\n%s", fmt.Sprintf(s, args...), debug.Stack())
	c.failed = true
	c.t.err(n, s, args...)
}

// define a new temp var, return its name
func (c *tux) temp(s string, args ...any) (r string) {
	s = fmt.Sprintf(s, args...)
	var id int
	switch fn := c.fn; {
	case fn != nil:
		switch {
		case strings.HasPrefix(s, "w"):
			id = fn.tempsW.get(fn)
		case strings.HasPrefix(s, "l"):
			id = fn.tempsL.get(fn)
		case strings.HasPrefix(s, "s"):
			id = fn.tempsS.get(fn)
		case strings.HasPrefix(s, "d"):
			id = fn.tempsD.get(fn)
		default:
			id = fn.id()
		}
	default:
		id = c.id()
	}
	r = fmt.Sprintf("%%.%v", id)
	c.w("\t%s =%s", r, s)
	return r
}

func (c *tux) variable(n cc.Node) (d *cc.Declarator, v variable) {
	// defer func() {
	// 	trc("%v: %s %T -> %p %v (fn=%p)", n.Position(), cc.NodeSource(n), n, d, v, c.fn)
	// }()
	switch x := n.(type) {
	case *cc.Declarator:
		d = x
	case cc.ExpressionNode:
		if d = c.declaratorOf(x); d != nil {
			n = d
		}
	case *cc.JumpStatement:
		return d, c.fn.variables[n]
	default:
		c.err(n, "internal error: %T", x)
		return
	}
	switch {
	case c.fn != nil:
		return d, c.fn.variables[n]
	default:
		return d, c.variables[n]
	}
}

func (c *tux) translationUnit(n *cc.TranslationUnit) (ok bool) {
	for ; n != nil; n = n.TranslationUnit {
		c.externalDeclaration(n.ExternalDeclaration)
	}
	if c.failed {
		return false
	}

	var a []string
	for k := range c.strings {
		a = append(a, k)
	}
	sort.Strings(a)
	c.w("\n")
	for _, k := range a {
		c.w("data %s = align 1 { %s }\n", c.strings[k], c.safeString(k))
	}
	return true
}

func (c *tux) safeString(s string) (r string) {
	var parts []string
	for i := 0; i < len(s); i++ {
		parts = append(parts, fmt.Sprintf("b %v", s[i]))
	}
	return strings.Join(parts, ", ")
}

func (c *tux) directive(s string, args ...any) {
	s = fmt.Sprintf(s, args...)
	id, ok := c.directives[s]
	if !ok {
		id = len(c.directives)
		c.directives[s] = id
	}
	c.w("\tstorew %v, $__qbe_directive_%[1]v.%x\n", id, c.uid)
}

func (c *tux) pos(n cc.Node) {
	if !c.t.g || n == nil || c.fn == nil {
		return
	}

	p := n.Position()
	fn := p.Filename
	id, ok := c.files[fn]
	if !ok {
		id = len(c.files) + 1
		c.files[fn] = id
	}
	c.directive(".file %v %q", id, fn)
	c.directive(".loc %v %v %v", id, p.Line, p.Column)
}

func (c *tux) id() (r int) {
	r = c.nextID
	c.nextID++
	return r
}

func (c *tux) addString(s string) (r string) {
	if c.strings == nil {
		c.strings = map[string]string{}
	}
	if r = c.strings[s]; r == "" {
		r = fmt.Sprintf("$\".ts.%x.%d\"", c.uid, c.id())
		c.strings[s] = r
	}
	return r
}

// inputTypeC, inputTypeH
func (t *Task) sourcesFor(file *compilerFile) (r []cc.Source, err error) {
	r = []cc.Source{
		{Name: "<predefined>", Value: t.cfg.Predefined + predefined},
		{Name: "<builtin>", Value: builtin},
	}
	if len(t.optD)+len(t.optU) != 0 {
		r = append(r, cc.Source{Name: "<command-line>", Value: buildDefs(t.optD, t.optU)})
	}
	var v any
	if file.in != nil {
		v = file.in
	}
	return append(r, cc.Source{Name: file.name, Value: v}), nil
}

var (
	__builtin_ = []byte("$\"__builtin_")
	__qbe__    = []byte("__qbe__")
	dlr        = []byte("$\"")
)

func (t *Task) shouldEmbedSSA() bool {
	// Keep SSA if explicitly requested (Go ABI0) OR if we are compiling for LTO
	return t.keepSSA || t.lto
}

func (t *Task) asmFile(in string, c *tux) (err error) {
	ssa := bytes.TrimSpace(c.b.Bytes())
	strippedNm := stripExtCH(in)
	fn := strippedNm + ".ssa"
	var asm buf
	if t.shouldEmbedSSA() {
		c.file.outSSA = ssa // Keep a copy in memory for the linker!
		var enc bytes.Buffer
		if _, _, err := ace.Compress(&enc, bytes.NewBuffer(ssa)); err != nil {
			return err
		}

		asm.w(".section %s, \"\", @progbits\n", ssaSection)
		asm.w(".global .%s_start\n", ssaSection)
		asm.w(".global .%s_end\n", ssaSection)
		asm.w(".global .%s_size\n\n", ssaSection)
		asm.w("%s_start:\n", ssaSection)
		b := enc.Bytes()
		asm.w("\t.ascii \"%x\\x00\"\n", len(b))
		for len(b) != 0 {
			n := min(16, len(b))
			asm.w("\t.byte ")
			for i, v := range b[:n] {
				if i != 0 {
					asm.w(", ")
				}
				asm.w("%#02x", v)
			}
			asm.w("\n")
			b = b[n:]
		}
		asm.w("%s_end:\n", ssaSection)
		asm.w("\n.set %s_size, %[1]s_end - %[1]s_start\n\n", ssaSection)
	}

	// If LTO is active and fat objects are disabled, we create a "slim" object.
	// This means we SKIP generating actual machine code via libqbe.
	switch {
	case t.lto && !t.fatLTOObjects:
		// Do nothing else! The assembly file will ONLY contain the .qbecc_ssa section.
	default:
		// Normal compilation or Fat LTO object
		cb := c.b.Bytes()
		cb = bytes.ReplaceAll(cb, __builtin_, dlr)
		cb = bytes.ReplaceAll(cb, __qbe__, nil)
		if err := libqbe.Main(t.target, fn, bytes.NewReader(cb), &asm.b, nil); err != nil {
			return err
		}

		if c.needAtomics {
			asm.w("\n%s\n", atomicAsm)
		}
	}

	fn = strippedNm + ".s"
	if len(c.directives) != 0 {
		x := map[int]string{}
		for k, v := range c.directives {
			x[v] = k
		}
		a := strings.Split(asm.b.String(), "\n")
		asm.b.Reset()
		for i, v := range a {
			const tag = "__qbe_directive_"
			if ix := strings.Index(v, tag); ix > 0 {
				// amd64: movl $0, __qbe_directive_0.642fa51b(%rip)

				// arm64: adrp    x2, __qbe_directive_0.642fa51b
				// arm64: add     x2, x2, #:lo12:__qbe_directive_0.642fa51b

				prefix := v[:ix+len(tag)-1]
				v = v[len(prefix)+1:]
				ix = strings.IndexByte(v, '.')
				if ix < 0 {
					continue
				}
				num := v[:ix]
				suffix := v[len(num):]

				n, err := strconv.ParseUint(num, 10, 32)
				if err != nil {
					continue
				}

				s := x[int(n)]
				a[i] = fmt.Sprintf("%s%s\n%s", prefix, suffix, s)
				if strings.HasPrefix(s, ".file") {
					delete(x, int(n))
				}
			}
		}
		asm.b.WriteString(strings.Join(a, "\n"))
	}
	if err = os.WriteFile(fn, asm.b.Bytes(), 0660); err != nil {
		return err
	}

	c.file.out = fn
	c.file.outType = fileHostAsm
	return nil
}

// inputTypeC, inputTypeH
func (t *Task) compileOne(in *compilerFile) bool {
	srcs, err := t.sourcesFor(in)
	if err != nil {
		t.err(fileNode(in.name), "%v", err)
		return false
	}

	if t.optE {
		if err := cc.Preprocess(t.cfg, srcs, t.options.Stdout); err != nil {
			t.err(fileNode(in.name), "%v", err)
		}
		return false
	}

	ast, err := cc.Translate(t.cfg, srcs)
	if err != nil {
		t.err(fileNode(in.name), "%v", err)
		return false
	}

	c := t.newTux(ast, in)
	if c.failed {
		return false
	}

	c.w("%s", t.ssaHeader)
	c.emitTypes()
	if !c.translationUnit(ast.TranslationUnit) {
		return false
	}

	c.emitComplits()
	if len(c.directives) != 0 {
		c.w("\ndata $__qbe_directive.%x = { w 0 }\n", c.uid)
	}
	if t.dumpSSA {
		fmt.Fprintf(os.Stderr, "# ==== SSA\n%s", c.buf.b.Bytes())
	}
	if err = t.asmFile(in.name, c); err != nil {
		t.err(fileNode(in.name), "%v", err)
		return false
	}

	return !c.failed
}

func (c *tux) emitComplits() {
	for len(c.complits) != 0 {
		l := c.complits[0]
		c.complits = c.complits[1:]
		c.w("\ndata %s = align %d {\n", l.variable.name, l.n.Type().Align())
		c.initializerList(l.n.InitializerList, l.variable, l.n.TypeName.Type())
		c.w("}\n")
	}
}

func (c *tux) emitTypes() {
	for _, v := range c.typesInDeclOrder {
		c.emitType(v)
	}
}

func (c *tux) emitType(nm string) {
	t := *c.typesByName[nm]
	if len(t) == 0 {
		return
	}

	c.w("type :%s = {\n", nm)
	for _, f := range t {
		switch {
		case f.count != 1:
			c.w("\t%s %v,\n", f.tag, f.count)
		default:
			c.w("\t%s,\n", f.tag)
		}
	}
	c.w("}\n\n")
}

func (t *Task) compile() (ok bool) {
	var fail atomic.Bool

	defer t.recover(&fail)

	for _, v := range t.compilerFiles {
		if fail.Load() {
			break
		}

		t.linkerObjects = append(t.linkerObjects, t.newLinkerObject(v))
		switch v.inType {
		case fileC, fileH:
			t.parallel.exec(func() {
				defer t.recover(&fail)
				if !t.compileOne(v) {
					fail.Store(true)
				}
			})
		case fileQbeSSA:
			b, err := os.ReadFile(v.name)
			if err != nil {
				t.err(fileNode(v.name), "%v", err)
				fail.Store(true)
				return false
			}

			c := &tux{file: v}
			c.b.Write(b)
			if err := t.asmFile(v.name, c); err != nil {
				t.err(fileNode(v.name), "%v", err)
				fail.Store(true)
				return false
			}
		case fileELF:
			if t.optE {
				break
			}

			if !t.goabi0 {
				v.outType = fileELF
				break
			}

			t.parallel.exec(func() {
				ssa, err := t.ssaFromELF(v.name)
				if err != nil {
					t.err(fileNode(v.name), "%s", err.Error())
					fail.Store(true)
					return
				}

				var a []byte
				for _, w := range ssa {
					a = append(a, w...)
				}
				v.out = a
				v.outType = fileQbeSSA
			})
		case fileLib:
			// pass through
		default:
			t.err(fileNode(v.name), "unexpected file type")
			fail.Store(true)
		}
	}
	t.parallel.wait()
	return !fail.Load()
}

func (t *Task) ssaFromELF(fn string) (b [][]byte, err error) {
	f, err := elf.Open(fn)
	if err != nil {
		return nil, fmt.Errorf("error opening ELF file: %v", err)
	}

	defer f.Close()

	section := f.Section(ssaSection)
	if section == nil {
		return nil, fmt.Errorf("%v: section %s not found in", fn, ssaSection)
	}

	r := section.Open()
	if r == nil {
		return nil, fmt.Errorf("%v: could not open %s section for reading", fn, ssaSection)
	}

	data, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%v: error reading %s section content: %v", fn, ssaSection, err)
	}

	for len(data) != 0 {
		z := bytes.IndexByte(data, 0)
		if z < 0 {
			return nil, fmt.Errorf("%v: error parsing %s section content: %v", fn, ssaSection, err)
		}

		s := string(data[:z])
		data = data[z+1:]
		n, err := strconv.ParseUint(s, 16, 31)
		if err != nil {
			return nil, fmt.Errorf("%v: %s: error parsing hex value %q: %v", fn, ssaSection, s, err)
		}

		var w bytes.Buffer
		if _, _, err := ace.Decompress(&w, bytes.NewReader(data[:n])); err != nil {
			return nil, fmt.Errorf("%v: %s: error decompressing SSA: %v", fn, ssaSection, err)
		}

		data = data[n:]
		b = append(b, w.Bytes())
	}
	return b, nil
}

type tooManyErrors struct{}

func (tooManyErrors) Error() string {
	return "too many errors"
}

type posErr struct {
	token.Position
	Err error
}

func (e *posErr) Error() string {
	return fmt.Sprintf("%v: %v", e.Position, e.Err)
}

type errList struct {
	sync.Mutex
	errs  []*posErr
	nodes map[cc.Node]struct{}

	extendedErrors bool
}

func (e *errList) Error() string {
	e.Lock()

	defer e.Unlock()

	var a []string
	for _, v := range e.errs {
		switch {
		case e.extendedErrors:
			a = append(a, v.Error())
		default:
			b := strings.Split(v.Error(), "\n")
			a = append(a, b[0])
		}
	}
	return strings.Join(a, "\n")
}

func (e *errList) Err() error {
	e.Lock()

	defer e.Unlock()

	if len(e.errs) == 0 {
		return nil
	}

	return e
}

func (e *errList) err(n cc.Node, s string, args ...any) {
	var pos token.Position
	if n != nil {
		pos = n.Position()
	}
	err := &posErr{pos, fmt.Errorf(s, args...)}
	e.Lock()

	defer e.Unlock()

	if n != nil {
		if _, ok := e.nodes[n]; ok {
			return
		}

		if e.nodes == nil {
			e.nodes = map[cc.Node]struct{}{}
		}
		e.nodes[n] = struct{}{}
	}
	if len(e.errs) > errLimit {
		return
	}

	e.errs = append(e.errs, err)
	if len(e.errs) == errLimit {
		panic(tooManyErrors{}) // bail out, recover()-ed up the call stack
	}
}

type fileNode string

func (n fileNode) Position() (r token.Position) {
	r.Filename = string(n)
	return r
}

type parallel struct {
	sync.Mutex

	limit chan struct{}
	wg    sync.WaitGroup
}

func newParallel(limit int) (r *parallel) {
	return &parallel{
		limit: make(chan struct{}, limit),
	}
}

func (p *parallel) exec(run func()) {
	p.limit <- struct{}{}
	p.wg.Add(1)

	go func() {
		defer func() {
			p.wg.Done()
			<-p.limit
		}()

		run()
	}()
}

func (p *parallel) wait() {
	p.wg.Wait()
}

type buf struct {
	b bytes.Buffer
}

func (b *buf) w(s string, args ...any) (r []byte) {
	n := b.b.Len()
	fmt.Fprintf(&b.b, s, args...)
	return b.b.Bytes()[n:b.b.Len()]
}

func (b *buf) Write(p []byte) (int, error) {
	return b.b.Write(p)
}

func (t *Task) recover(fail *atomic.Bool) {
	var err error
	switch x := recover().(type) {
	case nil, tooManyErrors:
		// ok
		return
	case error:
		err = x
	default:
		// trc("\n%s", debug.Stack())
		err = fmt.Errorf("%v", x)
	}
	if fail != nil {
		fail.Store(true)
	}
	switch {
	case t.errs.extendedErrors:
		err = fmt.Errorf("PANIC: %v\n%s", err, debug.Stack())
	default:
		err = fmt.Errorf("PANIC: %v", err)
	}
	t.errs.Lock()

	defer t.errs.Unlock()

	if len(t.errs.errs) < errLimit {
		t.errs.errs = append(t.errs.errs, &posErr{token.Position{}, err})
	}
}

func stripExtCH(s string) (r string) {
	switch ext := filepath.Ext(s); ext {
	case ".c", ".h", ".ssa":
		return s[:len(s)-len(ext)]
	}

	return s
}

func stripExtS(s string) (r string) {
	switch ext := filepath.Ext(s); ext {
	case ".s":
		return s[:len(s)-len(ext)]
	}

	return s
}

func shell(timeout time.Duration, cmd string, args ...string) (out []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return exec.CommandContext(ctx, cmd, args...).CombinedOutput()
}

const (
	walkTok = iota
	walkPre
	walkPost
)

func walk(n cc.Node, fn func(n cc.Node, mode int)) {
	if n == nil {
		return
	}

	if _, ok := n.(cc.Token); ok {
		fn(n, walkTok)
		return
	}

	t := reflect.TypeOf(n)
	v := reflect.ValueOf(n)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
		v = v.Elem()
	}
	if v == zeroReflectValue || v.IsZero() || t.Kind() != reflect.Struct {
		return
	}

	fn(n, walkPre)
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}

		if m, ok := v.Field(i).Interface().(cc.Node); ok {
			walk(m, fn)
		}
	}
	fn(n, walkPost)
}

func round(n, to int64) int64 {
	if m := n % to; m != 0 {
		n += to - m
	}
	return n
}

func (c *tux) declaratorOf(n cc.ExpressionNode) (r *cc.Declarator) {
	for n != nil {
		n = unparen(n)
		switch x := n.(type) {
		case *cc.PrimaryExpression:
			switch x.Case {
			case cc.PrimaryExpressionIdent: // IDENTIFIER
				switch y := x.ResolvedTo().(type) {
				case *cc.Declarator:
					return y
				case *cc.Parameter:
					return y.Declarator
				case *cc.Enumerator, nil:
					return nil
				default:
					c.err(n, "internal error: %s %s", x.Case, cc.NodeSource(n))
					return r
				}
			case cc.PrimaryExpressionExpr: // '(' ExpressionList ')'
				n = x.ExpressionList
			default:
				return nil
			}
		case *cc.PostfixExpression:
			switch x.Case {
			case cc.PostfixExpressionPrimary: // PrimaryExpression
				n = x.PrimaryExpression
			default:
				return nil
			}
		case *cc.ExpressionList:
			if x == nil {
				return nil
			}

			for l := x; l != nil; l = l.ExpressionList {
				n = l.AssignmentExpression
			}
		case *cc.CastExpression:
			switch x.Case {
			case cc.CastExpressionUnary: // UnaryExpression
				n = x.UnaryExpression
			case cc.CastExpressionCast:
				if x.Type() != x.CastExpression.Type() {
					return nil
				}

				n = x.CastExpression
			default:
				return nil
			}
		case *cc.UnaryExpression:
			switch x.Case {
			case cc.UnaryExpressionPostfix: // PostfixExpression
				n = x.PostfixExpression
			default:
				return nil
			}
		case *cc.ConditionalExpression:
			switch x.Case {
			case cc.ConditionalExpressionLOr: // LogicalOrExpression
				n = x.LogicalOrExpression
			default:
				return nil
			}
		case *cc.AdditiveExpression:
			switch x.Case {
			case cc.AdditiveExpressionMul: // MultiplicativeExpression
				n = x.MultiplicativeExpression
			default:
				return nil
			}
		case *cc.InclusiveOrExpression:
			switch x.Case {
			case cc.InclusiveOrExpressionXor: // ExclusiveOrExpression
				n = x.ExclusiveOrExpression
			default:
				return nil
			}
		case *cc.ShiftExpression:
			switch x.Case {
			case cc.ShiftExpressionAdd:
				n = x.AdditiveExpression
			default:
				return nil
			}
		case *cc.AndExpression:
			switch x.Case {
			case cc.AndExpressionEq:
				n = x.EqualityExpression
			default:
				return nil
			}
		case *cc.MultiplicativeExpression:
			switch x.Case {
			case cc.MultiplicativeExpressionCast:
				n = x.CastExpression
			default:
				return nil
			}
		case *cc.EqualityExpression:
			switch x.Case {
			case cc.EqualityExpressionRel:
				n = x.RelationalExpression
			default:
				return nil
			}
		case *cc.RelationalExpression:
			switch x.Case {
			case cc.RelationalExpressionShift:
				n = x.ShiftExpression
			default:
				return nil
			}
		case *cc.LogicalOrExpression:
			switch x.Case {
			case cc.LogicalOrExpressionLAnd:
				n = x.LogicalAndExpression
			default:
				return nil
			}
		case *cc.AssignmentExpression:
			switch x.Case {
			case cc.AssignmentExpressionCond:
				n = x.ConditionalExpression
			default:
				return nil
			}
		case *cc.LogicalAndExpression:
			switch x.Case {
			case cc.LogicalAndExpressionOr:
				n = x.InclusiveOrExpression
			default:
				return nil
			}
		case *cc.ExclusiveOrExpression:
			switch x.Case {
			case cc.ExclusiveOrExpressionAnd:
				n = x.AndExpression
			default:
				return nil
			}
		case *cc.ConstantExpression:
			n = x.ConditionalExpression
		default:
			c.err(n, "internal error: %T", n)
		}
	}
	return nil
}

func buildDefs(D, U []string) string {
	var a []string
	for _, v := range U {
		v = v[len("-U"):]
		a = append(a, fmt.Sprintf("#undef %s", v))
	}
	for _, v := range D {
		v = v[len("-D"):]
		if i := strings.IndexByte(v, '='); i > 0 {
			a = append(a, fmt.Sprintf("#define %s %s", v[:i], v[i+1:]))
			continue
		}

		a = append(a, fmt.Sprintf("#define %s 1", v))
	}
	return strings.Join(a, "\n")
}

//lint:ignore U1000 debug helper
func pos(n cc.Node) string {
	if n == nil {
		return "-:"
	}

	p := n.Position()
	p.Filename = filepath.Base(p.Filename)
	return p.String()
}

func unquote(s string) string {
	return strings.Trim(s, `"`)
}

// QuickJS sizes 8-60
func (c *tux) blit(n cc.Node, src, dest any, size int64) {
	if size <= 0 {
		c.err(n, "invalid blit size: %v", size)
		return
	}

	switch {
	case size <= maxBlit:
		c.w("\tblit %v, %v, %v\n", src, dest, size)
	default:
		c.temp("%s\tcall $memmove(%[1]s %v, %[1]s %[3]v, %[1]s %[4]v)\n", c.wordTag, dest, src, size)
	}
}

// QuickJS sizes 2-232
func (c *tux) memzero(n cc.Node, p any, size int64) {
	switch {
	case size <= 0:
		c.err(n, "invalid memzero size: %v", size)
	case size == 1:
		c.w("\tstoreb 0, %v\n", p)
	case size == 2:
		c.w("\tstoreh 0, %v\n", p)
	case size == 4:
		c.w("\tstorew 0, %v\n", p)
	case size == 8:
		c.w("\tstorel 0, %v\n", p)
	case size == 16:
		c.w("\tstorel 0, %v\n", p)
		p = c.temp("%s add %v, 8\n", c.wordTag, p)
		c.w("\tstorel 0, %v\n", p)
	default:
		c.w("\tcall $memset(%s %s, w 0, %[1]s %[3]v)\n", c.wordTag, p, size)
	}

}
