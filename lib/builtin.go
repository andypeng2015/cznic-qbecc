// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

import (
	"fmt"

	"modernc.org/cc/v4"
	"modernc.org/libqbe"
)

type args map[string]any

// Expand built-in template.
//
// %a -> %.n, %b -> %.n+1, ...
// %ret is the return value, if any.
func (c *tux) builtin(s string, args args) (r any) {
	m := map[string]string{}
	for s != "" {
		sigil := s[0]
		s = s[1:]
		switch sigil {
		case '@', '%':
			nm := ""
		loop:
			for s != "" {
				switch ch := s[0]; {
				case ch >= 'a' && ch <= 'z' ||
					ch >= 'A' && ch <= 'Z' ||
					ch >= '0' && ch <= '9' ||
					ch == '_':

					s = s[1:]
					nm += string(ch)
				default:
					break loop
				}
			}
			switch arg, ok := args[nm]; {
			case ok:
				c.w("%s", arg)
			default:
				nm2 := m[nm]
				if nm2 == "" {
					switch sigil {
					case '%':
						nm2 = fmt.Sprintf(".%v", c.fn.id())
					default:
						nm2 = fmt.Sprintf(".%v", c.id())
					}
					m[nm] = nm2
				}
				c.w("%c%s", sigil, nm2)
				if nm == "ret" {
					r = "%" + nm2
				}
			}
		default:
			c.w("%c", sigil)
		}
	}
	return r
}

// int __builtin_clz(unsigned int x);
func (c *tux) builtinClz(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	e := c.expr(n, rvalue, c.ast.UInt)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`
	%ret =w copy 0
	%a =w and %n, 4294901760 # FFFF 0000
	jnz %a, @nza, @za
@za
	%ret =w add %ret, 16
	%n =w shl %n, 16
@nza
	%a =w and %n, 4278190080 # FF00 0000
	jnz %a, @nza2, @za2
@za2
	%ret =w add %ret, 8
	%n =w shl %n, 8
@nza2
	%a =w and %n, 4026531840 # F000 0000
	jnz %a, @nza3, @za3
@za3
	%ret =w add %ret, 4
	%n =w shl %n, 4
@nza3
	%a =w and %n, 3221225472 # C000 0000
	jnz %a, @nza4, @za4
@za4
	%ret =w add %ret, 2
	%n =w shl %n, 2
@nza4
	%a =w and %n, 2147483648 # 8000 0000
	jnz %a, @nza5, @za5
@za5
	%ret =w add %ret, 1
@nza5
`, args{"n": c.temp("w copy %s\n", e)})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// int __builtin_clzl(unsigned long x);
func (c *tux) builtinClzl(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	if c.ast.ULong.Size() == 32 {
		return c.builtinClz(n, mode, t)
	}

	return c.clzll(n, mode, t)
}

// int __builtin_clzll(unsigned long long x);
func (c *tux) clzll(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	e := c.expr(n, rvalue, c.ast.ULongLong)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`
	%ret =w copy 0
	%a =l and %n, 18446744069414584320 # FFFF FFFF 0000 0000
	jnz %a, @nza, @za
@za
	%ret =w add %ret, 32
	%n =l shl %n, 32
@nza
	%a =l and %n, 18446462598732840960 # FFFF 0000 0000 0000
	jnz %a, @nza2, @za2
@za2
	%ret =w add %ret, 16
	%n =l shl %n, 16
@nza2
	%a =l and %n, 18374686479671623680 # FF00 0000 0000 0000
	jnz %a, @nza3, @za3
@za3
	%ret =w add %ret, 8
	%n =l shl %n, 8
@nza3
	%a =l and %n, 17293822569102704640 # F000 0000 0000 0000
	jnz %a, @nza4, @za4
@za4
	%ret =w add %ret, 4
	%n =l shl %n, 4
@nza4
	%a =l and %n, 13835058055282163712 # C000 0000 0000 0000
	jnz %a, @nza5, @za5
@za5
	%ret =w add %ret, 2
	%n =l shl %n, 2
@nza5
	%a =l and %n, 9223372036854775808 # 8000 0000 0000 0000
	jnz %a, @nza6, @za6
@za6
	%ret =w add %ret, 1
@nza6
`, args{"n": c.temp("l copy %s\n", e)})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// int __builtin_ctz (unsigned int x);
func (c *tux) builtinCtz(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	e := c.expr(n, rvalue, c.ast.UInt)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`
	%ret =w copy 0
	%a =w and %n, 65535 # FFFF
	jnz %a, @nza, @za
@za
	%ret =w add %ret, 16
	%n =w shr %n, 16
@nza
	%a =w and %n, 255 # 00FF
	jnz %a, @nza2, @za2
@za2
	%ret =w add %ret, 8
	%n =w shr %n, 8
@nza2
	%a =w and %n, 15 # 000F
	jnz %a, @nza3, @za3
@za3
	%ret =w add %ret, 4
	%n =w shr %n, 4
@nza3
	%a =w and %n, 3
	jnz %a, @nza4, @za4
@za4
	%ret =w add %ret, 2
	%n =w shr %n, 2
@nza4
	%a =w and %n, 1
	jnz %a, @nza5, @za5
@za5
	%ret =w add %ret, 1
@nza5
`, args{"n": c.temp("w copy %s\n", e)})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// int __builtin_ctzl (unsigned long x);
func (c *tux) builtinCtzl(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	if c.ast.ULong.Size() == 32 {
		return c.builtinCtz(n, mode, t)
	}

	return c.builtinCtzll(n, mode, t)
}

// int __builtin_ctzll (unsigned long long);
func (c *tux) builtinCtzll(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	e := c.expr(n, rvalue, c.ast.ULongLong)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`
	%ret =w copy 0
	%a =l and %n, 4294967295 # FFFF FFFF
	jnz %a, @nza, @za
@za
	%ret =w add %ret, 32
	%n =l shr %n, 32
@nza
	%a =l and %n, 65535 # 0000 FFFF
	jnz %a, @nza2, @za2
@za2
	%ret =w add %ret, 16
	%n =l shr %n, 16
@nza2
	%a =l and %n, 255 # 0000 00FF
	jnz %a, @nza3, @za3
@za3
	%ret =w add %ret, 8
	%n =l shr %n, 8
@nza3
	%a =l and %n, 15 # 0000 000F
	jnz %a, @nza4, @za4
@za4
	%ret =w add %ret, 4
	%n =l shr %n, 4
@nza4
	%a =l and %n, 3 # 0000 0003
	jnz %a, @nza5, @za5
@za5
	%ret =w add %ret, 2
	%n =l shr %n, 2
@nza5
	%a =l and %n, 1 # 0000 0001
	jnz %a, @nza6, @za6
@za6
	%ret =w add %ret, 1
@nza6
`, args{"n": c.temp("l copy %s\n", e)})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// int __isfinitef(float x);
func (c *tux) isfinitef(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	e := c.expr(n, rvalue, c.ast.Float)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`
	%exp =w shr %n, 23
	%exp =w and %exp, 255
	%ret =w cnew %exp, 255
`, args{"n": c.temp("w cast %s\n", e)})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// int __isfinite(double x);
func (c *tux) isfinite(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	e := c.expr(n, rvalue, c.ast.Double)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`
	%exp =l shr %n, 52
	%exp =l and %exp, 2047
	%ret =w cnel %exp, 2047
`, args{"n": c.temp("l cast %s\n", e)})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// int __isfinitel(long double x);
func (c *tux) isfinitel(n cc.ExpressionNode, mode mode, t cc.Type) (r any) {
	return c.isfinite(n, mode, t)
}

// _Bool __builtin_add_overflowInt64(int64_t a, int64_t b, int64_t* p);
func (c *tux) builtinAddOverflowInt64(n *cc.ArgumentExpressionList, mode mode, t cc.Type) (r any) {
	a := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	b := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	p := c.expr(n.AssignmentExpression, rvalue, c.ast.PVoid)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`# __builtin_add_overflowInt64
	%sum =l add %a, %b
	storel %sum, %res_ptr
	%a_xor_b =l xor %a, %b
	%same_sign =w csgel %a_xor_b, 0
	%a_xor_sum =l xor %a, %sum
	%diff_sign =w csltl %a_xor_sum, 0
	%ret =w and %same_sign, %diff_sign
`,
			args{
				"a":       c.temp("l copy %s\n", a),
				"b":       c.temp("l copy %s\n", b),
				"res_ptr": c.temp("l copy %s\n", p),
			})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// _Bool __builtin_add_overflowUint64(uint64_t a, uint64_t b, uint64_t* p);
func (c *tux) builtinAddOverflowUint64(n *cc.ArgumentExpressionList, mode mode, t cc.Type) (r any) {
	a := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	b := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	p := c.expr(n.AssignmentExpression, rvalue, c.ast.PVoid)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`# __builtin_add_overflowUint64
	%sum =l add %a, %b
	storel %sum, %res_ptr
	%ret =w cultl %sum, %a
`,
			args{
				"a":       c.temp("l copy %s\n", a),
				"b":       c.temp("l copy %s\n", b),
				"res_ptr": c.temp("l copy %s\n", p),
			})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// _Bool __builtin_mul_overflowInt64(int64_t a, int64_t b, int64_t* p);
func (c *tux) builtinMulOverflowInt64(n *cc.ArgumentExpressionList, mode mode, t cc.Type) (r any) {
	a := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	b := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	p := c.expr(n.AssignmentExpression, rvalue, c.ast.PVoid)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`# __builtin_mul_overflowInt64
	%prod =l mul %a, %b
	storel %prod, %p
	%is_a_min =l ceql %a, 9223372036854775808 # 8000 0000 0000 0000
	%is_b_neg1 =l ceql %b, -1
	%is_special_case =l and %is_a_min, %is_b_neg1
	%ret =w copy 1
	jnz %is_special_case, @done, @check_general
@check_general
	%is_b_zero =l ceql %b, 0
	%ret =w copy 0		
	jnz %is_b_zero, @done, @do_div
@do_div
	%quotient =l div %prod, %b
	%neq_a =l cnel %quotient, %a
	%zero =l copy 0
	%ret =w sub %zero, %neq_a
@done
`,
			args{
				"a": c.temp("l copy %s\n", a),
				"b": c.temp("l copy %s\n", b),
				"p": c.temp("l copy %s\n", p),
			})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// _Bool __builtin_mul_overflowUint64(uint64_t a, uint64_t b, uint64_t* p);
func (c *tux) builtinMulOverflowUint64(n *cc.ArgumentExpressionList, mode mode, t cc.Type) (r any) {
	a := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	b := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	p := c.expr(n.AssignmentExpression, rvalue, c.ast.PVoid)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`# __builtin_mul_overflowUint64
	%c32 =l copy 32
	%c0_l =l copy 0
	%mask32 =l copy -1
	%a_lo =l and %a, %mask32
	%a_hi =l shr %a, %c32
	%b_lo =l and %b, %mask32
	%b_hi =l shr %b, %c32
	%p0 =l mul %a_lo, %b_lo
	%p1 =l mul %a_lo, %b_hi
	%p2 =l mul %a_hi, %b_lo
	%p3 =l mul %a_hi, %b_hi
	%p0_hi =l shr %p0, %c32
	%p1_lo =l and %p1, %mask32
	%p2_lo =l and %p2, %mask32
	%mid_temp =l add %p0_hi, %p1_lo
	%mid =l add %mid_temp, %p2_lo
	%mid_shifted =l shl %mid, %c32
	%p0_lo =l and %p0, %mask32
	%lo_res =l or %mid_shifted, %p0_lo
	storel %lo_res, %p
	%p1_hi =l shr %p1, %c32
	%p2_hi =l shr %p2, %c32
	%mid_hi =l shr %mid, %c32
	%hi_res_temp1 =l add %p3, %p1_hi
	%hi_res_temp2 =l add %hi_res_temp1, %p2_hi
	%hi_res =l add %hi_res_temp2, %mid_hi
	%ret =w cnel %hi_res, %c0_l
`,
			args{
				"a": c.temp("l copy %s\n", a),
				"b": c.temp("l copy %s\n", b),
				"p": c.temp("l copy %s\n", p),
			})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// _Bool __builtin_sub_overflowInt64(int64_t a, int64_t b, int64_t* p);
func (c *tux) builtinSubOverflowInt64(n *cc.ArgumentExpressionList, mode mode, t cc.Type) (r any) {
	a := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	b := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	p := c.expr(n.AssignmentExpression, rvalue, c.ast.PVoid)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`# __builtin_sub_overflowInt64
	%res =l sub %a, %b
	storel %res, %res_ptr
	%sa =l sar %a, 63
	%sb =l sar %b, 63
	%sr =l sar %res, 63
	%ab_signs_differ =l xor %sa, %sb
	%ar_signs_differ =l xor %sa, %sr
	%overflow =l and %ab_signs_differ, %ar_signs_differ
	%is_overflow =l neg %overflow
	%ret =w copy %is_overflow	
`,
			args{
				"a":       c.temp("l copy %s\n", a),
				"b":       c.temp("l copy %s\n", b),
				"res_ptr": c.temp("l copy %s\n", p),
			})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// _Bool __builtin_sub_overflowUint64(uint64_t a, uint64_t b, uint64_t* p);
func (c *tux) builtinSubOverflowUint64(n *cc.ArgumentExpressionList, mode mode, t cc.Type) (r any) {
	a := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	b := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	p := c.expr(n.AssignmentExpression, rvalue, c.ast.PVoid)
	switch mode {
	case rvalue:
		defer func() { r = c.convert(n, t, c.ast.Int, r) }()

		return c.builtin(`# __builtin_sub_overflowUint64
	%sub_val =l sub %a, %b
	storel %sub_val, %res_ptr
	%ret =w cultl %a, %b		
`,
			args{
				"a":       c.temp("l copy %s\n", a),
				"b":       c.temp("l copy %s\n", b),
				"res_ptr": c.temp("l copy %s\n", p),
			})
	default:
		c.err(n, "internal error: %v %s", mode, cc.NodeSource(n))
		return r
	}
}

// void __builtin_va_copy(__builtin_va_list dst, __builtin_va_list src);
func (c *tux) builtinVaCopy(n *cc.ArgumentExpressionList, mode mode, t cc.Type) (r any) {
	n0 := n
	var destIsParam, srcIsParam bool
	if d := c.declaratorOf(n.AssignmentExpression); d != nil {
		destIsParam = d.IsParam()
	}
	dest := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	n = n.ArgumentExpressionList
	if d := c.declaratorOf(n.AssignmentExpression); d != nil {
		srcIsParam = d.IsParam()
	}
	src := c.expr(n.AssignmentExpression, rvalue, c.ast.LongLong)
	args := args{
		"abi":  libqbe.GoABI0SSAVar,
		"dest": c.temp("l copy %s\n", dest),
		"src":  c.temp("l copy %s\n", src),
		"sz":   fmt.Sprint(c.vaListSize),
	}
	switch mode {
	case void:
		switch {
		case !destIsParam && !srcIsParam:
			return c.builtin(`
			call $"memcpy"(l %dest, l %src, l %sz)
`, args)
		case !destIsParam && srcIsParam:
			return c.builtin(`
			jnz %abi, @lnz, @lz
		@lnz
			storel %src, %dest
			jmp @le
		@lz
			call $"memcpy"(l %dest, l %src, l %sz)
		@le
`, args)
		case destIsParam && !srcIsParam:
			return c.builtin(`
			jnz %abi, @lnz, @lz
		@lnz
			%a =l loadl %src
			%dest =l copy %a
			jmp @le
		@lz
			call $"memcpy"(l %dest, l %src, l %sz)
		@le
`, args)
		case destIsParam && srcIsParam:
			return c.builtin(`
			jnz %abi, @lnz, @lz
		@lnz
			%dest =l copy %src
			jmp @le
		@lz
			call $"memcpy"(l %dest, l %src, l %sz)
		@le
`, args)
		}
	default:
		c.err(n0, "internal error: %s %s destIsParam=%v srcIsParam=%v", mode, cc.NodeSource(n0), destIsParam, srcIsParam)
	}
	return r
}
