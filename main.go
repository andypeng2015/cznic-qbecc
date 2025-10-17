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
//	ccgo: v4.30.1
//
//	                                 arg   HostCC_O2   HostCC_O1       QBECC        CCGO   HostCC_O0      GOABI0
//	 -----------------------------------------------------------------------------------------------------------
//	                       cert:aes.c-24       1.000       0.899       2.030       1.171       2.141       2.125
//	                 cert:almabench.c-24       1.000       1.016       1.136       2.527       1.280       3.262
//	               cert:binarytrees.c-24       1.000       1.067       1.183       2.384       1.307       2.832
//	                    cert:bisect.c-24       1.000       0.987       1.104       1.275       1.559       1.235
//	                     cert:chomp.c-24       1.000       1.068       1.106       1.054       1.433       1.423
//	                  cert:fannkuch.c-24       1.000       1.063       1.112       1.310       2.542       1.118
//	                       cert:fft.c-24       1.000       0.879       1.251       1.247       0.530       1.680
//	                     cert:fftsp.c-24       1.000       0.956       1.059       1.144       1.053       1.656
//	                      cert:fftw.c-24       1.000       1.003       1.152       1.247       3.002       1.193
//	                       cert:fib.c-24       1.000       2.357       3.419       3.078       4.082       4.111
//	                    cert:integr.c-24       1.000       3.536       3.624       4.301       4.059       3.963
//	               cert:knucleotide.c-24       1.000       1.053       1.104       1.487       1.374       1.553
//	                     cert:lists.c-24       1.000       1.020       1.005       0.963       2.059       0.954
//	                cert:mandelbrot.c-24       1.000       1.042       1.071       1.234       2.059       1.077
//	                     cert:nbody.c-24       1.000       0.871       0.891       1.967       1.846       2.371
//	                    cert:nsieve.c-24       1.000       0.784       1.024       0.799       1.949       1.008
//	                cert:nsievebits.c-24       1.000       1.036       1.331       1.218       3.113       1.346
//	                    cert:perlin.c-24       1.000       1.134       1.713       3.236       2.711       5.476
//	                     cert:qsort.c-24       1.000       1.013       1.314       1.403       1.690       1.892
//	                      cert:sha1.c-24       1.000       0.703       0.889       1.017       1.651       1.109
//	                      cert:sha3.c-24       1.000       0.964      10.194       2.444       5.174      10.455
//	                 cert:siphash24.c-24       1.000       1.344       2.356       1.614       3.777       2.429
//	                  cert:spectral.c-24       1.000       2.127       4.502       2.167       3.095       4.523
//	                     cert:vmach.c-24       1.000       1.105       1.346       1.164       1.499       1.519
//	                 qjs:array_for.js-24       1.000       1.678       7.941       6.124       3.421      10.878
//	              qjs:array_for_in.js-24       1.000       1.376       3.132       4.745       2.576       7.056
//	              qjs:array_for_of.js-24       1.000       1.097       4.519       6.057       2.515       9.069
//	    qjs:array_hole_length_decr.js-24       1.000       1.187       3.793       4.860       2.778       8.152
//	         qjs:array_length_decr.js-24       1.000       1.285       4.311       6.091       3.078       9.385
//	                 qjs:array_pop.js-24       1.000       1.068       5.710       6.800       2.900       9.538
//	         qjs:array_prop_create.js-24       1.000       1.392       5.479       5.022       3.161       9.116
//	                qjs:array_push.js-24       1.000       1.027       5.138       5.672       2.449       8.190
//	                qjs:array_read.js-24       1.000       0.973       4.936       5.535       2.876       6.759
//	               qjs:array_slice.js-24       1.000       1.080       3.577       6.725       3.201       9.670
//	               qjs:array_write.js-24       1.000       1.384       5.662       5.742       4.413      10.125
//	                  qjs:date_now.js-24       1.000       1.056       6.217      12.673       2.334      15.100
//	                qjs:date_parse.js-24       1.000       1.158       2.363       3.485       2.044       4.785
//	             qjs:empty_do_loop.js-24       1.000       1.757      11.064       7.808       4.262      12.944
//	           qjs:empty_down_loop.js-24       1.000       1.303       7.661       4.657       2.640       8.170
//	          qjs:empty_down_loop2.js-24       1.000       1.497       5.720       6.124       3.151      11.910
//	                qjs:empty_loop.js-24       1.000       1.348       7.448       4.063       2.861       7.792
//	               qjs:factorial10.js-24       1.000       1.397       9.512       8.494       3.143      11.541
//	               qjs:float_arith.js-24       1.000       1.712       6.734       4.755       2.902       8.011
//	       qjs:float_toExponential.js-24       1.000       1.199       3.302       3.434       2.444       5.744
//	             qjs:float_toFixed.js-24       1.000       1.279       3.950       3.700       2.759       6.671
//	         qjs:float_toPrecision.js-24       1.000       1.216       3.535       3.562       2.601       5.930
//	            qjs:float_toString.js-24       1.000       1.154       2.537       2.388       2.246       4.029
//	           qjs:float_to_string.js-24       1.000       1.125       2.093       2.026       2.128       3.575
//	                 qjs:func_call.js-24       1.000       1.331      10.223       8.361       2.861      11.716
//	         qjs:func_closure_call.js-24       1.000       1.230       9.695       7.719       2.723      11.219
//	           qjs:global_destruct.js-24       1.000       1.353       4.255       5.922       3.400       8.793
//	    qjs:global_destruct_strict.js-24       1.000       1.386       4.346       5.883       3.402       8.633
//	          qjs:global_func_call.js-24       1.000       1.414       9.608       8.466       3.160      11.445
//	               qjs:global_read.js-24       1.000       1.815       7.238       8.103       4.836      12.617
//	              qjs:global_write.js-24       1.000       1.248       4.089       5.431       3.093       8.177
//	       qjs:global_write_strict.js-24       1.000       1.231       4.028       5.289       3.061       8.297
//	                 qjs:int_arith.js-24       1.000       1.779       9.575       5.953       3.531      10.799
//	              qjs:int_toString.js-24       1.000       1.382       4.582       5.428       2.494       8.689
//	             qjs:int_to_string.js-24       1.000       1.387       4.822       5.250       2.547       8.559
//	            qjs:int_to_string2.js-24       1.000       1.222       2.510       3.427       2.103       5.989
//	            qjs:local_destruct.js-24       1.000       1.205       2.656       3.550       2.788       5.828
//	                qjs:map_delete.js-24       1.000       1.149       4.253       5.079       2.385       7.257
//	            qjs:map_set_bigint.js-24       1.000       1.099       5.990       6.894       2.828       9.955
//	               qjs:map_set_int.js-24       1.000       1.134       5.430       5.628       2.723       8.921
//	            qjs:map_set_string.js-24       1.000       1.184       4.357       5.150       2.430       7.575
//	                  qjs:math_min.js-24       1.000       1.124       8.069       7.773       3.406      10.676
//	                qjs:prop_clone.js-24       1.000       1.184       2.584       3.423       2.668       5.773
//	               qjs:prop_create.js-24       1.000       1.279       3.249       3.226       2.863       5.601
//	               qjs:prop_delete.js-24       1.000       1.252       2.991       3.571       2.731       6.158
//	                 qjs:prop_read.js-24       1.000       1.660       7.171       6.846       4.371      10.540
//	               qjs:prop_update.js-24       1.000       1.320       4.794       6.723       3.525      10.204
//	                qjs:prop_write.js-24       1.000       0.886       4.325       5.868       3.525       8.051
//	              qjs:regexp_ascii.js-24       1.000       1.176       2.437       2.924       2.313       4.591
//	              qjs:regexp_utf16.js-24       1.000       1.187       2.475       3.044       2.329       4.871
//	             qjs:string_build1.js-24       1.000       1.494       3.785       3.315       2.305       6.263
//	            qjs:string_build1x.js-24       1.000       1.402       3.607       3.206       2.162       5.908
//	             qjs:string_build2.js-24       1.000       1.383       3.449       4.504       2.282       7.676
//	            qjs:string_build2c.js-24       1.000       1.441       3.549       2.912       2.164       5.421
//	             qjs:string_build3.js-24       1.000       1.261       2.976       4.174       2.162       7.000
//	             qjs:string_build4.js-24       1.000       1.297       3.341       4.410       2.185       7.436
//	       qjs:string_build_large1.js-24       1.000       1.189       2.660       3.432       2.022       5.746
//	       qjs:string_build_large2.js-24       1.000       1.167       2.703       3.563       2.108       6.167
//	           qjs:string_to_float.js-24       1.000       1.124       2.923       2.861       2.602       4.751
//	             qjs:string_to_int.js-24       1.000       1.170       2.957       3.164       2.137       5.598
//	          qjs:typed_array_read.js-24       1.000       1.027       5.175       5.774       2.875       7.296
//	         qjs:typed_array_write.js-24       1.000       1.317       4.956       4.840       3.014       8.213
//	           qjs:weak_map_delete.js-24       1.000       1.199       3.425       4.195       2.480       6.317
//	              qjs:weak_map_set.js-24       1.000       1.216       4.858       6.039       2.815       9.031
//	 -----------------------------------------------------------------------------------------------------------
//	                             geomean       1.000       1.226       3.333       3.574       2.540       5.367
//	                                       HostCC_O2   HostCC_O1       QBECC        CCGO   HostCC_O0      GOABI0
//
// # Hardening
//
//   - There are 1000+ individual C test cases in use.
//   - Fuzzing by [CSmith].
//   - Memory correctness check by [Valgrind].
//
// # C Standards Support
//
// Supports most features of C99 and some from later standards.
//
// # Mainstream C Compiler Compatibility
//
//   - C object files follow the standard target ABI and should link with object files produced by other compilers.
//   - Intrinsics are not supported and are not planned.
//   - Only some C language extensions are supported, but this can be extended in some cases.
//   - Only some built-ins are supported, but this can be extended easily in most cases.
//   - Producing position-independent code/shared libraries is not supported, but it is planned, if feasible.
//   - Supporting inline assembler in C files is not planned. However, object files produced by qbecc can be linked with separately assembled `.s` files.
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
