// Copyright 2023 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command qbecc is a C compiler based on [QBE].
//
// Note: qbecc uses the host C compiler to find system include files and for
// linking executables.
//
// # Performance
//
//	goos: linux
//	goarch: amd64
//	pkg: modernc.org/qbecc/lib
//	cpu: AMD Ryzen 9 3900X 12-Core Processor
//	HostCC: gcc (Debian 12.2.0-14+deb12u1) 12.2.0
//	ccgo: v4.28.1
//	                                arg   HostCC_O2   HostCC_O1       QBECC        CCGO      GOABI0   HostCC_O0
//	-----------------------------------------------------------------------------------------------------------
//	                      cert:aes.c-24       1.000       0.826       1.925       1.155       2.052       2.151
//	                cert:almabench.c-24       1.000       1.011       1.157       2.515       3.322       1.284
//	              cert:binarytrees.c-24       1.000       1.065       1.186       2.374       2.866       1.312
//	                   cert:bisect.c-24       1.000       0.973       1.145       1.323       1.266       1.646
//	                    cert:chomp.c-24       1.000       1.108       1.126       1.074       1.422       1.446
//	                 cert:fannkuch.c-24       1.000       1.024       1.103       1.258       1.120       2.511
//	                      cert:fft.c-24       1.000       0.872       1.243       1.221       1.731       0.505
//	                    cert:fftsp.c-24       1.000       0.960       1.072       1.112       1.666       1.053
//	                     cert:fftw.c-24       1.000       0.986       1.122       1.340       1.264       3.161
//	                      cert:fib.c-24       1.000       2.461       3.429       3.295       4.207       4.198
//	                   cert:integr.c-24       1.000       3.592       3.575       4.252       3.942       4.092
//	              cert:knucleotide.c-24       1.000       1.092       1.158       1.107       1.574       1.436
//	                    cert:lists.c-24       1.000       1.023       0.986       0.949       0.953       2.254
//	               cert:mandelbrot.c-24       1.000       1.041       1.064       1.226       1.072       2.083
//	                    cert:nbody.c-24       1.000       0.893       0.888       1.947       2.397       1.861
//	                   cert:nsieve.c-24       1.000       0.806       1.039       0.788       1.150       1.974
//	               cert:nsievebits.c-24       1.000       1.048       1.381       1.230       1.373       3.217
//	                   cert:perlin.c-24       1.000       1.146       1.766       3.514       5.690       2.863
//	                    cert:qsort.c-24       1.000       1.034       1.319       1.419       1.911       1.704
//	                     cert:sha1.c-24       1.000       0.680       0.887       1.028       1.194       1.714
//	                     cert:sha3.c-24       1.000       1.056      11.457       2.673      11.512       5.774
//	                cert:siphash24.c-24       1.000       1.391       2.411       1.697       2.589       4.060
//	                 cert:spectral.c-24       1.000       2.148       4.559       2.136       4.576       3.135
//	                    cert:vmach.c-24       1.000       1.097       1.347       1.274       1.574       1.642
//	                qjs:array_for.js-24       1.000       1.665       7.532       5.007       9.670       3.391
//	             qjs:array_for_in.js-24       1.000       1.474       3.430       4.338       7.520       2.711
//	             qjs:array_for_of.js-24       1.000       1.098       4.260       5.453       8.974       2.561
//	   qjs:array_hole_length_decr.js-24       1.000       1.221       3.594       5.126       8.021       2.828
//	        qjs:array_length_decr.js-24       1.000       1.307       4.560       6.292       9.620       3.123
//	                qjs:array_pop.js-24       1.000       1.106       5.447       6.455       9.147       2.882
//	        qjs:array_prop_create.js-24       1.000       1.363       6.368       5.894       8.619       3.018
//	               qjs:array_push.js-24       1.000       1.024       5.160       5.418       7.937       2.467
//	               qjs:array_read.js-24       1.000       1.082       5.559       4.625       7.798       3.128
//	              qjs:array_slice.js-24       1.000       1.099       3.702       6.502       9.919       3.228
//	              qjs:array_write.js-24       1.000       1.501       5.663       6.121       9.587       4.462
//	                 qjs:date_now.js-24       1.000       1.063       5.905      12.735      14.648       2.388
//	               qjs:date_parse.js-24       1.000       1.133       2.361       3.384       4.557       1.968
//	            qjs:empty_do_loop.js-24       1.000       1.786      11.232       7.914      12.541       4.205
//	          qjs:empty_down_loop.js-24       1.000       1.395       8.119       4.727       8.564       2.784
//	         qjs:empty_down_loop2.js-24       1.000       1.504       5.826       6.074      11.737       3.258
//	               qjs:empty_loop.js-24       1.000       1.363       7.541       3.970       8.143       2.783
//	              qjs:float_arith.js-24       1.000       1.803       6.759       4.838       8.645       2.958
//	      qjs:float_toExponential.js-24       1.000       1.259       3.459       3.392       5.988       2.554
//	            qjs:float_toFixed.js-24       1.000       1.223       3.859       3.526       6.505       2.638
//	        qjs:float_toPrecision.js-24       1.000       1.194       3.376       3.379       5.947       2.504
//	           qjs:float_toString.js-24       1.000       1.158       2.508       2.297       4.105       2.267
//	          qjs:float_to_string.js-24       1.000       1.114       2.162       2.071       3.604       2.155
//	                qjs:func_call.js-24       1.000       1.244       9.793       7.134      11.078       2.792
//	        qjs:func_closure_call.js-24       1.000       1.226       9.216       6.705      10.988       2.726
//	          qjs:global_destruct.js-24       1.000       1.375       3.945       5.652       8.677       3.352
//	   qjs:global_destruct_strict.js-24       1.000       1.357       3.930       5.714       8.728       3.373
//	         qjs:global_func_call.js-24       1.000       1.393       9.179       7.980      11.194       3.151
//	              qjs:global_read.js-24       1.000       1.769       7.228       9.103      12.365       5.895
//	             qjs:global_write.js-24       1.000       1.221       4.137       5.296       7.281       3.071
//	      qjs:global_write_strict.js-24       1.000       1.217       4.109       5.162       7.128       3.023
//	                qjs:int_arith.js-24       1.000       1.711       9.243       5.744      10.159       3.517
//	             qjs:int_toString.js-24       1.000       1.353       4.334       4.893       8.047       2.395
//	            qjs:int_to_string.js-24       1.000       1.348       4.745       4.923       8.373       2.499
//	           qjs:int_to_string2.js-24       1.000       1.201       2.560       3.298       5.976       1.971
//	           qjs:local_destruct.js-24       1.000       1.253       2.653       3.502       5.879       2.712
//	               qjs:map_delete.js-24       1.000       1.155       4.122       4.853       7.296       2.501
//	           qjs:map_set_bigint.js-24       1.000       1.131       5.920       6.691       9.921       3.079
//	              qjs:map_set_int.js-24       1.000       1.192       5.473       5.414       9.108       2.877
//	           qjs:map_set_string.js-24       1.000       1.197       4.266       4.847       7.405       2.476
//	                 qjs:math_min.js-24       1.000       1.152       8.185       7.631      10.765       3.501
//	               qjs:prop_clone.js-24       1.000       1.248       2.666       3.382       5.817       2.765
//	              qjs:prop_create.js-24       1.000       1.320       3.464       3.527       5.663       2.931
//	              qjs:prop_delete.js-24       1.000       1.289       2.917       3.543       6.252       2.784
//	                qjs:prop_read.js-24       1.000       1.724       7.424       7.101      10.716       4.545
//	              qjs:prop_update.js-24       1.000       1.292       5.295       6.613       9.829       3.539
//	               qjs:prop_write.js-24       1.000       0.853       5.402       6.184       7.223       3.508
//	             qjs:regexp_ascii.js-24       1.000       1.258       2.508       2.875       4.745       2.367
//	             qjs:regexp_utf16.js-24       1.000       1.257       2.622       3.105       4.929       2.500
//	            qjs:string_build1.js-24       1.000       1.424       3.824       3.876       6.040       2.256
//	           qjs:string_build1x.js-24       1.000       1.481       3.880       3.919       6.120       2.293
//	            qjs:string_build2.js-24       1.000       1.431       3.424       4.547       7.808       2.355
//	           qjs:string_build2c.js-24       1.000       1.497       3.603       3.282       5.354       2.224
//	            qjs:string_build3.js-24       1.000       1.255       3.108       4.256       7.310       2.217
//	            qjs:string_build4.js-24       1.000       1.348       3.430       4.810       7.927       2.255
//	      qjs:string_build_large1.js-24       1.000       1.245       2.780       3.541       5.910       2.227
//	      qjs:string_build_large2.js-24       1.000       1.252       2.976       3.851       6.415       2.225
//	          qjs:string_to_float.js-24       1.000       1.103       3.156       2.863       4.621       2.527
//	            qjs:string_to_int.js-24       1.000       1.178       3.292       3.221       5.400       2.173
//	         qjs:typed_array_read.js-24       1.000       1.209       6.245       5.616       8.306       3.259
//	        qjs:typed_array_write.js-24       1.000       1.372       5.182       4.953       8.115       3.157
//	          qjs:weak_map_delete.js-24       1.000       1.220       3.563       4.254       6.286       2.518
//	             qjs:weak_map_set.js-24       1.000       1.193       4.780       5.949       8.676       2.875
//	-----------------------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.240       3.346       3.521       5.335       2.587
//	                                      HostCC_O2   HostCC_O1       QBECC        CCGO      GOABI0   HostCC_O0
//
// # Hardening
//
//  * There are 1000+ individual C test cases in use.
//  * Each commit is fuzzed using [CSmith] for 4 hours or 4000 tests, whichever comes first.
//  * On targets supporting [Valgrind], C binaries are tested via `valgrind --tool=memcheck`.
//
// # C Standards Support
//
// Supports most features of C99 and some from later standards.
//
// # Mainstream C Compiler Compatibility
//
//  * C object files follow the standard target ABI and should link with object files produced by other compilers.
//  * Intrinsics are not supported and are not planned.
//  * Only some C language extensions are supported, but this can be extended in some cases.
//  * Only some built-ins are supported, but this can be extended easily in most cases.
//  * Producing position-independent code/shared libraries is not supported, but it is planned, if feasible.
//  * Supporting inline assembler in C files is not planned. However, object files produced by qbecc can be linked with separately assembled `.s` files.
//
// # Supported C Targets
//
//	linux/amd64      Passes all tests
//
// # Supported Go ABI0 Targets
//
//	linux/amd64      Passes all tests
//
// Go ABI0 targets can currently link only to libc, which is provided by
// [modernc.org/libc]. The generated assembler code is CGo-free and correctly
// handles Go's movable stacks. Support for linking to other Go packages produced
// by qbecc is planned, but work on this linker feature has not yet started.
//
// # Change Log
//
// 2025-10-03: Dropped linux/arm64 support, see [issue #5].
//
// # CC Compatible Flags
//
// These flags are recognized. Some are passed to the host C compiler for
// configuration, some are used by qbecc, and many others are ignored. Passing
// a flag not listed in this documentation results in an error.
//
// # -D name[=value]: Define macro
//
// Defines `name` as a macro. `-D name` is equivalent to `#define name 1`,
// and `-D name=value` is equivalent to `#define name value`.
//
// # -E: Preprocess only
//
// Stop after the preprocessing stage; do not run the main compilation stage.
//
// # -I <dir>: Include directory
//
// Add `dir` to the list of directories to be searched for header files.
//
// # -L <dir>: Library directory
//
// Add `dir` to the list of directories to be searched for libraries with `-l`.
//
// # -MF <file>: Preprocessor directive
//
// Writes dependency rules to a file, but excludes system headers. Ignored.
//
// # -MMD: Preprocessor directive
//
// Generates dependency rules but excludes system headers. Ignored.
//
// # -O<level>: Optimization
//
// Selects the optimization level.
//
// # -S: Keep assembler code
//
// Stop after compilation; do not assemble.
//
// # -U name: Undefine macro
//
// Cancels any previous definition of `name`.
//
// # -W*: Configure warnings
//
// Flags starting with `-W`, used to configure warnings, are recognized but ignored.
//
// # -ansi: Use ANSI C
//
// Select the ANSI C language standard.
//
// # -c: Do not link
//
// Compile or assemble the source files but do not link. Ignored with `--goabi0`.
//
// # -fno-asm: Disable asm keyword
//
// Do not recognize `asm`, `inline`, or `typeof` as keywords.
//
// # -f*: Other compiler flags
//
// All other flags starting with `-f` are ignored.
//
// # -g: Debugging info
//
// Produce debugging information.
//
// # -idirafter <dir>: Include directory
//
// Add `dir` to the end of the system header search path.
//
// # -iquote <dir>: Quote include directory
//
// Add `dir` to the search path for `#include "file.h"`.
//
// # -isystem <dir>: System include directory
//
// Add `dir` to the start of the system header search path.
//
// # -l<foo>: Link with libfoo
//
// Link with the specified library.
//
// # -o <file>: Output file name
//
// Place the primary output in `<file>`.
// If `<file>` has a `.s` or `.go` extension, `--goabi0` is implied.
//
// # -pedantic: ISO C warnings
//
// Issue all warnings demanded by strict ISO C. Ignored.
//
// # -rdynamic: Linker flag
//
// Pass the `-export-dynamic` flag to the ELF linker. Ignored.
//
// # -shared: Produce a shared object
//
// Note: Shared objects created by qbecc are not standard shared libraries.
// They are used as an intermediate step for producing Go ABI0 assembler and require
// that all inputs were compiled with `--keep-ssa`.
//
// # -std=<value>: Select C standard
//
// Select the C standard to use (e.g., `-std=c99`).
//
// # -w: Disable warnings
//
// Inhibit all warning messages.
//
// # Qbecc Specific Flags
//
// These flags are used only by qbecc.
//
// # --abi0wrap <importPath>: Generate ABI0 wrappers
//
// This flag invokes a helper tool for interoperability with [ccgo/v4]
// generated code. When this flag is present, all other flags and arguments
// are ignored. The tool generates `abi0_goos_goarch.go` and `.s` files
// in the current directory. The assembler wrappers are created for functions in
// the Go package `<importPath>` that have the ccgo/v4 signature:
//
//	func X.*(tls *libc.TLS, ...).
//
// This tool currently supports wrapping the ccgo-produced modernc.org/libc.
//
// # --cc=<string>: Select host C compiler
//
// Specify the C compiler to use for system header discovery and linking.
//
// # --dump-ssa: Output SSA
//
// Output SSA to stderr.
//
// # --extended-errors: Turn on multi-line errors
//
// Without this flag, only the first line of an error is reported.
//
// # --goabi0: Target Go assembler
//
// Produce Go [ABI0] assembler code (`.s` file) and the corresponding Go
// declarations (`.go` file). Passing `-o foo.s` or `-o foo.go` will produce
// both `foo.s` and `foo.go`.
//
// Note: When using `--goabi0`, the input files must be ELF object files
// previously created by qbecc with the `--keep-ssa` flag, not C source files.
//
// # --goarch <string>: Target GOARCH
//
// Select the Go target architecture for cross-compiling. Planned.
//
// # --goos <string>: Target GOOS
//
// Select the Go target OS for cross-compiling. Planned.
//
// # --keep-ssa: Store the IR in output files
//
// Preserve the intermediate representation (IR) in object/executable files
// so they can be later used with `--goabi0`.
//
// # --package-name <string>: Set Go package name
//
// Set the Go package name when linking with `--goabi0`. Defaults to "main".
//
// # --ssa-header <string>: Set SSA header
//
// The string is injected into the SSA verbatim.
//
// # --target <string>: QBE target
//
// The argument must be a valid QBE target for cross-compiling (e.g., `amd64_sysv`). Planned.
// Defaults to the appropriate target for the current OS/architecture.
//
// # --unsigned-enums: GCC compatible enum signedness
//
// The signedness of enum types is implementation-defined. This flag helps
// compile non-portable C code that depends on GCC-specific enum rules.
//
// # QBECCFLAGS
//
// This environment variable passes a comma-separated list of options. For example:
//
//	QBECCFLAGS=--keep-ssa qbecc main.c
//
// is equivalent to:
//
//	qbecc main.c --keep-ssa
//
// # Example: Single C File Command
//
//	$ pwd
//	/home/jnml/src/modernc.org/qbecc
//	$ go install
//	$ cd _examples/mandelbrot/
//	/home/jnml/src/modernc.org/qbecc/_examples/mandelbrot
//	$ ls
//	main.c
//	$ gcc main.c && ./a.out
//	--- ASCII Mandelbrot Set ---
//	<...output...>
//	$ rm a.out ; qbecc --keep-ssa main.c && ./a.out
//	<...same output...>
//	$ qbecc -o main.go a.out && go run .
//	<...same output...>
//
// # Example: Multi-File C Command
//
//	$ pwd
//	/home/jnml/src/modernc.org/qbecc
//	$ go install
//	$ cd _examples/mandelbrot2/
//	/home/jnml/src/modernc.org/qbecc/_examples/mandelbrot2
//	$ ls
//	main.c mandelbrot.c
//	$ gcc -c *.c && gcc *.o && ./a.out
//	--- ASCII Mandelbrot Set ---
//	<...output...>
//	$ rm *.o && qbecc --keep-ssa -c *.c && qbecc -o main.go *.o && go run .
//	<...same output...>
//
// # Example: Consuming a C Library
//
//	$ pwd
//	/home/jnml/src/modernc.org/qbecc
//	$ go install
//	$ cd _examples/mandelbrot3/
//	$ ls
//	main.go mandelbrot.c
//	$ cat main.go
//	package main
//
//	import "modernc.org/libc"
//
//	func main() {
//		tls := libc.NewTLS()
//		Ymandelbrot(tls)
//	}
//	$ qbecc --keep-ssa -c mandelbrot.c && qbecc -o mandelbrot.go mandelbrot.o && ls
//	main.go  mandelbrot.c  mandelbrot.go  mandelbrot.o  mandelbrot.s
//	$ go run .
//	--- ASCII Mandelbrot Set ---
//	<...output...>
//
// [ABI0]: https://tip.golang.org/doc/asm
// [CSmith]: https://en.wikipedia.org/wiki/Csmith
// [QBE]: https://c9x.me/compile/
// [Valgrind]: https://en.wikipedia.org/wiki/Valgrind
// [ccgo/v4]: https://pkg.go.dev/modernc.org/ccgo/v4
// [issue #5]: https://gitlab.com/cznic/qbecc/-/issues/5
// [modernc.org/libc]: https://pkg.go.dev/modernc.org/libc
package main // import "modernc.org/qbecc"

import (
	"fmt"
	"os"
	"strings"

	"modernc.org/qbecc/lib"
)

const (
	qbeccEnvVar = "QBECCFLAGS"
)

func main() {
	args := append([]string(nil), os.Args...)
	if s := os.Getenv(qbeccEnvVar); s != "" {
		args = append(args, strings.Split(s, ",")...)
	}
	t, err := qbecc.NewTask(&qbecc.Options{
		Stdout: os.Stdout,
		Stderr: os.Stderr,
	}, args...)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	if err = t.Main(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
