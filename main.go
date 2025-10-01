// Copyright 2023 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command qbecc is a [QBE] based C compiler. (WIP)
//
// Note: QBECC uses the host C compiler for finding system include files and
// for linking executables.
//
// # Performance
//
//	goos: linux
//	goarch: amd64
//	pkg: modernc.org/qbecc/lib
//	cpu: AMD Ryzen 9 3900X 12-Core Processor            
//	                 arg      HostCC_O2      HostCC_O1          QBECC         GOABI0      HostCC_O0
//	-----------------------------------------------------------------------------------------------
//	            aes.c-24          1.000          0.872          1.875          2.012          2.161
//	      almabench.c-24          1.000          1.017          1.151          3.316          1.294
//	    binarytrees.c-24          1.000          1.091          1.203          2.886          1.337
//	         bisect.c-24          1.000          0.962          1.149          1.261          1.623
//	          chomp.c-24          1.000          1.053          1.088          1.394          1.430
//	       fannkuch.c-24          1.000          1.051          1.104          1.125          2.541
//	            fft.c-24          1.000          0.878          1.260          1.718          0.525
//	          fftsp.c-24          1.000          0.955          1.064          1.661          1.049
//	           fftw.c-24          1.000          0.992          1.094          1.186          3.075
//	            fib.c-24          1.000          2.392          3.377          4.096          4.130
//	         integr.c-24          1.000          3.506          3.533          3.866          3.994
//	    knucleotide.c-24          1.000          1.026          1.081          1.514          1.357
//	          lists.c-24          1.000          1.024          0.990          0.970          1.841
//	     mandelbrot.c-24          1.000          1.024          1.048          1.060          2.030
//	          nbody.c-24          1.000          0.854          0.859          2.327          1.820
//	         nsieve.c-24          1.000          0.794          0.989          1.070          2.002
//	     nsievebits.c-24          1.000          1.022          1.305          1.336          3.057
//	         perlin.c-24          1.000          1.136          1.806          5.492          2.785
//	          qsort.c-24          1.000          0.983          1.286          1.849          1.631
//	           sha1.c-24          1.000          0.693          0.906          1.121          1.666
//	           sha3.c-24          1.000          1.065         10.569         10.787          5.401
//	      siphash24.c-24          1.000          1.359          2.275          2.424          3.769
//	       spectral.c-24          1.000          2.117          4.534          4.538          3.178
//	          vmach.c-24          1.000          1.104          1.364          1.530          1.614
//	-----------------------------------------------------------------------------------------------
//	             geomean          1.000          1.116          1.523          2.022          2.042
//
// HostCC is gcc (Debian 12.2.0-14+deb12u1) 12.2.0
//
// # C targets
//
//	linux/amd64     Passes all tests
//	linux/arm64     Passes most tests
//
// # Go ABI0 targets
//
//	linux/amd64     Passes all tests
//
// # CC compatible flags
//
// These flags are recognized. Some are passed to the host C compiler for
// configuration. Some are used by QBECC, and many others are ignored. Passing
// a flag not listed in this documentation results in an error.
//
// # -D: Define macro
//
// -D foo is the same as
//
//	#define foo 1
//
// and -D foo=bar is the same as
//
//	# define foo bar
//
// # -E: Preprocess
//
// Stop after the preprocessing stage; do not run the compiler proper. 
//
// # -I <dir>: Include directory
//
// Add the directory dir to the list of directories to be searched for header files.
//
// # -L <dir>: Library directory
//
// Add directory dir to the list of directories to be searched for -l.
//
// # -MF <file>: preprocessor directive
//
// Like -M but do not mention header files that are found in system header
// directories, nor header files that are included, directly or indirectly,
// from such a header. Ignored.
//
// # -MMD: preprocessor directive
//
// Like -MD except mention only user header files, not system header files. Ignored.
//
// # -O [<arg>]: Optimization
//
// Select optimization level.
//
// # -S: Keep assembler code
//
// Stop after the stage of compilation proper; do not assemble.
//
// # -U: Undefine macro
//
// Cancel any previous definition of name, either built in or provided with a -D option.
//
// # -W*: Configure warnings
//
// Enables extra warning flags. Ignored.
//
// # -ansi: Use ANSI C
//
// Select the ANSI C language standard.
//
// # -c: Do not link
//
// Compile or assemble the source files, but do not link. Ignored with --abi0.
//
// # -fno-asm: Disable asm keyword
//
// Do not recognize asm, inline or typeof as a keyword, so that code can use these words as identifiers. 
//
// # -f*: Other compiler flags
//
// All other -f* flags are ignored.
//
// # -g: Debugging info
//
// Produce debugging information.
//
// # -idirafter <dir>: Include directory
//
// Add the directory dir at the end of the list of directories to be searched
// for header files during preprocessing.
//
// # -iquote <dir>: Include "foo.h" directory
//
// Add the directory dir to the list of directories to be searched for the
// #include "foo.h" directive.
//
// # -isystem <dir>: Include <foo.h> directory
//
// Add the directory dir to the list of directories to be searched for both
// #include "foo.h" and #include <bar.h> directives.
//
// # -l <foo>: Link with libfoo
//
// Search the library named library when linking.
//
// # -o <file>: Output file name
//
// Place the primary output in file <file>.
//
// # -pedantic: ISO C warnings.
//
// Issue all the warnings demanded by strict ISO C. Ignored.
//
// # -rdynamic: linker flag
//
// Pass the flag -export-dynamic to the ELF linker, on targets that support it. Ignored.
//
// # -shared: Produce a shared object
//
// Note: Shared objects created by qbecc are not proper objects that a host C
// compiler can link against. They are good only for producing Go ABI0
// assembler later. For that all the inputs going into the shared objects need
// to be compiled with --keep-ssa.
//
// # -std=cxx: Select C standard
//
// Select the C standard to use, for example -std=c99.
//
// # -w: Disable warnings
//
// Inhibit all warning messages.
//
// # QBECC specific flags
//
// These flags are used only by QBECC.
//
// # --abi0wrap <importPath>: Generate ABI0 wrappers
//
// This flags invokes a helper tool for interoperatbility with [ccgo/v4]
// generated code.  When this flag is present, all other flags and arguments
// are ignored. The tool generates abi0_goos_goarch.{go,s} in the current
// directory. The .go file declares Go prototypes for the assembler wrappers
// in the .s file.  The assembler wrappers are created for functions in the Go
// package <importPath>, which have the ccgo/v4 signature
//
//	func X.*(tls *libc.TLS, ...).
//
// This tool currently correctly handles only wrapping the ccgo-produced
// modernc.org/libc.
//
// # --cc=<string>: Select host C compiler
//
// Name the C compiler to use for system headers discovery and linking.
//
// # --dump-ssa: Output SSA
//
// Output SSA to stderr.
//
// # --extended-errors: Turn on multi line errors
//
// Without this flag only the first line of errors are reported.
//
// # --goabi0: Target Go assembler
//
// Produce Go [ABI0] assembler code.
//
// # --goarch <string>: target GOARCH
//
// Select Go target architecture for cross compiling when/where supported.
//
// # --goos <string>: target GOOS
//
// Select Go target OS for cross compiling when/where supported.
//
// # --keep-ssa: Store the IR in output files
//
// Preserve the IR in the object/executable files so they can be later used
// with --goabi0.
//
// # --package-name <string>: Set Go package name
//
// Set the Go package name when linking using --goabi0. Defaults to "main".
//
// # --ssa-header <string>: Set SSA header
//
// The string is injected into the SSA verbatim.
//
// # --target <string>: QBE target
//
// The argument must be a valid QBE target for cross compiling when/where
// supported. For example
//
//	--target=amd64_sysv.
//
// # --unsigned-enums: GCC compatible enum signedness
//
// The signedndess of enum types is implementation defined. Some non-portable C
// code depends on GCC-specific enum signedness rules. This flag may help in
// compiling such code.
//
// # QBECCFLAGS
//
// This environment variable is used to pass a comma separated list of options
// or option=value. For example:
//
//	QBECCFLAGS=--keep-ssa qbecc main.c
//
// is the same as
//
//	qbecc main.c --keep-ssa
//
// [ABI0]: https://tip.golang.org/doc/asm
// [QBE]: https://c9x.me/compile/
// [TCC]: https://bellard.org/tcc/
// [ccgo/v4]: https://pkg.go.dev/modernc.org/ccgo/v4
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
