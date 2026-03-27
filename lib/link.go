// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"iter"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"modernc.org/gc/v3"
	"modernc.org/libqbe"
	"modernc.org/qbecc/lib/internal/parser"
)

const (
	timeout = 60 * time.Minute
)

var (
	gcCache       *gc.Cache
	libcCache     *linkerObject // 18.611s
	libcCacheErr  error
	onceLibcCache sync.Once
)

func init() {
	if c, err := gc.NewCache(1 << 24); err == nil {
		gcCache = c
	}
}

// Node represents a parse tree within the flat []int32 raw QBE AST.
type Node struct {
	ast []int32   // Valid if .sym != 0
	sym QBESymbol // Valid if != 0
	tok int32     // Valid if sym == 0
}

func it(ast []int32) iter.Seq[Node] {
	return func(yield func(Node) bool) {
		for len(ast) != 0 {
			switch v := ast[0]; {
			case v < 0:
				// Non-Terminal: [-SymbolID, Size, Children...]
				n := ast[1]
				if !yield(Node{ast: ast[2 : 2+n], sym: QBESymbol(-v)}) {
					return
				}

				ast = ast[2+n:] // Advance past the node
			default:
				// Terminal: Token Index
				if !yield(Node{tok: v}) {
					return
				}

				ast = ast[1:] // Advance past the token
			}
		}
	}
}

type symbolType int

const (
	symbolInvalid symbolType = iota
	symbolFunction
	symbolExportedFunction
	symbolData
	symbolExportedData
)

type refType int

const (
	refInvalid refType = iota
	refFunc
	refMem
	refData
)

// Linker input.
type linkerObject struct {
	compilerFile *compilerFile
	defines      map[string]symbolType // export function $foo() { ... }, export data $bar = { ... }
	signatures   map[string][]string   // "$myfunc": []{"tls *libc.TLS", "x int32"}
	task         *Task
}

func (t *Task) newLinkerObject(f *compilerFile) (r *linkerObject) {
	return &linkerObject{
		compilerFile: f,
		defines:      map[string]symbolType{},
		task:         t,
	}
}

func (l *linkerObject) ssaTyp(s string) string {
	switch s {
	case "w":
		return "int32"
	case "l":
		return "int64"
	case "s":
		return "float32"
	case "d":
		return "float64"
	case "sb":
		return "int8"
	case "ub":
		return "byte"
	case "sh":
		return "int16"
	case "uh":
		return "uint16"
	default:
		return "uintptr"
	}
}

func isQBEExported(nm string) bool {
	return strings.HasPrefix(nm, "$") && !strings.HasPrefix(nm, "$\".")
}

func (l *linkerObject) inspectSSA(ssa []byte, nm string) (ok bool) {
	defer func() {}()
	l.signatures = map[string][]string{}
	ast, err := parser.Parse(ssa, nm, false)
	if err != nil {
		l.task.err(fileNode(nm), "%v", err)
		return false
	}

	for _, v := range ast.Defs {
		switch x := v.(type) {
		case *parser.FuncDefNode:
			st := symbolFunction
			if x.Export.IsValid() {
				st = symbolExportedFunction
			}
			fn := string(x.Global.Src())
			if isQBEExported(fn) {
				l.defines[unquote(fn[1:])] = st
			}
			a := []string{"tls *libc.TLS"}
			for _, v := range x.Params {
				switch x := v.(type) {
				case *parser.RegularParamNode:
					a = append(a, fmt.Sprintf("%s %s", x.Local.Src()[1:], l.ssaTyp(string(x.Type.Src()))))
				case *parser.VariadicMarkerNode:
					a = append(a, "__qbe_va_arg uintptr")
				default:
					l.task.err(fileNode(nm), "internal error: %T", x)
					return false
				}
			}
			switch {
			case fn == "$\"main\"":
				if len(a) < 2 {
					a = append(a, "argc int32")
				}
				if len(a) < 3 {
					a = append(a, "argv uintptr")
				}
				if b := strings.Split(a[2], " "); b[1] != "uintptr" {
					a[2] = b[0] + " uintptr"
				}
				a = append(a, "int32")
			default:
				switch {
				case x.ABIType.IsValid():
					a = append(a, l.ssaTyp(string(x.ABIType.Src())))
				default:
					a = append(a, "")
				}
			}
			l.signatures[unquote(fn[1:])] = a
		case *parser.DataDefNode:
			st := symbolData
			if x.Linkage.IsValid() {
				switch ln := string(x.Linkage.Src()); ln {
				case "export":
					st = symbolExportedData
				default:
					l.task.err(fileNode(nm), "internal error: %q", ln)
					return false
				}
			}
			if nm := string(x.Global.Src()); isQBEExported(nm) {
				l.defines[unquote(nm[1:])] = st
			}
		case *parser.TypeDefNode:
			// ok
		default:
			l.task.err(fileNode(nm), "internal error: %T", x)
			return false
		}
	}
	return true
}

func (l *linkerObject) goabi0(w io.Writer, ssa []byte, nm string, externs map[string]*linkerObject, includes bool, atomics *bool) (ok bool) {
	a := strings.Split(string(ssa), "\n")
	wi := 0
	for _, v := range a {
		// storew 0, $__qbe_directive
		switch f := strings.Fields(v); {
		case len(f) == 3 && f[0] == "storew" && strings.HasPrefix(f[2], "$__qbe_directive"):
			// skip
		default:
			a[wi] = v
			wi++
		}
	}
	ssa = []byte(strings.Join(a[:wi], "\n"))
	ast, err := parser.Parse(ssa, nm, false)
	if err != nil {
		l.task.err(fileNode(nm), "%v", err)
		return false
	}

	needAtomics := *atomics

	defer func() {
		if needAtomics {
			*atomics = true
		}
	}()

	rewritten := parser.RewriteSource(func(nm string) (r string) {
		cname := unquote(nm[1:])
		if !needAtomics && (strings.HasPrefix(cname, "__atomic_") || cname == "__sync_") {
			needAtomics = true
		}
		if !isQBEExported(nm) {
			return nm
		}

		// defer func() { trc("(nm=%s cname=%s)->%s", nm, cname, r) }()
		if k, ok := l.defines[cname]; ok {
			switch k {
			case symbolExportedData, symbolExportedFunction:
				if cname == "main" {
					return nm
				}

				return fmt.Sprintf("$%q", "Y"+cname)
			default:
				return nm
			}
		}

		resolvedIn := externs[cname]
		if resolvedIn == nil {
			return nm
		}

		switch resolvedIn.compilerFile.outType {
		case fileLib: // -lc, -lm, -lfoo, ...
			importPath := fmt.Sprintf("modernc.org/lib%s", resolvedIn.compilerFile.name)
			switch resolvedIn.defines[cname] {
			case symbolExportedFunction:
				return fmt.Sprintf("$\"%s.Y%s\"", importPath, cname)
			case symbolExportedData:
				return fmt.Sprintf("$\"%s.X%s\"", importPath, cname)
			default:
				l.task.err(fileNode(nm), "internal error: %v %v", cname, resolvedIn.defines[cname])
				return
			}
		case fileQbeSSA:
			switch resolvedIn.defines[cname] {
			case symbolExportedFunction:
				return fmt.Sprintf("$\"Y%s\"", cname)
			case symbolExportedData:
				return fmt.Sprintf("$\"Y%s\"", cname)
			default:
				l.task.err(fileNode(nm), "internal error: %v %v", cname, resolvedIn.defines[cname])
				return
			}
		default:
			l.task.err(fileNode(nm), "internal error: %v %v %v", cname, resolvedIn.compilerFile.name, resolvedIn.compilerFile.outType)
			return
		}

	}, ast.Defs...)
	o := libqbe.Options{
		SkipIncludes: !includes,
	}
	if l.task.dumpSSA {
		o.DumpGoABI0SSA = true
	}
	if err := libqbe.Main("amd64_goabi0", nm, strings.NewReader(rewritten), w, &o); err != nil {
		l.task.err(fileNode(nm), "producing Go ABI0 assember: %v", err)
		return false
	}

	return true
}

// -c
// -S
// -E
//
// If any of these options is used, then the linker is not run.
func (t *Task) link() {
	if t.optS || t.optE {
		return
	}

	defer t.recover(nil)

	switch {
	case t.goabi0:
		t.linkGoABI0()
	default:
		if t.c {
			for _, lo := range t.linkerObjects {
				cf := lo.compilerFile
				switch cf.outType {
				case fileHostAsm:
					// ok
				case fileLib:
					continue
				default:
					t.err(fileNode(lo.compilerFile.name), "internal error: %v", cf.outType)
					return
				}

				asm := cf.out.(string)

				if !t.dbgKeepHostAsm {
					defer os.Remove(asm)
				}

				fn := t.o
				if fn == "" {
					fn = stripExtS(asm) + ".o"
				}
				args := []string{"-o", fn, "-c", asm}
				if t.w {
					args = append(args, "-w")
				}
				out, err := shell(timeout, t.cc, args...)
				if err != nil {
					t.err(nil, "%v %s", err, out)
					return
				}
			}
			return
		}

		var wpoInputs []*WPOInput
		for _, lo := range t.linkerObjects {
			cf := lo.compilerFile

			// THE FAST WAY: If we just compiled it and hold the SSA in memory
			if cf.outSSA != nil {
				// WPOInput.IR expects [][]byte (multiple chunks), so we wrap it
				wpoInputs = append(wpoInputs, &WPOInput{OriginFileName: cf.name, IR: [][]byte{cf.outSSA}})
				continue
			}

			// Fallback: If it's a pre-compiled object passed directly to the linker
			if cf.outType == fileELF {
				if b, err := t.ssaFromELF(cf.name); err == nil {
					wpoInputs = append(wpoInputs, &WPOInput{OriginFileName: cf.name, IR: b})
				}
			}
		}

		// Run WPO if we have LTO inputs
		var ltoAsmFile string
		if len(wpoInputs) > 0 && false /*TODO- */ {
			optimizedSSA, err := RunWPO(wpoInputs)
			if err != nil {
				//TODO- for i, v := range wpoInputs { //TODO-
				//TODO- 	for j, w := range v.IR { //TODO-
				//TODO- 		trc("==== [%v][%v]\n%s", i, j, w) //TODO-
				//TODO- 	} //TODO-
				//TODO- } //TODO-
				t.err(nil, "WPO err=%v", err)
				return
			}

			// Determine the temporary name for our monolithic assembly file
			ltoAsmFile = t.o + ".lto.s"
			if t.o == "" {
				ltoAsmFile = "a.out.lto.s"
			}

			// Open file to write the LTO assembly
			f, err := os.Create(ltoAsmFile)
			if err != nil {
				t.err(nil, "creating LTO asm file: %v", err)
				return
			}

			// Compile the monolithic SSA back into assembly
			// We pass a dummy filename like "wpo.ssa" for QBE's internal reporting
			if err := libqbe.Main(t.target, "wpo.ssa", bytes.NewReader(optimizedSSA), f, nil); err != nil {
				f.Close()
				t.err(nil, "libqbe LTO compilation failed: %v", err)
				return
			}

			f.Close() // Must close before handing off to GCC

			if !t.dbgKeepHostAsm {
				defer os.Remove(ltoAsmFile)
			}
		}

		// Setup standard GCC arguments
		fn := t.o
		if fn == "" {
			fn = "a.out"
		}
		args := []string{"-o", fn}
		switch target {
		case "freebsd/amd64":
			// nop
		default:
			args = append(args, "-no-pie")
		}
		if t.w {
			args = append(args, "-w")
		}
		if t.shared {
			args = append(args, "-shared")
		}
		for _, v := range t.optL {
			args = append(args, "-L%s", v)
		}
		var asm []string
		for _, lo := range t.linkerObjects {
			cf := lo.compilerFile
			switch cf.outType {
			case fileHostAsm:
				fn := cf.out.(string)
				args = append(args, fn)
				asm = append(asm, fn)
			case fileELF:
				args = append(args, cf.name)
			case fileLib:
				args = append(args, "-l", cf.name)
			default:
				t.err(fileNode(cf.name), "internal error: %v", cf.outType)
				return
			}
		}

		if !t.dbgKeepHostAsm {
			defer func() {
				for _, v := range asm {
					os.Remove(v)
				}
			}()
		}

		out, err := shell(timeout, t.cc, args...)
		if err != nil {
			t.err(fileNode(t.cc), "internal error: %v %s", err, out)
			return
		}
	}
}

func (t *Task) linkGoABI0() {
	switch target {
	case
		"freebsd/amd64",
		"linux/amd64":

		// ok
	default:
		t.err(nil, "unsupported os/arch: %s/%s", t.goos, t.goarch)
		return
	}

	asmFn := t.o
	var goFn string
	if asmFn == "" {
		asmFn = "a.s"
	}
	switch ext := filepath.Ext(asmFn); ext {
	case ".s":
		goFn = asmFn[:len(asmFn)-len(ext)] + ".go"
	case ".go":
		goFn = asmFn
		asmFn = goFn[:len(goFn)-len(ext)] + ".s"
	default:
		goFn = asmFn + ".go"
		asmFn += ".s"
	}
	externs := map[string]*linkerObject{} // cname: defined in
	for _, lo := range t.linkerObjects {
		cf := lo.compilerFile
		switch cf.outType {
		case fileQbeSSA:
			if !lo.inspectSSA(cf.out.([]byte), cf.name) {
				return
			}

			for k, v := range lo.defines {
				switch v {
				case symbolExportedData, symbolExportedFunction:
					if _, ok := externs[k]; !ok {
						externs[k] = lo
					}
				}
			}
		case fileLib:
			if err := lo.loadLib(); err != nil {
				t.err(fileNode(fmt.Sprintf("-l%s", lo.compilerFile.name)), "%v", err)
				return
			}
		default:
			t.err(fileNode(lo.compilerFile.name), "internal error: %v", cf.outType)
			return
		}
		for k := range lo.defines {
			if _, ok := externs[k]; !ok {
				externs[k] = lo
			}
		}
	}

	if dir, _ := filepath.Split(goFn); dir != "" {
		os.MkdirAll(dir, 0770)
	}
	f, err := os.Create(asmFn)
	if err != nil {
		t.err(fileNode(asmFn), "%v", err)
		return
	}

	defer func() {
		if err := f.Close(); err != nil {
			t.err(fileNode(asmFn), "%v", err)
		}
	}()

	w := bufio.NewWriter(f)

	defer func() {
		if err := w.Flush(); err != nil {
			t.err(fileNode(asmFn), "%v", err)
		}
	}()

	includes := true
	atomics := false
	for _, lo := range t.linkerObjects {
		cf := lo.compilerFile
		switch cf.outType {
		case fileQbeSSA:
			if !lo.goabi0(w, cf.out.([]byte), cf.name, externs, includes, &atomics) {
				return
			}
		case fileLib:
			//TODO
		default:
			t.err(fileNode(lo.compilerFile.name), "internal error: %v", cf.outType)
			return
		}
		includes = false
	}
	if err := t.saveGoPrototypes(goFn, "", atomics); err != nil {
		t.err(fileNode(goFn), "%v", err)
	}
}

func (l *linkerObject) loadLib0(importPath string) (err error) {
	pkg, err := loadPackage(importPath)
	if err != nil {
		return err
	}

	pkg.Scope.Iterate(func(nm string, n gc.Node) (stop bool) {
		switch x := n.(type) {
		case *gc.FunctionDeclNode:
			if !strings.HasPrefix(nm, "Y") {
				break
			}

			p0 := x.Signature.Parameters.ParameterDeclList
			if p0 == nil {
				break
			}

			if strings.Contains(p0.Source(false), "*TLS") {
				l.defines[nm[1:]] = symbolExportedFunction
			}
		case *gc.VarSpecNode:
			if !strings.HasPrefix(nm, "X") {
				break
			}

			l.defines[nm[1:]] = symbolExportedData
		case
			*gc.AliasDeclNode,
			*gc.ConstSpecNode,
			*gc.TypeDefNode:

			// ok
		default:
			l.task.err(fileNode(importPath), "internal error: %T %s", x, nm)
			return true
		}
		return false
	})
	return nil
}

func (l *linkerObject) loadLib() (err error) {
	importPath := fmt.Sprintf("modernc.org/lib%s", l.compilerFile.name)
	if importPath == "modernc.org/libc" {
		onceLibcCache.Do(func() {
			if libcCacheErr = l.loadLib0(importPath); libcCacheErr == nil {
				libcCache = l
			}
		})
		if libcCacheErr != nil {
			return libcCacheErr
		}

		l.defines = libcCache.defines
		return nil
	}

	return l.loadLib0(importPath)
}

func loadPackage(importPath string) (pkg *gc.Package, err error) {
	var opts []gc.ConfigOption
	if gcCache != nil {
		opts = append(opts, gc.ConfigCache(gcCache))
	}
	cfg, err := gc.NewConfig(opts...)
	if err != nil {
		return nil, err
	}
	return cfg.NewPackage("", importPath, "", nil, false, gc.TypeCheckNone)
}

func (task *Task) goPrototypes(prolog string, atomics bool) (b *bytes.Buffer, err error) {
	var s string
	if atomics {
		s = `
	"sync"
	"sync/atomic"
	"unsafe"
`
	}
	if prolog == "" {
		prolog = fmt.Sprintf(`package %s

import (
%s	"modernc.org/libc"
)

`, task.packageName, s)
	}
	hasMain := false
	b = bytes.NewBuffer([]byte(prolog))
	for _, v := range task.linkerObjects {
		var a []string
		for k := range v.signatures {
			a = append(a, k)
		}
		sort.Strings(a)
		for _, k := range a {
			fmt.Fprintf(b, "//go:noescape\n")
			in := v.signatures[k]
			out := in[len(in)-1]
			in = in[:len(in)-1]
			prefix := ""
			switch v.defines[k] {
			case symbolExportedData, symbolExportedFunction:
				prefix = "Y"
			}
			switch k {
			case "main":
				fmt.Fprintf(b, "func __qbe_main(%s) int32", strings.Join(in, ", "))
				hasMain = true
			default:
				fmt.Fprintf(b, "func %s%s(%s)", prefix, unquote(k), strings.Join(in, ", "))
				if out != "" {
					fmt.Fprintf(b, " %s", out)
				}
			}
			fmt.Fprintf(b, "\n")
		}
	}

	if hasMain {
		fmt.Fprintf(b, `
func main() {
	libc.Start(__qbe_main)
}
`)
	}
	return b, nil
}

func (task *Task) saveGoPrototypes(fn, prolog string, atomics bool) (err error) {
	b, err := task.goPrototypes(prolog, atomics)
	if err != nil {
		return err
	}

	if atomics {
		b.WriteString(abi0Atomics)
	}
	return os.WriteFile(fn, b.Bytes(), 0660)
}

const abi0Atomics = `
var __atomicMu sync.Mutex

func __qbe_sync_synchronize(tls *libc.TLS) {
	__atomicMu.Lock()
	__atomicMu.Unlock()
}

func __atomic_store_nInt8(tls *libc.TLS, p uintptr, val int32, memorder int32) {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	*(*int8)(unsafe.Pointer(p)) = int8(val)
}

func __atomic_store_nUint8(tls *libc.TLS, p uintptr, val int32, memorder int32) {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	*(*uint8)(unsafe.Pointer(p)) = uint8(val)
}

func __atomic_store_nInt16(tls *libc.TLS, p uintptr, val int32, memorder int32) {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	*(*int16)(unsafe.Pointer(p)) = int16(val)
}

func __atomic_store_nUint16(tls *libc.TLS, p uintptr, val int32, memorder int32) {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	*(*uint16)(unsafe.Pointer(p)) = uint16(val)
}

func __atomic_store_nInt32(tls *libc.TLS, p uintptr, val int32, memorder int32) {
	atomic.StoreInt32((*int32)(unsafe.Pointer(p)), val)
}

func __atomic_store_nUint32(tls *libc.TLS, p uintptr, val uint32, memorder int32) {
	atomic.StoreUint32((*uint32)(unsafe.Pointer(p)), val)
}

func __atomic_store_nInt64(tls *libc.TLS, p uintptr, val int64, memorder int32) {
	atomic.StoreInt64((*int64)(unsafe.Pointer(p)), val)
}

func __atomic_store_nUint64(tls *libc.TLS, p uintptr, val uint64, memorder int32) {
	atomic.StoreUint64((*uint64)(unsafe.Pointer(p)), val)
}

func __atomic_load_nInt8(tls *libc.TLS, p uintptr, memorder int32) int32 {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	return int32(*(*int8)(unsafe.Pointer(p)))
}

func __atomic_load_nUint8(tls *libc.TLS, p uintptr, memorder int32) int32 {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	return int32(*(*uint8)(unsafe.Pointer(p)))
}

func __atomic_load_nInt16(tls *libc.TLS, p uintptr, memorder int32) int32 {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	return int32(*(*int16)(unsafe.Pointer(p)))
}

func __atomic_load_nUint16(tls *libc.TLS, p uintptr, memorder int32) int32 {
	__atomicMu.Lock()

	defer __atomicMu.Unlock()

	return int32(*(*uint16)(unsafe.Pointer(p)))
}

func __atomic_load_nInt32(tls *libc.TLS, p uintptr, memorder int32) int32 {
	return atomic.LoadInt32((*int32)(unsafe.Pointer(p)))
}

func __atomic_load_nUint32(tls *libc.TLS, p uintptr, memorder int32) int32 {
	return int32(atomic.LoadUint32((*uint32)(unsafe.Pointer(p))))
}

func __atomic_load_nInt64(tls *libc.TLS, p uintptr, memorder int32) int64 {
	return atomic.LoadInt64((*int64)(unsafe.Pointer(p)))
}

func __atomic_load_nUint64(tls *libc.TLS, p uintptr, memorder int32) uint64 {
	return atomic.LoadUint64((*uint64)(unsafe.Pointer(p)))
}
`
