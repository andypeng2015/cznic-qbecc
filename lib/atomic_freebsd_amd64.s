//go:build ignore
	.file	"atomic.c"
	.text
	.type	__atomic_loadInt16, @function
__atomic_loadInt16:
.L_FB0:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movzwl	(%rax), %eax
	movl	%eax, %edx
	movq	-16(%rbp), %rax
	movw	%dx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE0:
	.size	__atomic_loadInt16, .-__atomic_loadInt16
	.type	__atomic_loadInt32, @function
__atomic_loadInt32:
.L_FB1:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movl	(%rax), %eax
	movl	%eax, %edx
	movq	-16(%rbp), %rax
	movl	%edx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE1:
	.size	__atomic_loadInt32, .-__atomic_loadInt32
	.type	__atomic_loadInt64, @function
__atomic_loadInt64:
.L_FB2:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movq	(%rax), %rax
	movq	%rax, %rdx
	movq	-16(%rbp), %rax
	movq	%rdx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE2:
	.size	__atomic_loadInt64, .-__atomic_loadInt64
	.type	__atomic_loadInt8, @function
__atomic_loadInt8:
.L_FB3:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movzbl	(%rax), %eax
	movl	%eax, %edx
	movq	-16(%rbp), %rax
	movb	%dl, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE3:
	.size	__atomic_loadInt8, .-__atomic_loadInt8
	.type	__atomic_loadUint16, @function
__atomic_loadUint16:
.L_FB4:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movzwl	(%rax), %edx
	movq	-16(%rbp), %rax
	movw	%dx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE4:
	.size	__atomic_loadUint16, .-__atomic_loadUint16
	.type	__atomic_loadUint32, @function
__atomic_loadUint32:
.L_FB5:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movl	(%rax), %edx
	movq	-16(%rbp), %rax
	movl	%edx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE5:
	.size	__atomic_loadUint32, .-__atomic_loadUint32
	.type	__atomic_loadUint64, @function
__atomic_loadUint64:
.L_FB6:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movq	(%rax), %rdx
	movq	-16(%rbp), %rax
	movq	%rdx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE6:
	.size	__atomic_loadUint64, .-__atomic_loadUint64
	.type	__atomic_loadUint8, @function
__atomic_loadUint8:
.L_FB7:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movzbl	(%rax), %edx
	movq	-16(%rbp), %rax
	movb	%dl, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE7:
	.size	__atomic_loadUint8, .-__atomic_loadUint8
	.type	__atomic_load_nInt16, @function
__atomic_load_nInt16:
.L_FB8:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movzwl	(%rax), %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE8:
	.size	__atomic_load_nInt16, .-__atomic_load_nInt16
	.type	__atomic_load_nInt32, @function
__atomic_load_nInt32:
.L_FB9:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movl	(%rax), %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE9:
	.size	__atomic_load_nInt32, .-__atomic_load_nInt32
	.type	__atomic_load_nInt64, @function
__atomic_load_nInt64:
.L_FB10:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movq	(%rax), %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE10:
	.size	__atomic_load_nInt64, .-__atomic_load_nInt64
	.type	__atomic_load_nInt8, @function
__atomic_load_nInt8:
.L_FB11:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movzbl	(%rax), %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE11:
	.size	__atomic_load_nInt8, .-__atomic_load_nInt8
	.type	__atomic_load_nUint16, @function
__atomic_load_nUint16:
.L_FB12:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movzwl	(%rax), %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE12:
	.size	__atomic_load_nUint16, .-__atomic_load_nUint16
	.type	__atomic_load_nUint32, @function
__atomic_load_nUint32:
.L_FB13:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movl	(%rax), %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE13:
	.size	__atomic_load_nUint32, .-__atomic_load_nUint32
	.type	__atomic_load_nUint64, @function
__atomic_load_nUint64:
.L_FB14:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movq	(%rax), %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE14:
	.size	__atomic_load_nUint64, .-__atomic_load_nUint64
	.type	__atomic_load_nUint8, @function
__atomic_load_nUint8:
.L_FB15:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movzbl	(%rax), %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE15:
	.size	__atomic_load_nUint8, .-__atomic_load_nUint8
	.type	__atomic_load_nPtr, @function
__atomic_load_nPtr:
.L_FB16:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movq	-8(%rbp), %rax
	movq	(%rax), %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE16:
	.size	__atomic_load_nPtr, .-__atomic_load_nPtr
	.type	__atomic_storeInt16, @function
__atomic_storeInt16:
.L_FB17:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movzwl	(%rax), %eax
	movzwl	%ax, %edx
	movq	-8(%rbp), %rax
	xchgw	(%rax), %dx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE17:
	.size	__atomic_storeInt16, .-__atomic_storeInt16
	.type	__atomic_storeInt32, @function
__atomic_storeInt32:
.L_FB18:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movl	(%rax), %eax
	movl	%eax, %edx
	movq	-8(%rbp), %rax
	xchgl	(%rax), %edx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE18:
	.size	__atomic_storeInt32, .-__atomic_storeInt32
	.type	__atomic_storeInt64, @function
__atomic_storeInt64:
.L_FB19:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movq	(%rax), %rax
	movq	%rax, %rdx
	movq	-8(%rbp), %rax
	xchgq	(%rax), %rdx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE19:
	.size	__atomic_storeInt64, .-__atomic_storeInt64
	.type	__atomic_storeInt8, @function
__atomic_storeInt8:
.L_FB20:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movzbl	(%rax), %eax
	movzbl	%al, %edx
	movq	-8(%rbp), %rax
	xchgb	(%rax), %dl
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE20:
	.size	__atomic_storeInt8, .-__atomic_storeInt8
	.type	__atomic_storeUint16, @function
__atomic_storeUint16:
.L_FB21:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movzwl	(%rax), %eax
	movzwl	%ax, %edx
	movq	-8(%rbp), %rax
	xchgw	(%rax), %dx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE21:
	.size	__atomic_storeUint16, .-__atomic_storeUint16
	.type	__atomic_storeUint32, @function
__atomic_storeUint32:
.L_FB22:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movl	(%rax), %edx
	movq	-8(%rbp), %rax
	xchgl	(%rax), %edx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE22:
	.size	__atomic_storeUint32, .-__atomic_storeUint32
	.type	__atomic_storeUint64, @function
__atomic_storeUint64:
.L_FB23:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movq	(%rax), %rdx
	movq	-8(%rbp), %rax
	xchgq	(%rax), %rdx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE23:
	.size	__atomic_storeUint64, .-__atomic_storeUint64
	.type	__atomic_storeUint8, @function
__atomic_storeUint8:
.L_FB24:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rax
	movzbl	(%rax), %eax
	movzbl	%al, %edx
	movq	-8(%rbp), %rax
	xchgb	(%rax), %dl
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE24:
	.size	__atomic_storeUint8, .-__atomic_storeUint8
	.type	__atomic_store_nInt16, @function
__atomic_store_nInt16:
.L_FB25:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movw	%ax, -12(%rbp)
	movzwl	-12(%rbp), %eax
	movzwl	%ax, %edx
	movq	-8(%rbp), %rax
	xchgw	(%rax), %dx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE25:
	.size	__atomic_store_nInt16, .-__atomic_store_nInt16
	.type	__atomic_store_nInt32, @function
__atomic_store_nInt32:
.L_FB26:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movl	%edx, -16(%rbp)
	movl	-12(%rbp), %edx
	movq	-8(%rbp), %rax
	xchgl	(%rax), %edx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE26:
	.size	__atomic_store_nInt32, .-__atomic_store_nInt32
	.type	__atomic_store_nInt64, @function
__atomic_store_nInt64:
.L_FB27:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-16(%rbp), %rdx
	movq	-8(%rbp), %rax
	xchgq	(%rax), %rdx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE27:
	.size	__atomic_store_nInt64, .-__atomic_store_nInt64
	.type	__atomic_store_nInt8, @function
__atomic_store_nInt8:
.L_FB28:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movb	%al, -12(%rbp)
	movzbl	-12(%rbp), %eax
	movzbl	%al, %edx
	movq	-8(%rbp), %rax
	xchgb	(%rax), %dl
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE28:
	.size	__atomic_store_nInt8, .-__atomic_store_nInt8
	.type	__atomic_store_nUint16, @function
__atomic_store_nUint16:
.L_FB29:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movw	%ax, -12(%rbp)
	movzwl	-12(%rbp), %edx
	movq	-8(%rbp), %rax
	xchgw	(%rax), %dx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE29:
	.size	__atomic_store_nUint16, .-__atomic_store_nUint16
	.type	__atomic_store_nUint32, @function
__atomic_store_nUint32:
.L_FB30:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movl	%edx, -16(%rbp)
	movq	-8(%rbp), %rax
	movl	-12(%rbp), %edx
	xchgl	(%rax), %edx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE30:
	.size	__atomic_store_nUint32, .-__atomic_store_nUint32
	.type	__atomic_store_nUint64, @function
__atomic_store_nUint64:
.L_FB31:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movq	-16(%rbp), %rdx
	xchgq	(%rax), %rdx
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE31:
	.size	__atomic_store_nUint64, .-__atomic_store_nUint64
	.type	__atomic_store_nUint8, @function
__atomic_store_nUint8:
.L_FB32:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movb	%al, -12(%rbp)
	movzbl	-12(%rbp), %edx
	movq	-8(%rbp), %rax
	xchgb	(%rax), %dl
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE32:
	.size	__atomic_store_nUint8, .-__atomic_store_nUint8
	.type	__atomic_fetch_addUint16, @function
__atomic_fetch_addUint16:
.L_FB33:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movw	%ax, -12(%rbp)
	movzwl	-12(%rbp), %edx
	movq	-8(%rbp), %rax
	lock xaddw	%dx, (%rax)
	movl	%edx, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE33:
	.size	__atomic_fetch_addUint16, .-__atomic_fetch_addUint16
	.type	__atomic_fetch_addUint32, @function
__atomic_fetch_addUint32:
.L_FB34:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movl	%edx, -16(%rbp)
	movq	-8(%rbp), %rax
	movl	-12(%rbp), %edx
	lock xaddl	%edx, (%rax)
	movl	%edx, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE34:
	.size	__atomic_fetch_addUint32, .-__atomic_fetch_addUint32
	.type	__atomic_fetch_addUint64, @function
__atomic_fetch_addUint64:
.L_FB35:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movq	-16(%rbp), %rdx
	lock xaddq	%rdx, (%rax)
	movq	%rdx, %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE35:
	.size	__atomic_fetch_addUint64, .-__atomic_fetch_addUint64
	.type	__atomic_fetch_addUint8, @function
__atomic_fetch_addUint8:
.L_FB36:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movb	%al, -12(%rbp)
	movzbl	-12(%rbp), %edx
	movq	-8(%rbp), %rax
	lock xaddb	%dl, (%rax)
	movl	%edx, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE36:
	.size	__atomic_fetch_addUint8, .-__atomic_fetch_addUint8
	.type	__atomic_fetch_andUint16, @function
__atomic_fetch_andUint16:
.L_FB37:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movw	%ax, -12(%rbp)
	movzwl	-12(%rbp), %esi
	movq	-8(%rbp), %rdx
	movzwl	(%rdx), %eax
.L_52:
	movl	%eax, %edi
	movl	%eax, %ecx
	andl	%esi, %ecx
	lock cmpxchgw	%cx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_52
	movl	%edi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE37:
	.size	__atomic_fetch_andUint16, .-__atomic_fetch_andUint16
	.type	__atomic_fetch_andUint32, @function
__atomic_fetch_andUint32:
.L_FB38:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movl	%edx, -16(%rbp)
	movq	-8(%rbp), %rdx
	movl	(%rdx), %eax
.L_55:
	movl	%eax, %esi
	movl	%eax, %ecx
	andl	-12(%rbp), %ecx
	lock cmpxchgl	%ecx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_55
	movl	%esi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE38:
	.size	__atomic_fetch_andUint32, .-__atomic_fetch_andUint32
	.type	__atomic_fetch_andUint64, @function
__atomic_fetch_andUint64:
.L_FB39:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rdx
	movq	(%rdx), %rax
.L_58:
	movq	%rax, %rsi
	movq	%rax, %rcx
	andq	-16(%rbp), %rcx
	lock cmpxchgq	%rcx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_58
	movq	%rsi, %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE39:
	.size	__atomic_fetch_andUint64, .-__atomic_fetch_andUint64
	.type	__atomic_fetch_andUint8, @function
__atomic_fetch_andUint8:
.L_FB40:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movb	%al, -12(%rbp)
	movzbl	-12(%rbp), %esi
	movq	-8(%rbp), %rdx
	movzbl	(%rdx), %eax
.L_61:
	movl	%eax, %edi
	movl	%eax, %ecx
	andl	%esi, %ecx
	lock cmpxchgb	%cl, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_61
	movl	%edi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE40:
	.size	__atomic_fetch_andUint8, .-__atomic_fetch_andUint8
	.type	__atomic_fetch_orUint16, @function
__atomic_fetch_orUint16:
.L_FB41:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movw	%ax, -12(%rbp)
	movzwl	-12(%rbp), %esi
	movq	-8(%rbp), %rdx
	movzwl	(%rdx), %eax
.L_64:
	movl	%eax, %edi
	movl	%eax, %ecx
	orl	%esi, %ecx
	lock cmpxchgw	%cx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_64
	movl	%edi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE41:
	.size	__atomic_fetch_orUint16, .-__atomic_fetch_orUint16
	.type	__atomic_fetch_orUint32, @function
__atomic_fetch_orUint32:
.L_FB42:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movl	%edx, -16(%rbp)
	movq	-8(%rbp), %rdx
	movl	(%rdx), %eax
.L_67:
	movl	%eax, %esi
	movl	%eax, %ecx
	orl	-12(%rbp), %ecx
	lock cmpxchgl	%ecx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_67
	movl	%esi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE42:
	.size	__atomic_fetch_orUint32, .-__atomic_fetch_orUint32
	.type	__atomic_fetch_orUint64, @function
__atomic_fetch_orUint64:
.L_FB43:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rdx
	movq	(%rdx), %rax
.L_70:
	movq	%rax, %rsi
	movq	%rax, %rcx
	orq	-16(%rbp), %rcx
	lock cmpxchgq	%rcx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_70
	movq	%rsi, %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE43:
	.size	__atomic_fetch_orUint64, .-__atomic_fetch_orUint64
	.type	__atomic_fetch_orUint8, @function
__atomic_fetch_orUint8:
.L_FB44:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movb	%al, -12(%rbp)
	movzbl	-12(%rbp), %esi
	movq	-8(%rbp), %rdx
	movzbl	(%rdx), %eax
.L_73:
	movl	%eax, %edi
	movl	%eax, %ecx
	orl	%esi, %ecx
	lock cmpxchgb	%cl, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_73
	movl	%edi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE44:
	.size	__atomic_fetch_orUint8, .-__atomic_fetch_orUint8
	.type	__atomic_fetch_subUint16, @function
__atomic_fetch_subUint16:
.L_FB45:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movw	%ax, -12(%rbp)
	movzwl	-12(%rbp), %edx
	movq	-8(%rbp), %rax
	negl	%edx
	lock xaddw	%dx, (%rax)
	movl	%edx, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE45:
	.size	__atomic_fetch_subUint16, .-__atomic_fetch_subUint16
	.type	__atomic_fetch_subUint32, @function
__atomic_fetch_subUint32:
.L_FB46:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movl	%edx, -16(%rbp)
	movq	-8(%rbp), %rax
	movl	-12(%rbp), %edx
	negl	%edx
	lock xaddl	%edx, (%rax)
	movl	%edx, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE46:
	.size	__atomic_fetch_subUint32, .-__atomic_fetch_subUint32
	.type	__atomic_fetch_subUint64, @function
__atomic_fetch_subUint64:
.L_FB47:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rax
	movq	-16(%rbp), %rdx
	negq	%rdx
	lock xaddq	%rdx, (%rax)
	movq	%rdx, %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE47:
	.size	__atomic_fetch_subUint64, .-__atomic_fetch_subUint64
	.type	__atomic_fetch_subUint8, @function
__atomic_fetch_subUint8:
.L_FB48:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movb	%al, -12(%rbp)
	movzbl	-12(%rbp), %edx
	movq	-8(%rbp), %rax
	negl	%edx
	lock xaddb	%dl, (%rax)
	movl	%edx, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE48:
	.size	__atomic_fetch_subUint8, .-__atomic_fetch_subUint8
	.type	__atomic_fetch_xorUint16, @function
__atomic_fetch_xorUint16:
.L_FB49:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movw	%ax, -12(%rbp)
	movzwl	-12(%rbp), %esi
	movq	-8(%rbp), %rdx
	movzwl	(%rdx), %eax
.L_84:
	movl	%eax, %edi
	movl	%eax, %ecx
	xorl	%esi, %ecx
	lock cmpxchgw	%cx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_84
	movl	%edi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE49:
	.size	__atomic_fetch_xorUint16, .-__atomic_fetch_xorUint16
	.type	__atomic_fetch_xorUint32, @function
__atomic_fetch_xorUint32:
.L_FB50:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, -12(%rbp)
	movl	%edx, -16(%rbp)
	movq	-8(%rbp), %rdx
	movl	(%rdx), %eax
.L_87:
	movl	%eax, %esi
	movl	%eax, %ecx
	xorl	-12(%rbp), %ecx
	lock cmpxchgl	%ecx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_87
	movl	%esi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE50:
	.size	__atomic_fetch_xorUint32, .-__atomic_fetch_xorUint32
	.type	__atomic_fetch_xorUint64, @function
__atomic_fetch_xorUint64:
.L_FB51:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movl	%edx, -20(%rbp)
	movq	-8(%rbp), %rdx
	movq	(%rdx), %rax
.L_90:
	movq	%rax, %rsi
	movq	%rax, %rcx
	xorq	-16(%rbp), %rcx
	lock cmpxchgq	%rcx, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_90
	movq	%rsi, %rax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE51:
	.size	__atomic_fetch_xorUint64, .-__atomic_fetch_xorUint64
	.type	__atomic_fetch_xorUint8, @function
__atomic_fetch_xorUint8:
.L_FB52:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movl	%esi, %eax
	movl	%edx, -16(%rbp)
	movb	%al, -12(%rbp)
	movzbl	-12(%rbp), %esi
	movq	-8(%rbp), %rdx
	movzbl	(%rdx), %eax
.L_93:
	movl	%eax, %edi
	movl	%eax, %ecx
	xorl	%esi, %ecx
	lock cmpxchgb	%cl, (%rdx)
	sete	%cl
	testb	%cl, %cl
	je	.L_93
	movl	%edi, %eax
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE52:
	.size	__atomic_fetch_xorUint8, .-__atomic_fetch_xorUint8
	.type	__atomic_exchangeUint16, @function
__atomic_exchangeUint16:
.L_FB53:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, -28(%rbp)
	movq	-16(%rbp), %rax
	movzwl	(%rax), %eax
	movzwl	%ax, %edx
	movq	-8(%rbp), %rax
	xchgw	(%rax), %dx
	movq	-24(%rbp), %rax
	movw	%dx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE53:
	.size	__atomic_exchangeUint16, .-__atomic_exchangeUint16
	.type	__atomic_exchangeUint32, @function
__atomic_exchangeUint32:
.L_FB54:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, -28(%rbp)
	movq	-16(%rbp), %rax
	movl	(%rax), %edx
	movq	-8(%rbp), %rax
	xchgl	(%rax), %edx
	movq	-24(%rbp), %rax
	movl	%edx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE54:
	.size	__atomic_exchangeUint32, .-__atomic_exchangeUint32
	.type	__atomic_exchangeUint64, @function
__atomic_exchangeUint64:
.L_FB55:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, -28(%rbp)
	movq	-16(%rbp), %rax
	movq	(%rax), %rdx
	movq	-8(%rbp), %rax
	xchgq	(%rax), %rdx
	movq	-24(%rbp), %rax
	movq	%rdx, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE55:
	.size	__atomic_exchangeUint64, .-__atomic_exchangeUint64
	.type	__atomic_exchangeUint8, @function
__atomic_exchangeUint8:
.L_FB56:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, -28(%rbp)
	movq	-16(%rbp), %rax
	movzbl	(%rax), %eax
	movzbl	%al, %edx
	movq	-8(%rbp), %rax
	xchgb	(%rax), %dl
	movq	-24(%rbp), %rax
	movb	%dl, (%rax)
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE56:
	.size	__atomic_exchangeUint8, .-__atomic_exchangeUint8
	.type	__atomic_compare_exchangeUint16, @function
__atomic_compare_exchangeUint16:
.L_FB57:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, %eax
	movl	%r8d, -32(%rbp)
	movl	%r9d, -36(%rbp)
	movb	%al, -28(%rbp)
	movq	-24(%rbp), %rax
	movzwl	(%rax), %eax
	movzwl	%ax, %ecx
	movq	-8(%rbp), %rdx
	movq	-16(%rbp), %rax
	movzwl	(%rax), %eax
	lock cmpxchgw	%cx, (%rdx)
	movl	%eax, %ecx
	sete	%al
	testb	%al, %al
	jne	.L_101
	movq	-16(%rbp), %rdx
	movw	%cx, (%rdx)
.L_101:
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE57:
	.size	__atomic_compare_exchangeUint16, .-__atomic_compare_exchangeUint16
	.type	__atomic_compare_exchangeUint32, @function
__atomic_compare_exchangeUint32:
.L_FB58:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, %eax
	movl	%r8d, -32(%rbp)
	movl	%r9d, -36(%rbp)
	movb	%al, -28(%rbp)
	movq	-24(%rbp), %rax
	movl	(%rax), %ecx
	movq	-8(%rbp), %rdx
	movq	-16(%rbp), %rax
	movl	(%rax), %eax
	lock cmpxchgl	%ecx, (%rdx)
	movl	%eax, %ecx
	sete	%al
	testb	%al, %al
	jne	.L_104
	movq	-16(%rbp), %rdx
	movl	%ecx, (%rdx)
.L_104:
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE58:
	.size	__atomic_compare_exchangeUint32, .-__atomic_compare_exchangeUint32
	.type	__atomic_compare_exchangeUint64, @function
__atomic_compare_exchangeUint64:
.L_FB59:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, %eax
	movl	%r8d, -32(%rbp)
	movl	%r9d, -36(%rbp)
	movb	%al, -28(%rbp)
	movq	-24(%rbp), %rax
	movq	(%rax), %rcx
	movq	-8(%rbp), %rdx
	movq	-16(%rbp), %rax
	movq	(%rax), %rax
	lock cmpxchgq	%rcx, (%rdx)
	movq	%rax, %rcx
	sete	%al
	testb	%al, %al
	jne	.L_107
	movq	-16(%rbp), %rdx
	movq	%rcx, (%rdx)
.L_107:
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE59:
	.size	__atomic_compare_exchangeUint64, .-__atomic_compare_exchangeUint64
	.type	__atomic_compare_exchangeUint8, @function
__atomic_compare_exchangeUint8:
.L_FB60:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	movq	%rdi, -8(%rbp)
	movq	%rsi, -16(%rbp)
	movq	%rdx, -24(%rbp)
	movl	%ecx, %eax
	movl	%r8d, -32(%rbp)
	movl	%r9d, -36(%rbp)
	movb	%al, -28(%rbp)
	movq	-24(%rbp), %rax
	movzbl	(%rax), %eax
	movzbl	%al, %ecx
	movq	-8(%rbp), %rdx
	movq	-16(%rbp), %rax
	movzbl	(%rax), %eax
	lock cmpxchgb	%cl, (%rdx)
	movl	%eax, %ecx
	sete	%al
	testb	%al, %al
	jne	.L_110
	movq	-16(%rbp), %rdx
	movb	%cl, (%rdx)
.L_110:
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE60:
	.size	__atomic_compare_exchangeUint8, .-__atomic_compare_exchangeUint8
	.type	__qbe_sync_synchronize, @function
__qbe_sync_synchronize:
.L_FB61:
	.cfi_startproc
	pushq	%rbp
	.cfi_def_cfa_offset 16
	.cfi_offset 6, -16
	movq	%rsp, %rbp
	.cfi_def_cfa_register 6
	lock orq	$0, (%rsp)
	nop
	popq	%rbp
	.cfi_def_cfa 7, 8
	ret
	.cfi_endproc
.L_FE61:
	.size	__qbe_sync_synchronize, .-__qbe_sync_synchronize
	.ident	"GCC: (FreeBSD Ports Collection) 13.3.0"
	.section	.note.GNU-stack,"",@progbits
