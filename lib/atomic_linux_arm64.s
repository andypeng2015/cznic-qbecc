//go:build ignore
	.arch armv8-a
	.file	"atomic.c"
	.text
	.align	2
	.type	__atomic_loadInt16, %function
__atomic_loadInt16:
.LFB0:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldarh	w0, [x0]
	and	w0, w0, 65535
	sxth	w1, w0
	ldr	x0, [sp, 16]
	strh	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE0:
	.size	__atomic_loadInt16, .-__atomic_loadInt16
	.align	2
	.type	__atomic_loadInt32, %function
__atomic_loadInt32:
.LFB1:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldar	w0, [x0]
	mov	w1, w0
	ldr	x0, [sp, 16]
	str	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE1:
	.size	__atomic_loadInt32, .-__atomic_loadInt32
	.align	2
	.type	__atomic_loadInt64, %function
__atomic_loadInt64:
.LFB2:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldar	x0, [x0]
	mov	x1, x0
	ldr	x0, [sp, 16]
	str	x1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE2:
	.size	__atomic_loadInt64, .-__atomic_loadInt64
	.align	2
	.type	__atomic_loadInt8, %function
__atomic_loadInt8:
.LFB3:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldarb	w0, [x0]
	and	w0, w0, 255
	sxtb	w1, w0
	ldr	x0, [sp, 16]
	strb	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE3:
	.size	__atomic_loadInt8, .-__atomic_loadInt8
	.align	2
	.type	__atomic_loadUint16, %function
__atomic_loadUint16:
.LFB4:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldarh	w0, [x0]
	and	w1, w0, 65535
	ldr	x0, [sp, 16]
	strh	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE4:
	.size	__atomic_loadUint16, .-__atomic_loadUint16
	.align	2
	.type	__atomic_loadUint32, %function
__atomic_loadUint32:
.LFB5:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldar	w1, [x0]
	ldr	x0, [sp, 16]
	str	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE5:
	.size	__atomic_loadUint32, .-__atomic_loadUint32
	.align	2
	.type	__atomic_loadUint64, %function
__atomic_loadUint64:
.LFB6:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldar	x1, [x0]
	ldr	x0, [sp, 16]
	str	x1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE6:
	.size	__atomic_loadUint64, .-__atomic_loadUint64
	.align	2
	.type	__atomic_loadUint8, %function
__atomic_loadUint8:
.LFB7:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldarb	w0, [x0]
	and	w1, w0, 255
	ldr	x0, [sp, 16]
	strb	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE7:
	.size	__atomic_loadUint8, .-__atomic_loadUint8
	.align	2
	.type	__atomic_load_nInt16, %function
__atomic_load_nInt16:
.LFB8:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldarh	w0, [x0]
	and	w0, w0, 65535
	sxth	w0, w0
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE8:
	.size	__atomic_load_nInt16, .-__atomic_load_nInt16
	.align	2
	.type	__atomic_load_nInt32, %function
__atomic_load_nInt32:
.LFB9:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldar	w0, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE9:
	.size	__atomic_load_nInt32, .-__atomic_load_nInt32
	.align	2
	.type	__atomic_load_nInt64, %function
__atomic_load_nInt64:
.LFB10:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldar	x0, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE10:
	.size	__atomic_load_nInt64, .-__atomic_load_nInt64
	.align	2
	.type	__atomic_load_nInt8, %function
__atomic_load_nInt8:
.LFB11:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldarb	w0, [x0]
	and	w0, w0, 255
	sxtb	w0, w0
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE11:
	.size	__atomic_load_nInt8, .-__atomic_load_nInt8
	.align	2
	.type	__atomic_load_nUint16, %function
__atomic_load_nUint16:
.LFB12:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldarh	w0, [x0]
	and	w0, w0, 65535
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE12:
	.size	__atomic_load_nUint16, .-__atomic_load_nUint16
	.align	2
	.type	__atomic_load_nUint32, %function
__atomic_load_nUint32:
.LFB13:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldar	w0, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE13:
	.size	__atomic_load_nUint32, .-__atomic_load_nUint32
	.align	2
	.type	__atomic_load_nUint64, %function
__atomic_load_nUint64:
.LFB14:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldar	x0, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE14:
	.size	__atomic_load_nUint64, .-__atomic_load_nUint64
	.align	2
	.type	__atomic_load_nUint8, %function
__atomic_load_nUint8:
.LFB15:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldarb	w0, [x0]
	and	w0, w0, 255
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE15:
	.size	__atomic_load_nUint8, .-__atomic_load_nUint8
	.align	2
	.type	__atomic_load_nPtr, %function
__atomic_load_nPtr:
.LFB16:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	ldr	x0, [sp, 8]
	ldar	x0, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE16:
	.size	__atomic_load_nPtr, .-__atomic_load_nPtr
	.align	2
	.type	__atomic_storeInt16, %function
__atomic_storeInt16:
.LFB17:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldrsh	w0, [x0]
	and	w1, w0, 65535
	ldr	x0, [sp, 24]
	stlrh	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE17:
	.size	__atomic_storeInt16, .-__atomic_storeInt16
	.align	2
	.type	__atomic_storeInt32, %function
__atomic_storeInt32:
.LFB18:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldr	w0, [x0]
	mov	w1, w0
	ldr	x0, [sp, 24]
	stlr	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE18:
	.size	__atomic_storeInt32, .-__atomic_storeInt32
	.align	2
	.type	__atomic_storeInt64, %function
__atomic_storeInt64:
.LFB19:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldr	x0, [x0]
	mov	x1, x0
	ldr	x0, [sp, 24]
	stlr	x1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE19:
	.size	__atomic_storeInt64, .-__atomic_storeInt64
	.align	2
	.type	__atomic_storeInt8, %function
__atomic_storeInt8:
.LFB20:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldrsb	w0, [x0]
	and	w1, w0, 255
	ldr	x0, [sp, 24]
	stlrb	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE20:
	.size	__atomic_storeInt8, .-__atomic_storeInt8
	.align	2
	.type	__atomic_storeUint16, %function
__atomic_storeUint16:
.LFB21:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldrh	w1, [x0]
	ldr	x0, [sp, 24]
	stlrh	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE21:
	.size	__atomic_storeUint16, .-__atomic_storeUint16
	.align	2
	.type	__atomic_storeUint32, %function
__atomic_storeUint32:
.LFB22:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldr	w1, [x0]
	ldr	x0, [sp, 24]
	stlr	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE22:
	.size	__atomic_storeUint32, .-__atomic_storeUint32
	.align	2
	.type	__atomic_storeUint64, %function
__atomic_storeUint64:
.LFB23:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldr	x1, [x0]
	ldr	x0, [sp, 24]
	stlr	x1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE23:
	.size	__atomic_storeUint64, .-__atomic_storeUint64
	.align	2
	.type	__atomic_storeUint8, %function
__atomic_storeUint8:
.LFB24:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 16]
	ldrb	w1, [x0]
	ldr	x0, [sp, 24]
	stlrb	w1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE24:
	.size	__atomic_storeUint8, .-__atomic_storeUint8
	.align	2
	.type	__atomic_store_nInt16, %function
__atomic_store_nInt16:
.LFB25:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	strh	w1, [sp, 6]
	str	w2, [sp]
	ldrh	w1, [sp, 6]
	ldr	x0, [sp, 8]
	stlrh	w1, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE25:
	.size	__atomic_store_nInt16, .-__atomic_store_nInt16
	.align	2
	.type	__atomic_store_nInt32, %function
__atomic_store_nInt32:
.LFB26:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	str	w2, [sp]
	ldr	w1, [sp, 4]
	ldr	x0, [sp, 8]
	stlr	w1, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE26:
	.size	__atomic_store_nInt32, .-__atomic_store_nInt32
	.align	2
	.type	__atomic_store_nInt64, %function
__atomic_store_nInt64:
.LFB27:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x1, [sp, 16]
	ldr	x0, [sp, 24]
	stlr	x1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE27:
	.size	__atomic_store_nInt64, .-__atomic_store_nInt64
	.align	2
	.type	__atomic_store_nInt8, %function
__atomic_store_nInt8:
.LFB28:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	strb	w1, [sp, 7]
	str	w2, [sp]
	ldrb	w1, [sp, 7]
	ldr	x0, [sp, 8]
	stlrb	w1, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE28:
	.size	__atomic_store_nInt8, .-__atomic_store_nInt8
	.align	2
	.type	__atomic_store_nUint16, %function
__atomic_store_nUint16:
.LFB29:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	strh	w1, [sp, 6]
	str	w2, [sp]
	ldr	x0, [sp, 8]
	ldrh	w1, [sp, 6]
	stlrh	w1, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE29:
	.size	__atomic_store_nUint16, .-__atomic_store_nUint16
	.align	2
	.type	__atomic_store_nUint32, %function
__atomic_store_nUint32:
.LFB30:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	str	w1, [sp, 4]
	str	w2, [sp]
	ldr	x0, [sp, 8]
	ldr	w1, [sp, 4]
	stlr	w1, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE30:
	.size	__atomic_store_nUint32, .-__atomic_store_nUint32
	.align	2
	.type	__atomic_store_nUint64, %function
__atomic_store_nUint64:
.LFB31:
	.cfi_startproc
	sub	sp, sp, #32
	.cfi_def_cfa_offset 32
	str	x0, [sp, 24]
	str	x1, [sp, 16]
	str	w2, [sp, 12]
	ldr	x0, [sp, 24]
	ldr	x1, [sp, 16]
	stlr	x1, [x0]
	add	sp, sp, 32
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE31:
	.size	__atomic_store_nUint64, .-__atomic_store_nUint64
	.align	2
	.type	__atomic_store_nUint8, %function
__atomic_store_nUint8:
.LFB32:
	.cfi_startproc
	sub	sp, sp, #16
	.cfi_def_cfa_offset 16
	str	x0, [sp, 8]
	strb	w1, [sp, 7]
	str	w2, [sp]
	ldr	x0, [sp, 8]
	ldrb	w1, [sp, 7]
	stlrb	w1, [x0]
	add	sp, sp, 16
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE32:
	.size	__atomic_store_nUint8, .-__atomic_store_nUint8
	.global	__aarch64_ldadd2_acq_rel
	.align	2
	.type	__atomic_fetch_addUint16, %function
__atomic_fetch_addUint16:
.LFB33:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strh	w1, [sp, 22]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrh	w0, [sp, 22]
	bl	__aarch64_ldadd2_acq_rel
	and	w0, w0, 65535
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE33:
	.size	__atomic_fetch_addUint16, .-__atomic_fetch_addUint16
	.global	__aarch64_ldadd4_acq_rel
	.align	2
	.type	__atomic_fetch_addUint32, %function
__atomic_fetch_addUint32:
.LFB34:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	str	w1, [sp, 20]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldr	w0, [sp, 20]
	bl	__aarch64_ldadd4_acq_rel
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE34:
	.size	__atomic_fetch_addUint32, .-__atomic_fetch_addUint32
	.global	__aarch64_ldadd8_acq_rel
	.align	2
	.type	__atomic_fetch_addUint64, %function
__atomic_fetch_addUint64:
.LFB35:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	w2, [sp, 28]
	ldr	x1, [sp, 40]
	ldr	x0, [sp, 32]
	bl	__aarch64_ldadd8_acq_rel
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE35:
	.size	__atomic_fetch_addUint64, .-__atomic_fetch_addUint64
	.global	__aarch64_ldadd1_acq_rel
	.align	2
	.type	__atomic_fetch_addUint8, %function
__atomic_fetch_addUint8:
.LFB36:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strb	w1, [sp, 23]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrb	w0, [sp, 23]
	bl	__aarch64_ldadd1_acq_rel
	and	w0, w0, 255
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE36:
	.size	__atomic_fetch_addUint8, .-__atomic_fetch_addUint8
	.global	__aarch64_ldclr2_acq_rel
	.align	2
	.type	__atomic_fetch_andUint16, %function
__atomic_fetch_andUint16:
.LFB37:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strh	w1, [sp, 22]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrh	w0, [sp, 22]
	mvn	w0, w0
	bl	__aarch64_ldclr2_acq_rel
	and	w0, w0, 65535
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE37:
	.size	__atomic_fetch_andUint16, .-__atomic_fetch_andUint16
	.global	__aarch64_ldclr4_acq_rel
	.align	2
	.type	__atomic_fetch_andUint32, %function
__atomic_fetch_andUint32:
.LFB38:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	str	w1, [sp, 20]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldr	w0, [sp, 20]
	mvn	w0, w0
	bl	__aarch64_ldclr4_acq_rel
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE38:
	.size	__atomic_fetch_andUint32, .-__atomic_fetch_andUint32
	.global	__aarch64_ldclr8_acq_rel
	.align	2
	.type	__atomic_fetch_andUint64, %function
__atomic_fetch_andUint64:
.LFB39:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	w2, [sp, 28]
	ldr	x1, [sp, 40]
	ldr	x0, [sp, 32]
	mvn	x0, x0
	bl	__aarch64_ldclr8_acq_rel
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE39:
	.size	__atomic_fetch_andUint64, .-__atomic_fetch_andUint64
	.global	__aarch64_ldclr1_acq_rel
	.align	2
	.type	__atomic_fetch_andUint8, %function
__atomic_fetch_andUint8:
.LFB40:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strb	w1, [sp, 23]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrb	w0, [sp, 23]
	mvn	w0, w0
	bl	__aarch64_ldclr1_acq_rel
	and	w0, w0, 255
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE40:
	.size	__atomic_fetch_andUint8, .-__atomic_fetch_andUint8
	.global	__aarch64_ldset2_acq_rel
	.align	2
	.type	__atomic_fetch_orUint16, %function
__atomic_fetch_orUint16:
.LFB41:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strh	w1, [sp, 22]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrh	w0, [sp, 22]
	bl	__aarch64_ldset2_acq_rel
	and	w0, w0, 65535
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE41:
	.size	__atomic_fetch_orUint16, .-__atomic_fetch_orUint16
	.global	__aarch64_ldset4_acq_rel
	.align	2
	.type	__atomic_fetch_orUint32, %function
__atomic_fetch_orUint32:
.LFB42:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	str	w1, [sp, 20]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldr	w0, [sp, 20]
	bl	__aarch64_ldset4_acq_rel
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE42:
	.size	__atomic_fetch_orUint32, .-__atomic_fetch_orUint32
	.global	__aarch64_ldset8_acq_rel
	.align	2
	.type	__atomic_fetch_orUint64, %function
__atomic_fetch_orUint64:
.LFB43:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	w2, [sp, 28]
	ldr	x1, [sp, 40]
	ldr	x0, [sp, 32]
	bl	__aarch64_ldset8_acq_rel
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE43:
	.size	__atomic_fetch_orUint64, .-__atomic_fetch_orUint64
	.global	__aarch64_ldset1_acq_rel
	.align	2
	.type	__atomic_fetch_orUint8, %function
__atomic_fetch_orUint8:
.LFB44:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strb	w1, [sp, 23]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrb	w0, [sp, 23]
	bl	__aarch64_ldset1_acq_rel
	and	w0, w0, 255
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE44:
	.size	__atomic_fetch_orUint8, .-__atomic_fetch_orUint8
	.align	2
	.type	__atomic_fetch_subUint16, %function
__atomic_fetch_subUint16:
.LFB45:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strh	w1, [sp, 22]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrh	w0, [sp, 22]
	neg	w0, w0
	bl	__aarch64_ldadd2_acq_rel
	and	w0, w0, 65535
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE45:
	.size	__atomic_fetch_subUint16, .-__atomic_fetch_subUint16
	.align	2
	.type	__atomic_fetch_subUint32, %function
__atomic_fetch_subUint32:
.LFB46:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	str	w1, [sp, 20]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldr	w0, [sp, 20]
	neg	w0, w0
	bl	__aarch64_ldadd4_acq_rel
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE46:
	.size	__atomic_fetch_subUint32, .-__atomic_fetch_subUint32
	.align	2
	.type	__atomic_fetch_subUint64, %function
__atomic_fetch_subUint64:
.LFB47:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	w2, [sp, 28]
	ldr	x1, [sp, 40]
	ldr	x0, [sp, 32]
	neg	x0, x0
	bl	__aarch64_ldadd8_acq_rel
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE47:
	.size	__atomic_fetch_subUint64, .-__atomic_fetch_subUint64
	.align	2
	.type	__atomic_fetch_subUint8, %function
__atomic_fetch_subUint8:
.LFB48:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strb	w1, [sp, 23]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrb	w0, [sp, 23]
	neg	w0, w0
	bl	__aarch64_ldadd1_acq_rel
	and	w0, w0, 255
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE48:
	.size	__atomic_fetch_subUint8, .-__atomic_fetch_subUint8
	.global	__aarch64_ldeor2_acq_rel
	.align	2
	.type	__atomic_fetch_xorUint16, %function
__atomic_fetch_xorUint16:
.LFB49:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strh	w1, [sp, 22]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrh	w0, [sp, 22]
	bl	__aarch64_ldeor2_acq_rel
	and	w0, w0, 65535
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE49:
	.size	__atomic_fetch_xorUint16, .-__atomic_fetch_xorUint16
	.global	__aarch64_ldeor4_acq_rel
	.align	2
	.type	__atomic_fetch_xorUint32, %function
__atomic_fetch_xorUint32:
.LFB50:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	str	w1, [sp, 20]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldr	w0, [sp, 20]
	bl	__aarch64_ldeor4_acq_rel
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE50:
	.size	__atomic_fetch_xorUint32, .-__atomic_fetch_xorUint32
	.global	__aarch64_ldeor8_acq_rel
	.align	2
	.type	__atomic_fetch_xorUint64, %function
__atomic_fetch_xorUint64:
.LFB51:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	w2, [sp, 28]
	ldr	x1, [sp, 40]
	ldr	x0, [sp, 32]
	bl	__aarch64_ldeor8_acq_rel
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE51:
	.size	__atomic_fetch_xorUint64, .-__atomic_fetch_xorUint64
	.global	__aarch64_ldeor1_acq_rel
	.align	2
	.type	__atomic_fetch_xorUint8, %function
__atomic_fetch_xorUint8:
.LFB52:
	.cfi_startproc
	stp	x29, x30, [sp, -32]!
	.cfi_def_cfa_offset 32
	.cfi_offset 29, -32
	.cfi_offset 30, -24
	mov	x29, sp
	str	x0, [sp, 24]
	strb	w1, [sp, 23]
	str	w2, [sp, 16]
	ldr	x1, [sp, 24]
	ldrb	w0, [sp, 23]
	bl	__aarch64_ldeor1_acq_rel
	and	w0, w0, 255
	ldp	x29, x30, [sp], 32
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE52:
	.size	__atomic_fetch_xorUint8, .-__atomic_fetch_xorUint8
	.global	__aarch64_swp2_acq_rel
	.align	2
	.type	__atomic_exchangeUint16, %function
__atomic_exchangeUint16:
.LFB53:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	x2, [sp, 24]
	str	w3, [sp, 20]
	ldr	x0, [sp, 32]
	ldrh	w2, [x0]
	ldr	x0, [sp, 40]
	mov	x1, x0
	mov	w0, w2
	bl	__aarch64_swp2_acq_rel
	and	w1, w0, 65535
	ldr	x0, [sp, 24]
	strh	w1, [x0]
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE53:
	.size	__atomic_exchangeUint16, .-__atomic_exchangeUint16
	.global	__aarch64_swp4_acq_rel
	.align	2
	.type	__atomic_exchangeUint32, %function
__atomic_exchangeUint32:
.LFB54:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	x2, [sp, 24]
	str	w3, [sp, 20]
	ldr	x0, [sp, 32]
	ldr	w0, [x0]
	ldr	x1, [sp, 40]
	bl	__aarch64_swp4_acq_rel
	mov	w1, w0
	ldr	x0, [sp, 24]
	str	w1, [x0]
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE54:
	.size	__atomic_exchangeUint32, .-__atomic_exchangeUint32
	.global	__aarch64_swp8_acq_rel
	.align	2
	.type	__atomic_exchangeUint64, %function
__atomic_exchangeUint64:
.LFB55:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	x2, [sp, 24]
	str	w3, [sp, 20]
	ldr	x0, [sp, 32]
	ldr	x0, [x0]
	ldr	x1, [sp, 40]
	bl	__aarch64_swp8_acq_rel
	mov	x1, x0
	ldr	x0, [sp, 24]
	str	x1, [x0]
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE55:
	.size	__atomic_exchangeUint64, .-__atomic_exchangeUint64
	.global	__aarch64_swp1_acq_rel
	.align	2
	.type	__atomic_exchangeUint8, %function
__atomic_exchangeUint8:
.LFB56:
	.cfi_startproc
	stp	x29, x30, [sp, -48]!
	.cfi_def_cfa_offset 48
	.cfi_offset 29, -48
	.cfi_offset 30, -40
	mov	x29, sp
	str	x0, [sp, 40]
	str	x1, [sp, 32]
	str	x2, [sp, 24]
	str	w3, [sp, 20]
	ldr	x0, [sp, 32]
	ldrb	w2, [x0]
	ldr	x0, [sp, 40]
	mov	x1, x0
	mov	w0, w2
	bl	__aarch64_swp1_acq_rel
	and	w1, w0, 255
	ldr	x0, [sp, 24]
	strb	w1, [x0]
	ldp	x29, x30, [sp], 48
	.cfi_restore 30
	.cfi_restore 29
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE56:
	.size	__atomic_exchangeUint8, .-__atomic_exchangeUint8
	.global	__aarch64_cas2_acq_rel
	.align	2
	.type	__atomic_compare_exchangeUint16, %function
__atomic_compare_exchangeUint16:
.LFB57:
	.cfi_startproc
	stp	x29, x30, [sp, -80]!
	.cfi_def_cfa_offset 80
	.cfi_offset 29, -80
	.cfi_offset 30, -72
	mov	x29, sp
	str	x19, [sp, 16]
	.cfi_offset 19, -64
	str	x0, [sp, 72]
	str	x1, [sp, 64]
	str	x2, [sp, 56]
	strb	w3, [sp, 55]
	str	w4, [sp, 48]
	str	w5, [sp, 44]
	ldr	x0, [sp, 56]
	ldrh	w3, [x0]
	ldr	x1, [sp, 72]
	ldr	x0, [sp, 64]
	ldrh	w19, [x0]
	mov	x2, x1
	mov	w1, w3
	mov	w0, w19
	bl	__aarch64_cas2_acq_rel
	cmp	w0, w19, uxth
	mov	w2, w0
	cset	w0, eq
	cmp	w0, 0
	bne	.L88
	ldr	x1, [sp, 64]
	strh	w2, [x1]
.L88:
	ldr	x19, [sp, 16]
	ldp	x29, x30, [sp], 80
	.cfi_restore 30
	.cfi_restore 29
	.cfi_restore 19
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE57:
	.size	__atomic_compare_exchangeUint16, .-__atomic_compare_exchangeUint16
	.global	__aarch64_cas4_acq_rel
	.align	2
	.type	__atomic_compare_exchangeUint32, %function
__atomic_compare_exchangeUint32:
.LFB58:
	.cfi_startproc
	stp	x29, x30, [sp, -80]!
	.cfi_def_cfa_offset 80
	.cfi_offset 29, -80
	.cfi_offset 30, -72
	mov	x29, sp
	str	x19, [sp, 16]
	.cfi_offset 19, -64
	str	x0, [sp, 72]
	str	x1, [sp, 64]
	str	x2, [sp, 56]
	strb	w3, [sp, 55]
	str	w4, [sp, 48]
	str	w5, [sp, 44]
	ldr	x0, [sp, 56]
	ldr	w1, [x0]
	ldr	x2, [sp, 72]
	ldr	x0, [sp, 64]
	ldr	w19, [x0]
	mov	w0, w19
	bl	__aarch64_cas4_acq_rel
	cmp	w0, w19
	mov	w2, w0
	cset	w0, eq
	cmp	w0, 0
	bne	.L91
	ldr	x1, [sp, 64]
	str	w2, [x1]
.L91:
	ldr	x19, [sp, 16]
	ldp	x29, x30, [sp], 80
	.cfi_restore 30
	.cfi_restore 29
	.cfi_restore 19
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE58:
	.size	__atomic_compare_exchangeUint32, .-__atomic_compare_exchangeUint32
	.global	__aarch64_cas8_acq_rel
	.align	2
	.type	__atomic_compare_exchangeUint64, %function
__atomic_compare_exchangeUint64:
.LFB59:
	.cfi_startproc
	stp	x29, x30, [sp, -80]!
	.cfi_def_cfa_offset 80
	.cfi_offset 29, -80
	.cfi_offset 30, -72
	mov	x29, sp
	str	x19, [sp, 16]
	.cfi_offset 19, -64
	str	x0, [sp, 72]
	str	x1, [sp, 64]
	str	x2, [sp, 56]
	strb	w3, [sp, 55]
	str	w4, [sp, 48]
	str	w5, [sp, 44]
	ldr	x0, [sp, 56]
	ldr	x1, [x0]
	ldr	x2, [sp, 72]
	ldr	x0, [sp, 64]
	ldr	x19, [x0]
	mov	x0, x19
	bl	__aarch64_cas8_acq_rel
	cmp	x0, x19
	mov	x2, x0
	cset	w0, eq
	cmp	w0, 0
	bne	.L94
	ldr	x1, [sp, 64]
	str	x2, [x1]
.L94:
	ldr	x19, [sp, 16]
	ldp	x29, x30, [sp], 80
	.cfi_restore 30
	.cfi_restore 29
	.cfi_restore 19
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE59:
	.size	__atomic_compare_exchangeUint64, .-__atomic_compare_exchangeUint64
	.global	__aarch64_cas1_acq_rel
	.align	2
	.type	__atomic_compare_exchangeUint8, %function
__atomic_compare_exchangeUint8:
.LFB60:
	.cfi_startproc
	stp	x29, x30, [sp, -80]!
	.cfi_def_cfa_offset 80
	.cfi_offset 29, -80
	.cfi_offset 30, -72
	mov	x29, sp
	str	x19, [sp, 16]
	.cfi_offset 19, -64
	str	x0, [sp, 72]
	str	x1, [sp, 64]
	str	x2, [sp, 56]
	strb	w3, [sp, 55]
	str	w4, [sp, 48]
	str	w5, [sp, 44]
	ldr	x0, [sp, 56]
	ldrb	w3, [x0]
	ldr	x1, [sp, 72]
	ldr	x0, [sp, 64]
	ldrb	w19, [x0]
	mov	x2, x1
	mov	w1, w3
	mov	w0, w19
	bl	__aarch64_cas1_acq_rel
	cmp	w0, w19, uxtb
	mov	w2, w0
	cset	w0, eq
	cmp	w0, 0
	bne	.L97
	ldr	x1, [sp, 64]
	strb	w2, [x1]
.L97:
	ldr	x19, [sp, 16]
	ldp	x29, x30, [sp], 80
	.cfi_restore 30
	.cfi_restore 29
	.cfi_restore 19
	.cfi_def_cfa_offset 0
	ret
	.cfi_endproc
.LFE60:
	.size	__atomic_compare_exchangeUint8, .-__atomic_compare_exchangeUint8
	.align	2
	.type	__qbe_sync_synchronize, %function
__qbe_sync_synchronize:
.LFB61:
	.cfi_startproc
	dmb	ish
	nop
	ret
	.cfi_endproc
.LFE61:
	.size	__qbe_sync_synchronize, .-__qbe_sync_synchronize
	.ident	"GCC: (Debian 12.2.0-14+deb12u1) 12.2.0"
	.section	.note.GNU-stack,"",@progbits
