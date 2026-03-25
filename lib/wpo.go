// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

import (
	"fmt"
)

// WPOInput represents the decompressed QBE IR from a single object file.
type WPOInput struct {
	OriginFileName string
	IR             [][]byte
}

// GlobalEnv holds the merged WPO state of the entire program.
type GlobalEnv struct {
	Types     map[string]*TypeDef
	Data      map[string]*DataDef
	Functions map[string]*FuncDef
}

func NewGlobalEnv() *GlobalEnv {
	return &GlobalEnv{
		Types:     make(map[string]*TypeDef),
		Data:      make(map[string]*DataDef),
		Functions: make(map[string]*FuncDef),
	}
}

// FuncDef represents a WPO indexed QBE function.
type FuncDef struct {
	Name string  // e.g., "$fib_eb71dce0"
	AST  []int32 // The slice of the flat AST strictly containing this function's body
	// TODO: Add block maps for fast @label lookups for the VM
}

type TypeDef struct {
	Name string
	AST  []int32
}

type DataDef struct {
	Name string
	AST  []int32
}

// RunWPO is the main entry point for the post-link optimization phase.
func RunWPO(inputs []*WPOInput) ([]byte, error) {
	env := NewGlobalEnv()

	// Phase 1: Parse all IR sections and populate the global symbol table
	for _, input := range inputs {
		for i, irBytes := range input.IR {
			var parser QBEParser
			ast, err := parser.Parse(input.OriginFileName, irBytes)
			if err != nil {
				return nil, fmt.Errorf("parsing %s (section %d): %w", input.OriginFileName, i, err)
			}

			if err := env.IngestAST(ast, &parser); err != nil {
				return nil, fmt.Errorf("ingesting %s: %w", input.OriginFileName, err)
			}
		}
	}

	// Phase 2: Run WPO VM (CTFE, SCCP, Inlining)
	// TODO: Initialize VM and execute

	// Phase 3: Emit Optimized WPO QBE
	// TODO: Traverse the optimized Env and format back to QBE text

	return nil, nil
}

// IngestAST walks the parsed AST and extracts top-level definitions into the GlobalEnv.
func (env *GlobalEnv) IngestAST(ast []int32, p *QBEParser) error {
	for n := range it(ast) {
		switch n.sym {
		case QBEStart:
			for c := range it(n.ast) {
				if c.sym == QBETopLevelDecl {
					env.declareTopLevel(c, p)
				}
			}
		}
	}
	return nil
}

func (env *GlobalEnv) declareTopLevel(n Node, p *QBEParser) {
	for c := range it(n.ast) {
		switch c.sym {
		case QBEFuncDef:
			env.declareFunc(c, p)
		case QBEDataDef:
			env.declareData(c, p)
		case QBETypeDef:
			env.declareType(c, p)
		}
	}
}

func (env *GlobalEnv) declareFunc(n Node, p *QBEParser) {
	f := &FuncDef{
		AST: n.ast,
	}

	// Iterate through the FuncDef children to find its global identifier (the name)
	for c := range it(n.ast) {
		if c.sym == 0 && QBESymbol(p.Token(c.tok).Ch) == QBEglobal {
			f.Name = string(p.Token(c.tok).Src())
			break
		}
	}

	if f.Name != "" {
		// If the function already exists, we might need to handle declaration vs definition later.
		// For now, we assume the AST contains the full definition.
		//
		//TODO mimic linker "multiple definition" for external symbols.
		env.Functions[f.Name] = f
	}
}

func (env *GlobalEnv) declareData(n Node, p *QBEParser) {
	d := &DataDef{AST: n.ast}
	for c := range it(n.ast) {
		if c.sym == 0 && QBESymbol(p.Token(c.tok).Ch) == QBEglobal {
			d.Name = string(p.Token(c.tok).Src())
			break
		}
	}
	if d.Name != "" {
		env.Data[d.Name] = d
	}
}

func (env *GlobalEnv) declareType(n Node, p *QBEParser) {
	t := &TypeDef{AST: n.ast}
	for c := range it(n.ast) {
		if c.sym == 0 && QBESymbol(p.Token(c.tok).Ch) == QBEtypename {
			t.Name = string(p.Token(c.tok).Src())
			break
		}
	}
	if t.Name != "" {
		env.Types[t.Name] = t
	}
}
