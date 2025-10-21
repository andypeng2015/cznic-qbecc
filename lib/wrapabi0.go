// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

//TODO BP does not exist on arm64

import (
	"fmt"
	"go/ast"
	"go/printer"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"golang.org/x/tools/go/packages"
	"modernc.org/goabi0"
)

const (
	// https://github.com/golang/go/issues/41196
	//
	// ^// Code generated .* DO NOT EDIT.$
	generatedFilePrefix = "Code generated"
	generatedFileSuffix = ", DO NOT EDIT."
)

const (
	_ = iota
	amd64
	arm64
)

var (
	_ goabi0.Param = (*abi0Param)(nil)
	_ goabi0.Slot  = (*abi0Slot)(nil)
	_ goabi0.Type  = (*abi0Typ)(nil)

	archs = map[string]int{
		"linux/amd64": amd64,
		"linux/arm64": arm64,
	}
)

type abi0wrap struct {
	wordSize int64
	target   string
	arch     int // amd64, arm64, ...
	pkg      *packages.Package
}

type abi0Param struct {
	*abi0Typ
	name string
}

func (p *abi0Param) Name() string {
	return p.name
}

func (p *abi0Param) GetType() goabi0.Type {
	return p.abi0Typ
}

type abi0Slot struct {
	*abi0Param
	offset int64
}

func (s *abi0Slot) Offset() int64 {
	return s.offset
}

type abi0Typ struct {
	alignof int64
	elem    *abi0Typ
	fields  []goabi0.Slot
	len     int64
	sizeof  int64
}

func (t *abi0Typ) Alignof() int64 {
	return t.alignof
}

func (t *abi0Typ) Kind() goabi0.Kind {
	return goabi0.Kindof(t)
}

func (t *abi0Typ) Elem() goabi0.Type {
	return t.elem
}

func (t *abi0Typ) Fields() []goabi0.Slot {
	return t.fields
}

func (t *abi0Typ) Len() int64 {
	return t.len
}

func (t *abi0Typ) Sizeof() int64 {
	return t.sizeof
}

func (aw *abi0wrap) run(importPath string) (err error) {
	aw.wordSize = 8 // QBE sigil 'l'
	var ok bool
	if aw.arch, ok = archs[aw.target]; !ok {
		return fmt.Errorf("not supported on %s", target)
	}

	cfg := &packages.Config{
		Mode: packages.NeedName | // Package name
			packages.NeedFiles | // Go source files for the package
			packages.NeedCompiledGoFiles | // Augmented list of files for LoadFiles mode
			packages.NeedImports | // Direct imports of the package
			packages.NeedDeps | // Transitive dependencies
			packages.NeedTypes | // Go type data ([*types.Package])
			packages.NeedSyntax | // ASTs ([*ast.File])
			packages.NeedTypesInfo | // Type information for expressions ([*types.Info])
			packages.NeedTypesSizes, // Sizes of types (types.Sizes)
	}
	pkgs, err := packages.Load(cfg, importPath)
	if err != nil || len(pkgs) != 1 {
		return fmt.Errorf("failed to load package: %v", err)
	}

	pkg := pkgs[0]
	aw.pkg = pkg
	if len(pkg.Errors) != 0 {
		return fmt.Errorf("%v", pkg.Errors)
	}

	if len(pkg.TypeErrors) != 0 {
		return fmt.Errorf("%v", pkg.Errors)
	}

	nodes := map[string]*ast.FuncDecl{}
	fnParams := map[string][]*ast.FuncType{}
	var names []string
	for _, w := range pkg.Syntax {
		for _, x := range w.Decls {
			switch y := x.(type) {
			case *ast.FuncDecl:
				nm := y.Name.Name
				switch {
				case
					strings.HasPrefix(nm, "X__sync_add_and_fetch"),
					strings.HasPrefix(nm, "X__sync_sub_and_fetch"):

					continue // generics
				case strings.HasPrefix(nm, "X"):
					// ok
				default:
					continue
				}

				l := y.Type.Params.List
				if len(l) == 0 {
					continue
				}

				switch z := l[0].Type.(type) {
				case *ast.StarExpr:
					switch a := z.X.(type) {
					case *ast.Ident:
						if a.Name != "TLS" {
							continue
						}
					default:
						return fmt.Errorf("%v: internal error: %T", importPath, a)
					}
				default:
					continue
				}

				names = append(names, nm)
				nodes[nm] = y
			case *ast.GenDecl:
				const prefix = "t__ccgo_fp__"

				if y.Tok != token.TYPE { // Not a type decl
					break
				}

				for _, spec := range y.Specs {
					ts, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}

					// Looking for type specs like
					//
					// type t__ccgo_fp__Xqsort_r_3 = func(*TLS, uintptr, uintptr, uintptr) int32
					nm := ts.Name.Name
					if !strings.HasPrefix(nm, prefix) {
						break
					}

					nm = nm[len(prefix):]            // now Xqsort_r_3
					if !strings.HasPrefix(nm, "X") { // not exported
						break
					}

					ix := strings.LastIndexByte(nm, '_')
					if ix <= 0 { // missing _<num> suffix
						break
					}

					num := nm[ix+1:] // "3"
					nm = nm[:ix]     //  Xqsort
					n, err := strconv.ParseUint(num, 10, 0)
					if err != nil { // NaN
						break
					}

					ft, ok := ts.Type.(*ast.FuncType)
					if !ok {
						break
					}

					ex := fnParams[nm]
					for len(ex) <= int(n) {
						ex = append(ex, nil)
					}
					ex[n] = ft
					fnParams[nm] = ex
				}
			}
		}
	}
	sort.Strings(names)
	y := &buf{} // abi0_os_arch.go
	a := &buf{} // abi0_os_arch.s
	args := strings.Join(os.Args[1:], " ")
	if args != "" {
		args = " " + args
	}
	header := fmt.Sprintf("// %s for %s/%s by '%s%v'%s\n",
		generatedFilePrefix, goos, goarch, filepath.Base(os.Args[0]), args, generatedFileSuffix)
	y.w("%s\npackage %s\n\n", header, pkg.Name)
	y.w("\nimport \"unsafe\"\n")
	if pkg.PkgPath != "modernc.org/libc" {
		y.w(`
import "modernc.org/libc"

type TLS = libc.TLS

`)
	}
	y.w("\nvar _ unsafe.Pointer\n")
	a.w("%s\n", header)
	a.w("#include \"funcdata.h\"\n")
	a.w("#include \"textflag.h\"\n")
	for _, name := range names {
		fdn := nodes[name]
		y.w("\n//go:noescape\n")
		cname := name[1:]
		y.w("func Y%s", cname)
		aw.signature(y, fdn.Type, false)
		y.w("\n")

		xName := "X" + cname
		nFnParams := 0
		for i, v := range fnParams[xName] {
			if v == nil {
				continue
			}

			nFnParams++
			y.w("\n//go:noescape\n")
			abi0Name := fmt.Sprintf("__ccgo_abi0_%s_%v", cname, i)
			y.w("func %s", abi0Name)
			aw.signature(y, v, true)
			abiInternalName := fmt.Sprintf("__ccgo_abiInternal_%s_%v", cname, i)
			y.w(`

func %s(tls *TLS, dest, abi0CodePtr uintptr) {
	f := func`, abiInternalName)
			cnt := aw.signature(y, v, false)
			ret := ""
			if v.Results != nil {
				ret = "return "
			}
			args := ""
			for i := 0; i < cnt; i++ {
				args += fmt.Sprintf("_%v, ", i)
			}
			y.w(` {
		 %s%s(%sabi0CodePtr)
	}
	*(*[2]uintptr)(unsafe.Pointer(dest)) = *(*[2]uintptr)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(&f))))
}
`, ret, abi0Name, args)
		}

		in, out := aw.inout(fdn.Type)
		if in == nil {
			continue
		}

		switch {
		case nFnParams != 0:
			frame, args, stackIn, stackOut := goabi0.StackLayout(aw.wordSize, in, out)
			a.w("\n// func Y%s", cname)
			aw.signature(a, fdn.Type, false)
			a.w("\nTEXT ·Y%s(SB),$%v-%v\n", cname, frame+8, args)
			a.w("\tGO_ARGS\n")
			a.w("\tNO_LOCAL_POINTERS\n")

			switch aw.arch {
			case amd64:
				a.w(`	MOVQ tls+0(FP), AX	// alloc all ABI trampolines
	MOVQ AX, 0(SP)
	MOVQ $%v, 8(SP)	// 16*(number of func ptrs in signature)
	CALL modernc·org∕libc·TLSAlloc(SB)
	MOVQ 16(SP), AX
	MOVQ AX, -8(BP) // Trampolines[0]
`, 16*nFnParams)
			case arm64:
				a.w(`	MOVD tls+0(FP), R0	// alloc all ABI trampolines
	MOVD R0, 0(RSP)
	MOVD $%v, 8(RSP)	// 16*(number of func ptrs in signature)
	CALL modernc·org∕libc·TLSAlloc(SB)
	MOVD 16(RSP), R0
	MOVD R0, -8(BP) // Trampolines[0]
`, 16*nFnParams)
			}
			fnOrd := 0
			for i, v := range fnParams[xName] {
				if v == nil {
					continue
				}

				off := stackIn[i+1].Offset()

				switch aw.arch {
				case amd64:
					a.w(`	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	MOVQ -8(BP), AX
	ADDQ $%v, AX	// 16*(0-based ordinal number of the func ptr in signature)
	MOVQ AX, 8(SP)
	MOVQ %s+%v(FP), AX	// ABI0 code ptr
	MOVQ AX, 16(SP)
	CALL ·__ccgo_abiInternal_%s_%v(SB)	// Create the closure for calling %[2]s
`, 16*fnOrd, in[i+1].Name(), off, cname, i)
				case arm64:
					a.w(`	MOVD tls+0(FP), R0
	MOVD R0, 0(RSP)
	MOVD -8(BP), R0
	ADD $%v, R0	// 16*(0-based ordinal number of the func ptr in signature)
	MOVD R0, 8(RSP)
	MOVD %s+%v(FP), R0	// ABI0 code ptr
	MOVD R0, 16(RSP)
	CALL ·__ccgo_abiInternal_%s_%v(SB)	// Create the closure for calling %[2]s
`, 16*fnOrd, in[i+1].Name(), off, cname, i)
				}
				fnOrd++
			}
			fnp := fnParams[xName]
			fnOrd = 0
			for i, v := range stackIn {
				if i != 0 && len(fnp) > i-1 && fnp[i-1] != nil {
					switch aw.arch {
					case amd64:
						a.w(`	MOVQ -8(BP), AX // Trampolines[0]
	ADDQ $%v, AX	// 16*(0-based ordinal number of the func ptr in signature)
	MOVQ AX, %v(SP)
`, 16*fnOrd, 8*i)
					case arm64:
						a.w(`	MOVD -8(BP), R0 // Trampolines[0]
	ADD $%v, R0	// 16*(0-based ordinal number of the func ptr in signature)
	MOVD R0, %v(RSP)
`, 16*fnOrd, 8*i)
					}
					fnOrd++
					continue
				}

				moves, err := goabi0.Cp(aw.wordSize, v)
				if err != nil {
					return fmt.Errorf("%v", err)
				}

				for _, w := range moves {
					switch aw.arch {
					case amd64:
						a.w("\tMOV%s %s+%v(FP), AX\n", abi0SufficesAmd64[w.Size], w.Name, w.Offset)
						a.w("\tMOV%s AX, %v(SP)\n", abi0SufficesAmd64[w.Size], w.Offset)
					case arm64:
						a.w("\tMOV%s %s+%v(FP), R0\n", abi0SufficesArm64[w.Size], w.Name, w.Offset)
						a.w("\tMOV%s R0, %v(RSP)\n", abi0SufficesArm64[w.Size], w.Offset)
					}
				}
			}
			a.w("\tCALL ·%s(SB)\n", name)
			for _, v := range stackOut {
				moves, err := goabi0.Cp(aw.wordSize, v)
				if err != nil {
					return fmt.Errorf("%v", err)
				}

				for _, w := range moves {
					switch aw.arch {
					case amd64:
						a.w("\tMOV%s %v(SP), AX\n", abi0SufficesAmd64[w.Size], w.Offset)
						a.w("\tMOV%s AX, %s+%v(FP)\n", abi0SufficesAmd64[w.Size], w.Name, w.Offset)
					case arm64:
						a.w("\tMOV%s %v(RSP), R0\n", abi0SufficesArm64[w.Size], w.Offset)
						a.w("\tMOV%s R0, %s+%v(FP)\n", abi0SufficesArm64[w.Size], w.Name, w.Offset)
					}
				}
			}
			switch aw.arch {
			case amd64:
				a.w(`	MOVQ tls+0(FP), AX
	MOVQ AX, 0(SP)
	MOVQ $0, 8(SP)
	CALL modernc·org∕libc·TLSFree(SB)
`)
				a.w("\tRET\n")
			case arm64:
				a.w(`	MOVD tls+0(FP), R0
	MOVD R0, 0(RSP)
	MOVD $0, 8(RSP)
	CALL modernc·org∕libc·TLSFree(SB)
`)
				a.w("\tRET\n")
			}

			for i, v := range fnParams[xName] {
				if v == nil {
					continue
				}

				abi0Name := fmt.Sprintf("__ccgo_abi0_%s_%v", cname, i)
				in, out := aw.inout(v)
				in = append(in, &abi0Param{name: "__ccgo_fp", abi0Typ: &abi0Typ{alignof: aw.wordSize, sizeof: aw.wordSize, len: -1}})
				frame, args, stackIn, _ := goabi0.StackLayout(aw.wordSize, in, out)
				a.w("\nTEXT ·%s(SB),$%v-%v\n", abi0Name, frame, args)
				a.w("\tGO_ARGS\n")
				a.w("\tNO_LOCAL_POINTERS\n")
				for i, v := range stackIn {
					moves, err := goabi0.Cp(aw.wordSize, v)
					if err != nil {
						return fmt.Errorf("%v", err)
					}

					for _, w := range moves {
						pn := w.Name
						if pn == "" || pn == "arg" {
							pn = fmt.Sprintf("_%v", i)
						}
						switch aw.arch {
						case amd64:
							a.w("\tMOV%s %v+%v(FP), AX\n", abi0SufficesAmd64[w.Size], pn, w.Offset)
							switch {
							case i == len(stackIn)-1:
								a.w("\tCALL *AX\t// Call the ABI0 code ptr\n")
							default:
								a.w("\tMOV%s AX, %v(SP)\n", abi0SufficesAmd64[w.Size], w.Offset)
							}
						case arm64:
							a.w("\tMOV%s %v+%v(FP), R0\n", abi0SufficesArm64[w.Size], pn, w.Offset)
							switch {
							case i == len(stackIn)-1:
								a.w("\tCALL R0\t// Call the ABI0 code ptr\n")
							default:
								a.w("\tMOV%s R0, %v(RSP)\n", abi0SufficesArm64[w.Size], w.Offset)
							}
						}
					}
				}
				_, _, _, stackOut := goabi0.StackLayout(aw.wordSize, in, out)
				for _, v := range stackOut {
					moves, err := goabi0.Cp(aw.wordSize, v)
					if err != nil {
						return fmt.Errorf("%v", err)
					}

					for _, w := range moves {
						switch aw.arch {
						case amd64:
							a.w("\tMOV%s %v(SP), AX\n", abi0SufficesAmd64[w.Size], w.Offset-8)
							a.w("\tMOV%s AX, %s+%v(FP)\n", abi0SufficesAmd64[w.Size], w.Name, w.Offset)
						case arm64:
							a.w("\tMOV%s %v(RSP), R0\n", abi0SufficesArm64[w.Size], w.Offset-8)
							a.w("\tMOV%s R0, %s+%v(FP)\n", abi0SufficesArm64[w.Size], w.Name, w.Offset)
						}
					}
				}
				a.w("\tRET\n")
			}
		default:
			frame, args, stackIn, stackOut := goabi0.StackLayout(aw.wordSize, in, out)
			a.w("\n// func Y%s", cname)
			aw.signature(a, fdn.Type, false)
			a.w("\nTEXT ·Y%s(SB),$%v-%v\n", cname, frame, args)
			a.w("\tGO_ARGS\n")
			a.w("\tNO_LOCAL_POINTERS\n")
			for _, v := range stackIn {
				moves, err := goabi0.Cp(aw.wordSize, v)
				if err != nil {
					return fmt.Errorf("%v", err)
				}

				for _, w := range moves {
					switch aw.arch {
					case amd64:
						a.w("\tMOV%s %s+%v(FP), AX\n", abi0SufficesAmd64[w.Size], w.Name, w.Offset)
						a.w("\tMOV%s AX, %v(SP)\n", abi0SufficesAmd64[w.Size], w.Offset)
					case arm64:
						a.w("\tMOV%s %s+%v(FP), R0\n", abi0SufficesArm64[w.Size], w.Name, w.Offset)
						a.w("\tMOV%s R0, %v(RSP)\n", abi0SufficesArm64[w.Size], w.Offset)
					}
				}
			}
			a.w("\tCALL ·%s(SB)\n", name)
			for _, v := range stackOut {
				moves, err := goabi0.Cp(aw.wordSize, v)
				if err != nil {
					return fmt.Errorf("%v", err)
				}

				for _, w := range moves {
					switch aw.arch {
					case amd64:
						a.w("\tMOV%s %v(SP), AX\n", abi0SufficesAmd64[w.Size], w.Offset)
						a.w("\tMOV%s AX, %s+%v(FP)\n", abi0SufficesAmd64[w.Size], w.Name, w.Offset)
					case arm64:
						a.w("\tMOV%s %v(RSP), R0\n", abi0SufficesArm64[w.Size], w.Offset)
						a.w("\tMOV%s R0, %s+%v(FP)\n", abi0SufficesArm64[w.Size], w.Name, w.Offset)
					}
				}
			}
			a.w("\tRET\n")
		}
	}
	if err := os.WriteFile(fmt.Sprintf("abi0_%s_%s.go", goos, goarch), y.b.Bytes(), 0660); err != nil {
		return fmt.Errorf("%v", err)
	}

	if err := os.WriteFile(fmt.Sprintf("abi0_%s_%s.s", goos, goarch), a.b.Bytes(), 0660); err != nil {
		return fmt.Errorf("%v", err)
	}

	return nil
}

var (
	abi0SufficesAmd64 = [...]string{
		1: "B",
		2: "W",
		4: "L",
		8: "Q",
	}
	abi0SufficesArm64 = [...]string{
		1: "B",
		2: "H",
		4: "W",
		8: "D",
	}
)

func (aw *abi0wrap) inout(n *ast.FuncType) (in, out []goabi0.Param) {
	return aw.params(n.Params, "arg"), aw.params(n.Results, fmt.Sprintf("_%v", len(n.Params.List)))
}

func (aw *abi0wrap) params(n *ast.FieldList, defaultNm string) (r []goabi0.Param) {
	if n == nil {
		return nil
	}

	for _, v := range n.List {
		t := aw.typeof(v.Type)
		if t == nil {
			return nil
		}

		switch tn := fmt.Sprint(v.Type); tn {
		case "complex64":
			ft := &abi0Typ{alignof: 4, sizeof: 4, len: -1}
			t.fields = []goabi0.Slot{
				&abi0Slot{offset: 0, abi0Param: &abi0Param{name: "real", abi0Typ: ft}},
				&abi0Slot{offset: 4, abi0Param: &abi0Param{name: "imag", abi0Typ: ft}},
			}
		case "complex128":
			ft := &abi0Typ{alignof: aw.wordSize, sizeof: 8, len: -1}
			t.fields = []goabi0.Slot{
				&abi0Slot{offset: 0, abi0Param: &abi0Param{name: "real", abi0Typ: ft}},
				&abi0Slot{offset: 8, abi0Param: &abi0Param{name: "imag", abi0Typ: ft}},
			}
		}
		switch {
		case len(v.Names) == 0:
			r = append(r, &abi0Param{abi0Typ: t, name: defaultNm})
		default:
			for _, v := range v.Names {
				r = append(r, &abi0Param{abi0Typ: t, name: abi0Rename(v.Name)})
			}
		}
	}
	return r
}

func (aw *abi0wrap) typeof(t any) (r *abi0Typ) {
	pkg := aw.pkg
	switch x := t.(type) {
	case *ast.StarExpr:
		return &abi0Typ{alignof: aw.wordSize, sizeof: aw.wordSize, len: -1}
	case *ast.Ident:
		t := pkg.TypesInfo.Types[x].Type.Underlying()
		switch x := t.(type) {
		case *types.Basic:
			return aw.typeof(x)
		case *types.Struct:
			r = &abi0Typ{alignof: pkg.TypesSizes.Alignof(t), sizeof: pkg.TypesSizes.Sizeof(t), len: -1}
			var flds []*types.Var
			for i := 0; i < x.NumFields(); i++ {
				f := x.Field(i)
				sz := pkg.TypesSizes.Sizeof(f.Type())
				if sz != 0 {
					flds = append(flds, x.Field(i))
				}
			}
			offs := pkg.TypesSizes.Offsetsof(flds)
			for i, f := range flds {
				r.fields = append(r.fields, &abi0Slot{offset: offs[i], abi0Param: &abi0Param{name: f.Name(), abi0Typ: aw.typeof(f.Type())}})
			}
			return r
		default:
			return nil
		}
	case *types.Basic:
		return &abi0Typ{alignof: pkg.TypesSizes.Alignof(x), sizeof: pkg.TypesSizes.Sizeof(x), len: -1}
	case *types.Alias:
		return aw.typeof(x.Underlying())
	case *types.Array:
		return &abi0Typ{alignof: pkg.TypesSizes.Alignof(x), sizeof: pkg.TypesSizes.Sizeof(x), len: x.Len(), elem: aw.typeof(x.Elem())}
	default:
		return nil
	}
}

func (aw *abi0wrap) signature(b *buf, n *ast.FuncType, addFuncArg bool) (r int) {
	r = aw.fieldList(b, n.Params, true, addFuncArg, 0)
	if n.Results != nil {
		b.w(" ")
		aw.fieldList(b, n.Results, true, false, r)
	}
	return r
}

func abi0Rename(nm string) string {
	switch nm {
	case "g":
		return "g_"
	default:
		return nm
	}
}

func (aw *abi0wrap) fieldList(b *buf, n *ast.FieldList, parens, addFuncArg bool, argN int) (r int) {
	if n == nil {
		return
	}

	if !parens {
		parens = abi0MustParens(n)
	}
	if parens {
		b.w("(")
		defer b.w(")")
	}
	for i, v := range n.List {
		if i != 0 {
			b.w(", ")
		}
		for j, w := range v.Names {
			if j != 0 {
				b.w(", ")
			}
			b.w("%s", abi0Rename(w.Name))
		}
		if len(v.Names) == 0 {
			b.w("_%v", argN+i)
		}
		b.w(" ")
		printer.Fprint(b, aw.pkg.Fset, v.Type)
		r++
	}
	if addFuncArg {
		b.w(", __ccgo_fp uintptr")
	}
	return r
}

func abi0MustParens(l *ast.FieldList) bool {
	if l == nil {
		return false
	}

	switch len(l.List) {
	case 0:
		return false
	case 1:
		return len(l.List[0].Names) != 0
	default:
		return true
	}
}
