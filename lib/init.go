// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

import (
	"fmt"
	"math"
	"slices"
	"sort"
	"strings"

	"modernc.org/cc/v4"
)

var dbgInit = false

// initializer list reader
type initListReader struct {
	d *cc.DesignatorList
	n *cc.InitializerList
}

func newInitListReader(n *cc.InitializerList) (r *initListReader) {
	r = &initListReader{n: n}
	if n != nil && n.Designation != nil {
		r.d = n.Designation.DesignatorList
	}
	return r
}

func (lr *initListReader) peek() (r *cc.InitializerList) {
	return lr.n
}

func (lr *initListReader) consume() {
	if lr.n != nil {
		lr.n = lr.n.InitializerList
		lr.d = nil
		if lr.n != nil && lr.n.Designation != nil {
			lr.d = lr.n.Designation.DesignatorList
		}
	}
}

func (lr *initListReader) peekDesignator() (r *cc.Designator) {
	if lr.d == nil {
		return nil
	}

	return lr.d.Designator
}

func (lr *initListReader) consumeDesignator() {
	if lr.d != nil {
		lr.d = lr.d.DesignatorList
	}
}

type initItem struct {
	off int64
	f   *cc.Field
	n   cc.ExpressionNode
	t   cc.Type
}

func (it *initItem) bf() (r *cc.Field) {
	if it.f != nil && it.f.IsBitfield() {
		return it.f
	}

	return nil
}

func (it *initItem) bo() int {
	if bf := it.bf(); bf != nil {
		return bf.OffsetBits()
	}

	return -1
}

func (it *initItem) nm() string {
	if bf := it.bf(); bf != nil {
		return bf.Name()
	}

	return ""
}

func (n *initItem) String() (r string) {
	return fmt.Sprintf("%v: %s %s", n.n.Position(), cc.NodeSource(n.n), n.t)
}

func (c *tux) isConstExpr(n cc.ExpressionNode) bool {
	switch x := n.Value().(type) {
	case *cc.UnknownValue, cc.VoidValue:
		return false
	case
		*cc.ComplexLongDoubleValue,
		*cc.LongDoubleValue,
		*cc.ZeroValue,
		cc.Complex128Value,
		cc.Complex64Value,
		cc.Float64Value,
		cc.Int64Value,
		cc.StringValue,
		cc.UInt64Value,
		cc.UTF16StringValue,
		cc.UTF32StringValue:

		return true
	default:
		c.err(n, "internal error: %s %T", cc.NodeSource(n), x)
		return false
	}
}

// initializer renderer
type initItems struct {
	m map[int64][]*initItem // offset: item
	s []*initItem
}

func (m *initItems) add(off int64, f *cc.Field, n cc.ExpressionNode, t cc.Type) {
	it := &initItem{
		off: off,
		f:   f,
		n:   n,
		t:   t,
	}
	m.m[off] = append(m.m[off], it)
	m.s = append(m.s, it)
}

func (m *initItems) isConst(c *tux) bool {
	for _, v := range m.m {
		for _, w := range v {
			if !c.isConstExpr(w.n) {
				return false
			}
		}
	}
	return true
}

func (c *tux) initLocalVar(n cc.Node, v *localVar, t cc.Type, m *initItems, offs []int64) {
	switch len(m.s) {
	case 1:
		item := m.s[0]
		if bf := item.bf(); bf != nil {
			c.err(item.n, "internal error: %s f=%s t=%s", cc.NodeSource(item.n), bf.Name(), item.t)
			return
		}

		e := c.expr(item.n, rvalue, v.d.Type())
		c.w("\t%s =%s copy %s\n", v.name, c.baseType(n, v.d.Type()), e)
	default:
		c.err(n, "internal error: %s %v %v %v", cc.NodeSource(n), v, t, m)
		return
	}
}

func (c *tux) littleEndianUTF32string(s cc.UTF32StringValue) (r string) {
	var b strings.Builder
	for _, v := range s {
		for i := 0; i < 4; i++ {
			b.WriteByte(byte(v))
			v >>= 8
		}
	}
	return b.String()
}

func (c *tux) initEscapedVarConst(n cc.Node, v *escapedVar, t cc.Type, m *initItems, offs []int64) {
	nm := fmt.Sprintf("$.ci%v", c.id())
	p := c.temp("%s add %%.bp., %v\n", c.wordTag, v.offset)
	c.w("\tcall $memcpy(%s %s, %[1]s %[3]s, %[1]s %[4]v)\n", c.wordTag, p, nm, c.sizeof(n, t))
	c.fn.post = append(c.fn.post, func() {
		c.w("data %s = align %d {\n", nm, t.Align())
		c.initStaticVar(n, v, t, m, offs)
		c.w("}\n")
	})
}

func (c *tux) initSize(items []*initItem) (r int64) {
	for _, v := range items {
		if v.t.Kind() == cc.Array {
			return -1
		}
	}

	switch len(items) {
	case 0:
		return 0
	case 1:
		return items[0].t.Size()
	default:
		a := append([]*initItem(nil), items...)
		slices.SortFunc(a, func(a, b *initItem) int {
			if a.off < b.off {
				return -1
			}

			if a.off == b.off {
				return 0
			}

			return 1
		})
		prev := a[0]
		r = prev.t.Size()
		for _, v := range a[1:] {
			if prev.off+c.sizeof(nil, prev.t) != v.off {
				return -1
			}

			r += c.sizeof(nil, v.t)
			prev = v
		}
		return r
	}
}

func (c *tux) initEscapedVar(n cc.Node, v *escapedVar, t cc.Type, m *initItems, offs []int64) {
	if len(offs) != 0 && m.isConst(c) {
		switch item := m.m[offs[0]][0]; {
		case len(m.m) == 1 && c.isScalarType(t):
			// ok
		case c.isAggType(t) && c.sizeof(n, t) <= 16:
			//
		case len(m.m) == 1 && item.t.Kind() == cc.Array && c.isConstExpr(item.n):
			// ok
		case len(m.m) == 1 && (c.isIntegerType(item.t) || c.isFloatingPointType(item.t)):
			// ok
		default:
			c.initEscapedVarConst(n, v, t, m, offs)
			return
		}
	}

	if dbgInit {
		trc("==== t=%s(%v)", t, t.Size())
		indent++
		defer func() { indent-- }()
		for _, off := range offs {
			for _, item := range m.m[off] {
				sz := c.sizeof(item.n, item.t)
				trc("%v: off=%v(%v) t=%v sz=%v e=%v", item.n.Position(), off, item.bo(), item.t, sz, cc.NodeSource(item.n))
			}
		}
	}
	zeroed := false
	switch t.Kind() {
	case cc.Struct, cc.Union, cc.Array:
		if c.initSize(m.s) == c.sizeof(n, t) {
			break
		}

		p := c.temp("%s add %%.bp., %v\n", c.wordTag, v.offset)
		c.memzero(n, p, c.sizeof(n, t))
		zeroed = true
	}
	for _, item := range m.s {
		off := item.off
		if zeroed {
			switch x := item.n.Value().(type) {
			case cc.Int64Value:
				if x == 0 {
					continue
				}
			case cc.UInt64Value:
				if x == 0 {
					continue
				}
			case cc.Float64Value:
				if x == 0 {
					continue
				}
			}
		}
		p := c.temp("%s add %%.bp., %v\n", c.wordTag, v.offset+off)
		if bf := item.bf(); bf != nil {
			v := c.expr(item.n, rvalue, item.t)
			c.store(item.n, item.t, v, &bitfieldPtr{bf, p})
			continue
		}

		switch item.t.Kind() {
		case cc.Array:
			at := item.t.(*cc.ArrayType)
			et := at.Elem()
			switch x := item.n.Value().(type) {
			case cc.StringValue:
				switch et.Size() {
				case 1:
					switch al, sl := at.Len(), int64(len(x)); {
					case al > sl:
						switch {
						case zeroed:
							c.w("\tcall $memcpy(%s %s, %[1]s %[3]s, %[1]s %[4]v)\n", c.wordTag, p, c.addString(string(x)), sl)
						default:
							c.err(item.n, "internal error: %s al=%v sl=%v", cc.NodeSource(item.n), al, sl)
							return
						}
					default: // al <= sl
						c.w("\tcall $memcpy(%s %s, %[1]s %[3]s, %[1]s %[4]v)\n", c.wordTag, p, c.addString(string(x)), al)
					}
				default:
					c.err(item.n, "internal error: %s %v", cc.NodeSource(item.n), et.Size())
					return
				}
			case cc.UTF32StringValue:
				switch et.Size() {
				case 4:
					switch al, sl := at.Len(), int64(len(x)); {
					case al > sl:
						switch {
						case zeroed:
							c.w("\tcall $memcpy(%s %s, %[1]s %[3]s, %[1]s %[4]v)\n", c.wordTag, p, c.addString(string(x)), 4*sl)
						default:
							c.err(item.n, "internal error: %s al=%v sl=%v", cc.NodeSource(item.n), al, sl)
							return
						}
					default: // al <= sl
						c.w("\tcall $memcpy(%s %s, %[1]s %[3]s, %[1]s %[4]v)\n", c.wordTag, p, c.addString(c.littleEndianUTF32string(x)), 4*al)
					}
				default:
					c.err(item.n, "internal error: %s %v", cc.NodeSource(item.n), et.Size())
					return
				}
			default:
				c.err(item.n, "internal error: %s %T", cc.NodeSource(item.n), x)
				return
			}
		default:
			switch {
			case c.isAggType(item.t):
				e := c.expr(item.n, aggRvalue, item.t)
				c.blit(n, e, p, item.t.Size())
			default:
				e := c.expr(item.n, rvalue, item.t)
				c.w("\tstore%s %s, %s\n", c.extType(n, item.t), e, p)
			}
		}
	}
}

func (c *tux) initStaticVar(n cc.Node, v variable, t cc.Type, m *initItems, offs []int64) {
	noff := int64(-1)
	var size int64
	if dbgInit {
		trc("==== t=%s(%v)", t, t.Size())
		indent++
		defer func() { indent-- }()
		for _, off := range offs {
			for _, item := range m.m[off] {
				sz := c.sizeof(item.n, item.t)
				trc("%v: f=%s off=%v(%v) t=%v sz=%v e=%v", item.n.Position(), item.nm(), off, item.bo(), item.t, sz, cc.NodeSource(item.n))
			}
		}
	}
outer:
	for i, off := range offs {
		for j, item := range m.m[off] {
			if bf := item.bf(); bf != nil {
				if j != 0 {
					c.err(item.n, "internal error: %s f=%s t=%s", cc.NodeSource(item.n), bf.Name(), item.t)
					return
				}

				if dbgInit {
					trc("off=%v noff=%v", off, noff)
				}
				switch {
				case noff < 0 && off != 0:
					c.w("\tz %v,\n", off)
					if dbgInit {
						trc("z %v", off)
					}
				case noff >= 0 && off > noff:
					c.w("\tz %v,\n", off-noff)
					if dbgInit {
						trc("z %v", off-noff)
					}
				}
				switch {
				case i+1 == len(offs):
					noff = t.Size()
					if dbgInit {
						trc("noff=%v (last)", noff)
					}
				default:
					noff = offs[i+1]
					if dbgInit {
						trc("noff=%v (not last)", noff)
					}
				}
				nb := noff - off
				size = off + nb
				var bits, mask uint64
				bitLen := 0
				if dbgInit {
					trc("off=%v noff=%v size=%v nb=%v", off, noff, size, nb)
				}
				for _, item := range m.m[off] {
					bo := item.bo()
					if bo < 0 {
						c.err(item.n, "internal error: %s f=%s t=%s", cc.NodeSource(item.n), bf.Name(), item.t)
						return
					}

					bf := item.bf()
					mask |= bf.Mask()
					v := c.expr(item.n, constRvalue, item.t)
					switch x := v.(type) {
					case int64Value:
						bits |= (uint64(x) << bo) & bf.Mask()
					case uint64Value:
						bits |= (uint64(x) << bo) & bf.Mask()
					default:
						c.err(item.n, "internal error: %s f=%s t=%s %T", cc.NodeSource(item.n), bf.Name(), item.t, x)
						return
					}
					bitLen = max(bitLen, bf.OffsetBits()+int(bf.ValueBits()))
				}
				var nbytes int64
				switch {
				case bitLen <= 8:
					nbytes = 1
					c.w("\tb %v,\n", bits)
				case bitLen <= 16:
					nbytes = 2
					c.w("\th %v,\n", bits)
				case bitLen <= 32:
					nbytes = 4
					c.w("\tw %v,\n", bits)
				case bitLen <= 64:
					nbytes = 8
					c.w("\tl %v,\n", bits)
				default:
					c.err(item.n, "internal error: %s f=%s t=%s nb=%v", cc.NodeSource(item.n), bf.Name(), item.t, nb)
					return
				}
				if nn := nb - nbytes; nn > 0 {
					c.w("\tz %v,\n", nn)
				}
				continue outer
			}

			sz := c.sizeof(item.n, item.t)
			if sz == 0 {
				continue
			}

			size = off + sz
			switch {
			case noff < 0 && off != 0:
				c.w("\tz %v,\n", off)
			case noff >= 0 && off > noff:
				c.w("\tz %v,\n", off-noff)
			}
			switch x := item.n.Value().(type) {
			case *cc.UnknownValue:
				c.w("\t%s %s,\n", c.extType(n, item.t), c.expr(item.n, constRvalue, item.t))
			case cc.Int64Value:
				c.w("\t%s %s,\n", c.extType(n, item.t), c.value(item.n, constRvalue, item.t, x, false))
			case cc.UInt64Value:
				switch {
				case item.t.Kind() == cc.Ptr && x != 0:
					c.w("\t%s %s,\n", c.extType(n, item.t), c.expr(item.n, constRvalue, item.t))
				default:
					c.w("\t%s %s,\n", c.extType(n, item.t), c.value(item.n, constRvalue, item.t, x, false))
				}
			case cc.StringValue:
				s := string(x)
				switch item.t.Kind() {
				case cc.Array:
					at := item.t.(*cc.ArrayType)
					al := int(at.Len())
					if al < 0 {
						c.err(n, "internal error: %T %s", x, cc.NodeSource(n))
						return
					}

					et := at.Elem()
					switch et.Size() {
					case 1:
						if len(s) > al {
							s = s[:al]
						}
						switch et.Kind() {
						case cc.Char, cc.SChar, cc.UChar:
							c.w("\t%s,\n", c.safeString(s))
							if len(s) < al {
								c.w("\tz %v,\n", al-len(s))
							}
						default:
							c.err(item.n, "internal error: %v", item.t)
							return
						}
					default:
						c.err(n, "internal error: %s %v", cc.NodeSource(n), et.Size())
						return
					}
				case cc.Ptr:
					c.w("\t%s %s,\n", c.extType(n, item.t), c.addString(s))
				default:
					c.err(item.n, "internal error: %s %v %v %v %v", cc.NodeSource(item.n), off, sz, t, item.t)
					return
				}
			case cc.Float64Value:
				c.w("\t%s %s,\n", c.extType(n, item.t), c.value(item.n, constRvalue, item.t, x, false))
			case *cc.LongDoubleValue:
				c.w("\t%s %s,\n", c.extType(n, item.t), c.value(item.n, constRvalue, item.t, x, false))
			case *cc.ZeroValue:
				// nop
			case cc.UTF32StringValue:
				switch t.Kind() {
				case cc.Array:
					at := t.(*cc.ArrayType)
					if at.Len() < 0 {
						c.err(n, "internal error: %s %T", cc.NodeSource(n), x)
						return
					}

					et := at.Elem()
					switch et.Size() {
					case 4:
						switch al, sl := at.Len(), int64(len(x)); {
						case al < sl:
							c.err(n, "internal error: %s al=%v sl=%v", cc.NodeSource(n), al, sl)
							return
						default: // al <= sl
							for _, v := range x[:al] {
								c.w("\tw %v,\n", v)
							}
						}
					default:
						c.err(n, "internal error: %s %v", cc.NodeSource(n), et.Size())
						return
					}
				default:
					c.err(n, "internal error: %s %v", cc.NodeSource(n), t.Kind())
					return
				}
			default:
				c.err(n, "internal error: %s %T", cc.NodeSource(n), x)
				return
			}
			noff = off + c.sizeof(item.n, item.t)
		}
	}
	if n := c.sizeof(n, t) - size; n != 0 {
		c.w("\tz %v,\n", n)
	}
}

func (c *tux) initComplitConst(n cc.Node, v *complitVar, t cc.Type, m *initItems, offs []int64) {
	nm := fmt.Sprintf("$.ci%v", c.id())
	p := c.temp("%s add %%.bp., %v\n", c.wordTag, v.offset)
	c.w("\tcall $memcpy(%s %s, %[1]s %[3]s, %[1]s %[4]v)\n", c.wordTag, p, nm, c.sizeof(n, t))
	c.fn.post = append(c.fn.post, func() {
		c.w("data %s = align %d {\n", nm, t.Align())
		c.initStaticVar(n, v, t, m, offs)
		c.w("}\n")
	})
}

func (c *tux) initComplit(n cc.Node, v *complitVar, t cc.Type, m *initItems, offs []int64) {
	if len(offs) != 0 && m.isConst(c) {
		switch item := m.m[offs[0]][0]; {
		case len(m.m) == 1 && c.isScalarType(t):
			// ok
		case c.isAggType(t) && c.sizeof(n, t) <= 16:
			//
		case len(m.m) == 1 && item.t.Kind() == cc.Array && c.isConstExpr(item.n):
			// ok
		case len(m.m) == 1 && (c.isIntegerType(item.t) || c.isFloatingPointType(item.t)):
			// ok
		default:
			c.initComplitConst(n, v, t, m, offs)
			return
		}
	}

	zeroed := false
	switch t.Kind() {
	case cc.Struct, cc.Union, cc.Array:
		if c.initSize(m.s) == c.sizeof(n, t) {
			break
		}

		p := c.temp("%s add %%.bp., %v\n", c.wordTag, v.offset)
		c.memzero(n, p, c.sizeof(n, t))
		zeroed = true
	}
	for _, item := range m.s {
		off := item.off
		if bf := item.bf(); bf != nil {
			p := c.temp("%s add %%.bp., %v\n", c.wordTag, v.offset+off)
			v := c.expr(item.n, rvalue, item.t)
			c.store(item.n, item.t, v, &bitfieldPtr{bf, p})
			continue
		}

		if zeroed {
			switch x := item.n.Value().(type) {
			case cc.Int64Value:
				if x == 0 {
					continue
				}
			case cc.UInt64Value:
				if x == 0 {
					continue
				}
			case cc.Float64Value:
				if x == 0 {
					continue
				}
			}
		}
		p := c.temp("%s add %%.bp., %v\n", c.wordTag, v.offset+off)
		switch {
		case c.isAggType(item.t):
			e := c.expr(item.n, aggRvalue, item.t)
			c.blit(n, e, p, item.t.Size())
		case c.isAggType(item.n.Type()):
			e := c.expr(item.n, aggRvalue, item.t)
			c.blit(n, e, p, item.n.Type().Size())
		default:
			e := c.expr(item.n, rvalue, item.t)
			c.w("\tstore%s %s, %s\n", c.extType(n, item.t), e, p)
		}
	}
}

// Outer
func (c *tux) initializerList(n *cc.InitializerList, v variable, t cc.Type) {
	if dbgInit {
		trc("==== %v (IN): t=%v(%v)", n.Position(), t, t.Size())
		indent++
		defer func() {
			indent--
			trc("%v: (OUT): t=%v(%v)", n.Position(), t, t.Size())
		}()
	}
	c.initializer(
		&cc.Initializer{
			Case:            cc.InitializerInitList,
			InitializerList: n,
		},
		v,
		t,
	)
}

// Outer
func (c *tux) initializer(n *cc.Initializer, v variable, t cc.Type) {
	if dbgInit {
		trc("==== %v: (IN): t=%v(%v)", n.Position(), t, t.Size())
		indent++
		defer func() {
			indent--
			trc("%v: (OUT): t=%v(%v)", n.Position(), t, t.Size())
		}()
	}
	m := &initItems{m: map[int64][]*initItem{}}
	c.init(n, 0, t, m, nil)
	for _, v := range m.m {
		sort.Slice(v, func(i, j int) bool {
			return v[i].bo() < v[j].bo()
		})
	}
	var offs []int64
	for k := range m.m {
		offs = append(offs, k)
	}
	slices.Sort(offs)
	switch x := v.(type) {
	case *localVar:
		c.initLocalVar(n, x, t, m, offs)
	case *escapedVar:
		c.initEscapedVar(n, x, t, m, offs)
	case *staticVar:
		c.initStaticVar(n, x, t, m, offs)
	case *complitVar:
		c.initComplit(n, x, t, m, offs)
	default:
		c.err(n, "internal error: %s %v %v %v", cc.NodeSource(n), x, t, m)
		return
	}
}

func (c *tux) init(n *cc.Initializer, off int64, t cc.Type, m *initItems, f *cc.Field) {
	if dbgInit {
		indent++
		defer func() { indent-- }()
	}
	switch n.Case {
	case cc.InitializerExpr: // AssignmentExpression
		if dbgInit {
			trc("%v: case=%v off=%v t=%v(%v): %s", n.Position(), n.Case, off, t, t.Size(), cc.NodeSource(n))
		}
		switch x := unparen(n.AssignmentExpression).(type) {
		case *cc.PostfixExpression:
			switch x.Case {
			case cc.PostfixExpressionComplit:
				r := newInitListReader(x.InitializerList)
				c.initList(n, r, off, t, m, f)
				if n := r.peek(); n != nil {
					c.err(n, "initializer not consumed")
				}
				return
			}
		}

		m.add(off, f, n.AssignmentExpression, t)
		if dbgInit {
			trc("m[%v]=%s", off, cc.NodeSource(n.AssignmentExpression))
		}
	case cc.InitializerInitList: // '{' InitializerList ',' '}'
		if dbgInit {
			trc("%v: case=%v off=%v t=%v(%v): %s", n.Position(), n.Case, off, t, t.Size(), cc.NodeSource(n))
		}
		r := newInitListReader(n.InitializerList)
		c.initList(n, r, off, t, m, f)
		if n := r.peek(); n != nil {
			c.err(n, "initializer not consumed")
		}
	default:
		c.err(n, "internal error %T.%s", n, n.Case)
	}
}

func (c *tux) initList(n cc.Node, r *initListReader, off int64, t cc.Type, m *initItems, f *cc.Field) {
	if dbgInit {
		indent++
		defer func() { indent-- }()
	}
	switch t.Kind() {
	case cc.Array:
		if dbgInit {
			trc("%v: kind=%v off=%v t=%v(%v): %s", n.Position(), t.Kind(), off, t, t.Size(), cc.NodeSource(r.peek()))
		}
		c.initArray(n, r, off, t.(*cc.ArrayType), m)
	case cc.Struct:
		if dbgInit {
			trc("%v: kind=%v off=%v t=%v(%v): %s", n.Position(), t.Kind(), off, t, t.Size(), cc.NodeSource(r.peek()))
		}
		c.initStruct(n, r, off, t.(*cc.StructType), m)
	case cc.Union:
		if dbgInit {
			trc("%v: kind=%v off=%v t=%v(%v): %s", n.Position(), t.Kind(), off, t, t.Size(), cc.NodeSource(r.peek()))
		}
		c.initUnion(n, r, off, t.(*cc.UnionType), m)
	default:
		if dbgInit {
			trc("%v: kind=%v off=%v t=%v:(%v) %s", n.Position(), t.Kind(), off, t, t.Size(), cc.NodeSource(r.peek()))
		}
		ln := r.peek()
		r.consume()
		c.init(ln.Initializer, off, t, m, f)
	}
}

func (c *tux) indexDesignator(n *cc.Designator) (r int64) {
	r = -1
	switch n.Case {
	case cc.DesignatorIndex: // '[' ConstantExpression ']'
		switch x := c.value(n.ConstantExpression, constRvalue, n.ConstantExpression.Type(), n.ConstantExpression.Value(), false).(type) {
		case int64Value:
			r = int64(x)
		case uint64Value:
			if x <= math.MaxInt64 {
				r = int64(x)
			}
		case float32Value:
			if x >= 0 && x <= math.MaxInt64 {
				r = int64(x)
			}
		case float64Value:
			if x >= 0 && x <= math.MaxInt64 {
				r = int64(x)
			}
		}
	}
	if r < 0 {
		c.err(n, "invalid index designator: %s", cc.NodeSource(n))
	}
	return r
}

func (c *tux) initArray(n cc.Node, r *initListReader, off int64, t *cc.ArrayType, m *initItems) {
	if dbgInit {
		trc("(%s IN) %v: off=%v t=%v(%v): %s", t.Kind(), n.Position(), off, t, t.Size(), cc.NodeSource(r.peek()))
		indent++
		defer func() {
			indent--
			trc("(%s OUT) %v: off=%v t=%v(%v): %s", t.Kind(), n.Position(), off, t, t.Size(), cc.NodeSource(r.peek()))
		}()
	}
	limit := t.Len()
	if limit < 0 {
		c.err(n, "unsupported type: %s", t)
		return
	}

	et := t.Elem()
	esz := c.sizeof(n, et)
	ln := r.peek()
	if ln == nil {
		return
	}

	if ln.Initializer.Case == cc.InitializerExpr {
		switch et.Kind() {
		case cc.Char, cc.SChar, cc.UChar:
			switch ln.Initializer.AssignmentExpression.Value().(type) {
			case cc.StringValue:
				r.consume()
				m.add(off, nil, ln.Initializer.AssignmentExpression, t)
				return
			}
		}
	}
	for ix := int64(0); ; ix++ {
		ln := r.peek()
		if ln == nil {
			return
		}

		switch d := r.peekDesignator(); {
		case d != nil:
			ix = c.indexDesignator(d)
			r.consumeDesignator()
			if ix < 0 || ix >= limit {
				c.err(d, "invalid designator index %v: out of range [0, %v)", ix, limit)
				return
			}
		case ix >= limit:
			return
		}

		switch et.Kind() {
		case cc.Array, cc.Struct, cc.Union:
			switch ln.Initializer.Case {
			case cc.InitializerExpr:
				c.initList(ln.Initializer, r, off+ix*esz, et, m, nil)
			case cc.InitializerInitList:
				r.consume()
				c.init(ln.Initializer, off+ix*esz, et, m, nil)
			}
		default:
			switch ln.Initializer.Case {
			case cc.InitializerExpr:
				r.consume()
				c.init(ln.Initializer, off+ix*esz, et, m, nil)
			case cc.InitializerInitList:
				c.err(ln.Initializer, "internal error: %s", cc.NodeSource(ln.Initializer))
				return
			}
		}
	}
}

type fielder interface {
	FieldByName(s string) *cc.Field
}

func (c *tux) fieldDesignator(n *cc.Designator, t fielder) (r *cc.Field) {
	var fn string
	switch n.Case {
	case cc.DesignatorIndex: // '[' ConstantExpression ']'
		c.err(n, "invalid field designator: %s", cc.NodeSource(n))
		return nil
	case cc.DesignatorIndex2: // '[' ConstantExpression "..." ConstantExpression ']'
		c.err(n, "not supported: %s", cc.NodeSource(n))
		return nil
	case cc.DesignatorField: // '.' IDENTIFIER
		fn = n.Token2.SrcStr()
	case cc.DesignatorField2: // IDENTIFIER ':'
		fn = n.Token.SrcStr()
	default:
		c.err(n, "internal error %T.%s", n, n.Case)
		return nil
	}

	if r = t.FieldByName(fn); r == nil {
		c.err(n, "type %s has no field %s", t, fn)
	}
	return r
}

func (c *tux) initStruct(n cc.Node, r *initListReader, off int64, t *cc.StructType, m *initItems) {
	if dbgInit {
		trc("(%s IN) %v: off=%v t=%v(%v): %s", t.Kind(), n.Position(), off, t, t.Size(), cc.NodeSource(r.peek()))
		indent++
		defer func() {
			indent--
			trc("(%s OUT) %v: off=%v t=%v(%v): %s", t.Kind(), n.Position(), off, t, t.Size(), cc.NodeSource(r.peek()))
		}()
	}
	limit := t.NumFields()
	var f *cc.Field
	first := true
	for ix := 0; ; ix++ {
		ln := r.peek()
		if ln == nil {
			return
		}

		switch d := r.peekDesignator(); {
		case d != nil:
			if dbgInit {
				trc("designator=%s in t=%s", cc.NodeSource(d), t)
			}
			if f = c.fieldDesignator(d, t); f == nil {
				r.consume()
				continue
			}

			r.consumeDesignator()
			ix = f.Index()
		default:
			if first {
				if ln.Initializer.Case == cc.InitializerExpr && c.isAggType(ln.Initializer.AssignmentExpression.Type()) && ln.Initializer.AssignmentExpression.Type().IsCompatible(t) {
					r.consume()
					m.add(off, nil, ln.Initializer.AssignmentExpression, t)
					return
				}
			}

			if ix == limit {
				return
			}

			f = t.FieldByIndex(ix)
			for f.IsBitfield() && f.Name() == "" {
				ix++
				if ix == limit {
					return
				}

				f = t.FieldByIndex(ix)
			}
		}
		first = false
		if dbgInit {
			trc("f=%q ix=%v ft=%v %v", f.Name(), ix, f.Type(), f.Type().Kind())
		}
		if f.IsFlexibleArrayMember() {
			c.err(n, "internal error: %s", cc.NodeSource(n))
			return
		}

		switch f.Type().Kind() {
		case cc.Array, cc.Struct, cc.Union:
			switch ln.Initializer.Case {
			case cc.InitializerExpr:
				c.initList(ln.Initializer, r, off+f.Offset(), f.Type(), m, nil)
			case cc.InitializerInitList:
				r.consume()
				c.init(ln.Initializer, off+f.Offset(), f.Type(), m, nil)
			}
		default:
			switch ln.Initializer.Case {
			case cc.InitializerExpr:
				r.consume()
				c.init(ln.Initializer, off+f.Offset(), f.Type(), m, f)
			case cc.InitializerInitList:
				c.err(ln.Initializer, "internal error: %s", cc.NodeSource(ln.Initializer))
				return
			}
		}
	}
}

func (c *tux) initUnion(n cc.Node, r *initListReader, off int64, t *cc.UnionType, m *initItems) {
	if dbgInit {
		trc("(%s IN) %v: off=%v t=%v(%v): %s", t.Kind(), n.Position(), off, t, t.Size(), cc.NodeSource(r.peek()))
		indent++
		defer func() {
			indent--
			trc("(%s OUT) %v: off=%v t=%v(%v): %s", t.Kind(), n.Position(), off, t, t.Size(), cc.NodeSource(r.peek()))
		}()
	}
	limit := 1
	var f *cc.Field
	for ix := 0; ix < limit; ix++ {
		ln := r.peek()
		if ln == nil {
			return
		}

		switch d := r.peekDesignator(); {
		case d != nil:
			if dbgInit {
				trc("designator=%s in t=%s", cc.NodeSource(d), t)
			}
			if f = c.fieldDesignator(d, t); f == nil {
				r.consume()
				continue
			}

			ix = f.Index()
			if pt := f.ParentType(); pt != nil && pt != t && c.isAggType(pt) {
				c.initList(ln.Initializer, r, off+f.Offset(), pt, m, nil)
				continue
			}

			r.consumeDesignator()
		default:
			if ln.Initializer.Case == cc.InitializerExpr && c.isAggType(ln.Initializer.AssignmentExpression.Type()) && ln.Initializer.AssignmentExpression.Type().IsCompatible(t) {
				r.consume()
				m.add(off, nil, ln.Initializer.AssignmentExpression, t)
				return
			}

			f = t.FieldByIndex(ix)
			for f.IsBitfield() && f.Name() == "" {
				ix++
				if ix == t.NumFields() {
					return
				}

				f = t.FieldByIndex(ix)
			}
		}
		if dbgInit {
			trc("f=%q ix=%v ft=%v %v", f.Name(), ix, f.Type(), f.Type().Kind())
		}
		switch f.Type().Kind() {
		case cc.Array, cc.Struct, cc.Union:
			switch ln.Initializer.Case {
			case cc.InitializerExpr:
				c.initList(ln.Initializer, r, off+f.Offset(), f.Type(), m, nil)
			case cc.InitializerInitList:
				r.consume()
				c.init(ln.Initializer, off+f.Offset(), f.Type(), m, nil)
			}
		default:
			switch ln.Initializer.Case {
			case cc.InitializerExpr:
				r.consume()
				c.init(ln.Initializer, off+f.Offset(), f.Type(), m, f)
			case cc.InitializerInitList:
				c.err(ln.Initializer, "internal error: %s", cc.NodeSource(ln.Initializer))
				return
			}
		}
	}
}
