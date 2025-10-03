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
//	                 arg      HostCC_O2      HostCC_O1          QBECC         GOABI0      HostCC_O0
//	-----------------------------------------------------------------------------------------------
//	            aes.c-24          1.000          0.872          1.875          2.012          2.161
//	      almabench.c-24          1.000          1.017          1.151          3.316          1.294
//	    binarytrees.c-24          1.000          1.091          1.203          2.886          1.337
//	         bisect.c-24          1.000          0.962          1.149          1.261          1.623
//	          chomp.c-24          1.000          1.053          1.088          1.394          1.430
//	       fannkuch.c-24          1.000          1.051          1.104          1.125          2.541
//	            fft.c-24          1.000          0.878          1.260          1.718          0.525
//	          fftsp.c-24          1.000          0.955          1.064          1.661          1.049
//	           fftw.c-24          1.000          0.992          1.094          1.186          3.075
//	            fib.c-24          1.000          2.392          3.377          4.096          4.130
//	         integr.c-24          1.000          3.506          3.533          3.866          3.994
//	    knucleotide.c-24          1.000          1.026          1.081          1.514          1.357
//	          lists.c-24          1.000          1.024          0.990          0.970          1.841
//	     mandelbrot.c-24          1.000          1.024          1.048          1.060          2.030
//	          nbody.c-24          1.000          0.854          0.859          2.327          1.820
//	         nsieve.c-24          1.000          0.794          0.989          1.070          2.002
//	     nsievebits.c-24          1.000          1.022          1.305          1.336          3.057
//	         perlin.c-24          1.000          1.136          1.806          5.492          2.785
//	          qsort.c-24          1.000          0.983          1.286          1.849          1.631
//	           sha1.c-24          1.000          0.693          0.906          1.121          1.666
//	           sha3.c-24          1.000          1.065         10.569         10.787          5.401
//	      siphash24.c-24          1.000          1.359          2.275          2.424          3.769
//	       spectral.c-24          1.000          2.117          4.534          4.538          3.178
//	          vmach.c-24          1.000          1.104          1.364          1.530          1.614
//	-----------------------------------------------------------------------------------------------
//	             geomean          1.000          1.116          1.523          2.022          2.042
//
//	goos: linux
//	goarch: arm64
//	pkg: modernc.org/qbecc/lib
//	cpu: Cortex-A76 (Raspberry Pi 5)
//	HostCC: gcc (Debian 12.2.0-14+deb12u1) 12.2.0
//	                 arg      HostCC_O2      HostCC_O1          QBECC      HostCC_O0
//	--------------------------------------------------------------------------------
//	             aes.c-4          1.000          0.971          3.739          2.548
//	       almabench.c-4          1.000          1.028          1.435          1.541
//	     binarytrees.c-4          1.000          1.133          1.212          1.354
//	          bisect.c-4          1.000          1.001          1.134          1.359
//	           chomp.c-4          1.000          1.095          1.567          1.815
//	        fannkuch.c-4          1.000          0.979          1.623          3.264
//	             fft.c-4          1.000          0.990          1.049          1.337
//	           fftsp.c-4          1.000          1.042          1.443          2.647
//	            fftw.c-4          1.000          1.347          2.331          4.955
//	             fib.c-4          1.000          1.844          2.833          2.823
//	          integr.c-4          1.000          1.988          3.464          5.025
//	     knucleotide.c-4          1.000          1.023          1.227          1.679
//	           lists.c-4          1.000          1.005          1.344          3.778
//	      mandelbrot.c-4          1.000          1.156          1.201          2.422
//	           nbody.c-4          1.000          1.320          1.771          3.875
//	          nsieve.c-4          1.000          1.020          1.152          2.021
//	      nsievebits.c-4          1.000          1.011          1.384          2.005
//	          perlin.c-4          1.000          1.121          3.821          4.519
//	           qsort.c-4          1.000          0.949          1.529          1.694
//	            sha1.c-4          1.000          0.663          2.039          1.685
//	            sha3.c-4          1.000          1.211         10.335          7.470
//	       siphash24.c-4          1.000          1.307          3.982          7.279
//	        spectral.c-4          1.000          1.503          2.635          3.521
//	           vmach.c-4          1.000          0.864          1.811          3.220
//	--------------------------------------------------------------------------------
//	             geomean          1.000          1.118          1.944          2.689
//
// # Hardening
//
//  * There are 1000+ individual C test cases in use.
//  * Each commit is tested using [CSmith] for 4 hours or 4000 tests, whichever comes first.
//  * On targets supporting [Valgrind], all produced C binaries are tested via `valgrind --tool=memcheck`.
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
//	linux/arm64      Two known CSmith failures, see issue #1 and #4
//
// [issue #1], [issue #4]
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
// [issue #1]: https://gitlab.com/cznic/qbecc/-/issues/1
// [issue #4]: https://gitlab.com/cznic/qbecc/-/issues/4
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
