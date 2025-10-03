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
//	                 arg      HostCC_O2      HostCC_O1          QBECC           CCGO         GOABI0      HostCC_O0
//	--------------------------------------------------------------------------------------------------------------
//	            aes.c-24          1.000          0.892          1.885          1.134          1.974          2.132
//	      almabench.c-24          1.000          1.016          1.159          2.590          3.292          1.287
//	    binarytrees.c-24          1.000          1.100          1.214          2.537          2.902          1.315
//	         bisect.c-24          1.000          1.047          1.192          1.322          1.306          1.655
//	          chomp.c-24          1.000          1.048          1.107          1.090          1.383          1.443
//	       fannkuch.c-24          1.000          1.067          1.130          1.349          1.121          2.620
//	            fft.c-24          1.000          0.899          1.278          1.338          1.705          0.530
//	          fftsp.c-24          1.000          0.953          1.061          1.195          1.653          1.045
//	           fftw.c-24          1.000          0.951          1.057          1.168          1.179          2.966
//	            fib.c-24          1.000          2.375          3.345          3.407          4.104          4.149
//	         integr.c-24          1.000          3.535          3.591          4.377          3.920          4.037
//	    knucleotide.c-24          1.000          1.035          1.077          1.066          1.517          1.364
//	          lists.c-24          1.000          1.010          1.015          1.005          0.968          2.156
//	     mandelbrot.c-24          1.000          1.026          1.060          1.293          1.056          2.056
//	          nbody.c-24          1.000          0.870          0.887          2.046          2.453          1.860
//	         nsieve.c-24          1.000          0.734          0.968          0.784          1.054          1.811
//	     nsievebits.c-24          1.000          1.044          1.316          1.247          1.397          3.039
//	         perlin.c-24          1.000          1.156          1.806          3.382          5.821          2.784
//	          qsort.c-24          1.000          1.019          1.303          1.464          1.968          1.678
//	           sha1.c-24          1.000          0.743          0.904          1.031          1.153          1.699
//	           sha3.c-24          1.000          1.056         10.415          2.348         11.005          5.315
//	      siphash24.c-24          1.000          1.355          2.309          1.583          2.459          3.766
//	       spectral.c-24          1.000          2.106          4.427          2.231          4.602          3.071
//	          vmach.c-24          1.000          1.136          1.385          1.186          1.514          1.546
//	--------------------------------------------------------------------------------------------------------------
//	             geomean          1.000          1.126          1.532          1.577          2.045          2.046
//
// # Hardening
//
//  * There are 1000+ individual C test cases in use.
//  * Each commit is tested using [CSmith] for 4 hours or 4000 tests, whichever comes first.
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
