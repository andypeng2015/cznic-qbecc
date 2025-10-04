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
//	                      cert:aes.c-24       1.000       0.886       2.000       1.209       2.060       2.311
//	                cert:almabench.c-24       1.000       1.026       1.140       2.531       3.256       1.275
//	              cert:binarytrees.c-24       1.000       1.057       1.195       2.413       2.841       1.262
//	                   cert:bisect.c-24       1.000       1.033       1.183       1.327       1.345       1.653
//	                    cert:chomp.c-24       1.000       1.021       1.068       1.076       1.394       1.424
//	                 cert:fannkuch.c-24       1.000       1.016       1.067       1.306       1.073       2.491
//	                      cert:fft.c-24       1.000       0.859       1.243       1.267       1.665       0.506
//	                    cert:fftsp.c-24       1.000       0.933       1.058       1.157       1.639       1.031
//	                     cert:fftw.c-24       1.000       0.938       1.083       1.242       1.207       3.112
//	                      cert:fib.c-24       1.000       2.430       3.470       3.343       4.217       4.234
//	                   cert:integr.c-24       1.000       3.572       3.572       4.235       3.921       3.993
//	              cert:knucleotide.c-24       1.000       1.078       1.073       1.113       1.563       1.386
//	                    cert:lists.c-24       1.000       0.978       0.969       0.940       0.947       2.072
//	               cert:mandelbrot.c-24       1.000       1.030       1.053       1.237       1.080       2.052
//	                    cert:nbody.c-24       1.000       0.856       0.862       1.991       2.375       1.812
//	                   cert:nsieve.c-24       1.000       0.813       1.038       0.803       1.099       1.963
//	               cert:nsievebits.c-24       1.000       1.059       1.336       1.218       1.377       3.134
//	                   cert:perlin.c-24       1.000       1.204       1.887       3.743       6.284       2.922
//	                    cert:qsort.c-24       1.000       1.010       1.297       1.392       1.897       1.650
//	                     cert:sha1.c-24       1.000       0.691       0.861       1.029       1.178       1.692
//	                     cert:sha3.c-24       1.000       1.125      11.697       2.466      12.256       5.815
//	                cert:siphash24.c-24       1.000       1.401       2.412       1.685       2.615       4.028
//	                 cert:spectral.c-24       1.000       2.088       4.434       2.156       4.580       3.033
//	                    cert:vmach.c-24       1.000       1.079       1.375       1.206       1.541       1.507
//	                qjs:array_for.js-24       1.000       1.651       7.546       5.051      10.051       3.410
//	             qjs:array_for_in.js-24       1.000       1.434       3.470       4.479       7.560       2.782
//	             qjs:array_for_of.js-24       1.000       1.099       4.291       5.642       9.283       2.520
//	   qjs:array_hole_length_decr.js-24       1.000       1.213       3.830       4.939       8.128       2.787
//	        qjs:array_length_decr.js-24       1.000       1.299       4.622       6.284       9.619       3.009
//	                qjs:array_pop.js-24       1.000       1.074       5.473       6.406       9.230       2.823
//	        qjs:array_prop_create.js-24       1.000       1.374       5.476       5.982       8.938       3.009
//	               qjs:array_push.js-24       1.000       0.943       4.746       4.930       7.339       2.268
//	               qjs:array_read.js-24       1.000       1.105       5.661       4.527       8.248       3.119
//	              qjs:array_slice.js-24       1.000       1.084       3.620       6.581       9.599       3.128
//	              qjs:array_write.js-24       1.000       1.373       5.653       6.084       9.398       4.293
//	                 qjs:date_now.js-24       1.000       1.032       5.857      12.106      15.005       2.220
//	               qjs:date_parse.js-24       1.000       1.153       2.397       3.416       4.510       1.928
//	            qjs:empty_do_loop.js-24       1.000       1.742      10.896       7.755      12.455       4.112
//	          qjs:empty_down_loop.js-24       1.000       1.349       7.883       4.671       8.519       2.606
//	         qjs:empty_down_loop2.js-24       1.000       1.335       5.315       5.486      10.837       2.880
//	               qjs:empty_loop.js-24       1.000       1.314       7.221       3.844       7.671       2.710
//	              qjs:float_arith.js-24       1.000       1.674       6.486       4.574       8.523       2.838
//	      qjs:float_toExponential.js-24       1.000       1.231       3.336       3.337       5.939       2.508
//	            qjs:float_toFixed.js-24       1.000       1.213       3.768       3.434       6.420       2.662
//	        qjs:float_toPrecision.js-24       1.000       1.218       3.451       3.375       6.070       2.565
//	           qjs:float_toString.js-24       1.000       1.137       2.459       2.256       4.092       2.266
//	          qjs:float_to_string.js-24       1.000       1.130       2.115       2.037       3.612       2.165
//	                qjs:func_call.js-24       1.000       1.261       9.958       7.077      11.585       2.870
//	        qjs:func_closure_call.js-24       1.000       1.233       9.311       6.790      11.212       2.784
//	          qjs:global_destruct.js-24       1.000       1.329       3.873       5.730       8.691       3.420
//	   qjs:global_destruct_strict.js-24       1.000       1.306       3.810       5.492       8.653       3.362
//	         qjs:global_func_call.js-24       1.000       1.356       8.878       7.781      11.064       3.159
//	              qjs:global_read.js-24       1.000       1.737       7.063       8.349      12.546       5.062
//	             qjs:global_write.js-24       1.000       1.211       3.973       5.423       7.149       3.009
//	      qjs:global_write_strict.js-24       1.000       1.212       4.073       5.534       7.236       3.004
//	                qjs:int_arith.js-24       1.000       1.708       9.399       5.589      10.559       3.522
//	             qjs:int_toString.js-24       1.000       1.342       4.283       4.801       8.071       2.356
//	            qjs:int_to_string.js-24       1.000       1.361       4.618       4.693       8.176       2.457
//	           qjs:int_to_string2.js-24       1.000       1.242       2.551       3.414       5.876       1.991
//	           qjs:local_destruct.js-24       1.000       1.173       2.432       3.330       5.561       2.586
//	               qjs:map_delete.js-24       1.000       1.142       4.168       4.828       7.517       2.485
//	           qjs:map_set_bigint.js-24       1.000       1.118       5.867       6.169       9.881       3.050
//	              qjs:map_set_int.js-24       1.000       1.193       5.649       5.424       9.022       2.866
//	           qjs:map_set_string.js-24       1.000       1.211       4.385       4.788       7.701       2.566
//	                 qjs:math_min.js-24       1.000       1.135       8.205       7.574      11.090       3.530
//	               qjs:prop_clone.js-24       1.000       1.254       2.589       3.514       5.632       2.772
//	              qjs:prop_create.js-24       1.000       1.319       3.332       3.286       5.676       2.965
//	              qjs:prop_delete.js-24       1.000       1.218       2.854       3.568       6.139       2.714
//	                qjs:prop_read.js-24       1.000       1.741       7.581       7.095      10.856       4.617
//	              qjs:prop_update.js-24       1.000       1.310       5.178       6.942      10.627       3.529
//	               qjs:prop_write.js-24       1.000       0.865       5.442       5.789       7.439       3.494
//	             qjs:regexp_ascii.js-24       1.000       1.193       2.424       2.851       4.634       2.351
//	             qjs:regexp_utf16.js-24       1.000       1.154       2.468       2.951       4.732       2.382
//	            qjs:string_build1.js-24       1.000       1.429       3.716       3.778       6.044       2.264
//	           qjs:string_build1x.js-24       1.000       1.410       3.691       3.673       6.171       2.192
//	            qjs:string_build2.js-24       1.000       1.380       3.345       4.500       7.741       2.355
//	           qjs:string_build2c.js-24       1.000       1.408       3.483       3.228       5.370       2.152
//	            qjs:string_build3.js-24       1.000       1.254       2.994       4.196       6.963       2.201
//	            qjs:string_build4.js-24       1.000       1.326       3.366       4.675       7.814       2.223
//	      qjs:string_build_large1.js-24       1.000       1.201       2.636       3.390       5.627       2.032
//	      qjs:string_build_large2.js-24       1.000       1.255       2.838       3.876       6.319       2.143
//	          qjs:string_to_float.js-24       1.000       1.080       2.828       2.767       4.633       2.469
//	            qjs:string_to_int.js-24       1.000       1.159       3.001       3.080       5.651       2.134
//	         qjs:typed_array_read.js-24       1.000       1.076       5.590       4.853       7.662       2.970
//	        qjs:typed_array_write.js-24       1.000       1.340       4.885       4.854       7.907       3.085
//	          qjs:weak_map_delete.js-24       1.000       1.180       3.363       3.933       6.147       2.474
//	             qjs:weak_map_set.js-24       1.000       1.179       4.718       5.469       8.758       2.810
//	-----------------------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.221       3.280       3.469       5.320       2.540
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
