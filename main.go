// Copyright 2023 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command qbecc is a [QBE] based C compiler.
//
// Note: qbecc uses the host C compiler for finding system include files and
// for linking executables.
//
// # Performance
//
//	goos: linux
//	goarch: amd64
//	pkg: modernc.org/qbecc/lib
//	cpu: AMD Ryzen 9 3900X 12-Core Processor            
//	HostCC: gcc (Debian 12.2.0-14+deb12u1) 12.2.0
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
//	goos: linux
//	goarch: arm64
//	pkg: modernc.org/qbecc/lib
//	cpu: Cortex-A76 (Raspberry Pi 5)
//	HostCC: gcc (Debian 12.2.0-14+deb12u1) 12.2.0
//	                 arg      HostCC_O2      HostCC_O1          QBECC      HostCC_O0
//	--------------------------------------------------------------------------------
//	             aes.c-4          1.000          0.971          3.739          2.548
//	       almabench.c-4          1.000          1.028          1.435          1.541
//	     binarytrees.c-4          1.000          1.133          1.212          1.354
//	          bisect.c-4          1.000          1.001          1.134          1.359
//	           chomp.c-4          1.000          1.095          1.567          1.815
//	        fannkuch.c-4          1.000          0.979          1.623          3.264
//	             fft.c-4          1.000          0.990          1.049          1.337
//	           fftsp.c-4          1.000          1.042          1.443          2.647
//	            fftw.c-4          1.000          1.347          2.331          4.955
//	             fib.c-4          1.000          1.844          2.833          2.823
//	          integr.c-4          1.000          1.988          3.464          5.025
//	     knucleotide.c-4          1.000          1.023          1.227          1.679
//	           lists.c-4          1.000          1.005          1.344          3.778
//	      mandelbrot.c-4          1.000          1.156          1.201          2.422
//	           nbody.c-4          1.000          1.320          1.771          3.875
//	          nsieve.c-4          1.000          1.020          1.152          2.021
//	      nsievebits.c-4          1.000          1.011          1.384          2.005
//	          perlin.c-4          1.000          1.121          3.821          4.519
//	           qsort.c-4          1.000          0.949          1.529          1.694
//	            sha1.c-4          1.000          0.663          2.039          1.685
//	            sha3.c-4          1.000          1.211         10.335          7.470
//	       siphash24.c-4          1.000          1.307          3.982          7.279
//	        spectral.c-4          1.000          1.503          2.635          3.521
//	           vmach.c-4          1.000          0.864          1.811          3.220
//	--------------------------------------------------------------------------------
//	             geomean          1.000          1.118          1.944          2.689
//
// # Hardening
//
//  - There are 1000+ individual C test cases in use.
//  - Each commit is tested using [CSmith] for the duration of 4 hours or 4000 tests, whichever comes first.
//  - On targets supporting [Valgrind], all produces binaries are tested via '$ valgrind --tool=memcheck <the-binary>'.
//
// # C Standards Support
//
// Most of C standards up to C99 and some features of newer C standards are
// supported.
//
// # Mainstream C Compilers Compatibility
//
//  - C object files follow the standard target ABI and they should link with object files coming from other compilers normally.
//  - Intrinsics are not supported and not planned.
//  - Only some C language extensions are supported, but this can be extended in some cases.
//  - Only some built-ins are supported, but this can be extended easily most of the time.
//  - Producing position independent code/shared libraries is not supported, but it is planned - if feasible.
//  - Supporting assembler code in C files is not planned. However, C targets should link with assembler .s files just fine.
//
// # Supported C Targets
//
//	linux/amd64     Passes all tests
//	linux/arm64     One known CSmith failure, see issue #1
//
// [issue #1]
//
// # Supported Go ABI0 Targets
//
//	linux/amd64     Passes all tests
//
// Go ABI0 targets can currently link only to libc, which is provided by
// [modernc.org/libc]. The assembler code is CGo-free and uses Go movable
// stacks normally. Support for linking to other Go packages produced by qbecc
// is planned, but the work on this linker feature has not yet started.
//
// # CC Compatible Flags
//
// These flags are recognized. Some are passed to the host C compiler for
// configuration. Some are used by qbecc, and many others are ignored. Passing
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
// If <file> has extension .s or .go then --goabi0 is implied.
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
// # Qbecc Specific Flags
//
// These flags are used only by qbecc.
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
// Produce Go [ABI0] assembler code in an .s file and the respective Go
// declarations in a .go file. Passing '-o foo.s' or '-o foo.go' both produce
// two files, foo.go and foo.s.
//
// Note that while --goabi0 is in effect, the input file(s) must be ELF objects
// (foo-binary) and not C files (foo.c). The ELF object file(s) must have been
// produced by qbecc --keep-ssa.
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
// # Example: Single File Command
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
//	.......,,,,,,,---------------------''''''''```:~&&*& `''''''-----,,,,,,,,,,,,,
//	.......,,,,,---------------------'''''''''```:!~= @*!:`''''''------,,,,,,,,,,,
//	......,,,,,--------------------'''''''''````:!*=`#.*~:```'''''------,,,,,,,,,,
//	.....,,,,---------------------'''''''''````:~,=`* :@,~:````''''-------,,,,,,,,
//	.....,,,--------------------'''''''''```:::!~=&    -'*!:````''''-------,,,,,,,
//	....,,,--------------------''''''''``::::!!!~'      :*!!::````'''-------,,,,,,
//	....,,-------------------''''''''``:!~*~~~~*=@*    ,#=**!::::&:`''-------,,,,,
//	...,,-------------------''''''````:!=-:@===' ,~#. `&*::-**~~~#~:''--------,,,,
//	...,,-----------------'''''``````::!=   !-~             '#&  .&!`''-------,,,,
//	...,----------------'''````````:::!~*'  =                 '  &=:``'--------,,,
//	..,---------------''``````````:::!~'&`,                      ~~:``''--------,,
//	..,------------'''`::::`````:::!!~`.-                       #@~!:`''--------,,
//	..---------'''''``!=~!!!!!!!!!!!~*@'                         '=**`'''--------,
//	.,-----'''''''```::#=**~*,=*~~~~*#'*                           !.`'''--------,
//	.----''''''''````:!~&=@,& !#-=**= #                           '=!:'''---------
//	.--''''''''`````:!!*='  =. * :#&@.                            @&!`''''--------
//	.-''''''''`````:!!~@#'@       @'.,                            &!!`''''--------
//	.''''''''````::&**=#&           :                              ~:`''''--------
//	.''''''`::::!!~='# .!           &                             '!``''''--------
//	.``::!@!!:!~~~=-&  `                                         @!:``''''--------
//	.                                                          !&*!:``''''--------
//	.``::!@!!:!~~~=-&  `                                         @!:``''''--------
//	.''''''`::::!!~='# .!           &                             '!``''''--------
//	.''''''''````::&**=#&           :                              ~:`''''--------
//	.-''''''''`````:!!~@#'@       @'.,                            &!!`''''--------
//	.--''''''''`````:!!*='  =. * :#&@.                            @&!`''''--------
//	.----''''''''````:!~&=@,& !#-=**= #                           '=!:'''---------
//	.,-----'''''''```::#=**~*,=*~~~~*#'*                           !.`'''--------,
//	..---------'''''``!=~!!!!!!!!!!!~*@'                         '=**`'''--------,
//	..,------------'''`::::`````:::!!~`.-                       #@~!:`''--------,,
//	..,---------------''``````````:::!~'&`,                      ~~:``''--------,,
//	...,----------------'''````````:::!~*'  =                 '  &=:``'--------,,,
//	...,,-----------------'''''``````::!=   !-~             '#&  .&!`''-------,,,,
//	...,,-------------------''''''````:!=-:@===' ,~#. `&*::-**~~~#~:''--------,,,,
//	....,,-------------------''''''''``:!~*~~~~*=@*    ,#=**!::::&:`''-------,,,,,
//	....,,,--------------------''''''''``::::!!!~'      :*!!::````'''-------,,,,,,
//	.....,,,--------------------'''''''''```:::!~=&    -'*!:````''''-------,,,,,,,
//	.....,,,,---------------------'''''''''````:~,=`* :@,~:````''''-------,,,,,,,,
//	......,,,,,--------------------'''''''''````:!*=`#.*~:```'''''------,,,,,,,,,,
//	.......,,,,,---------------------'''''''''```:!~= @*!:`''''''------,,,,,,,,,,,
//	$ rm a.out ; qbecc --keep-ssa main.c && ./a.out
//	        ... same output
//	$ qbecc -o main.go a.out && go run .
//	        ... same output
//	$ 
// # Example: Mutlti File Command
//
//	$ pwd  
//	/home/jnml/src/modernc.org/qbecc
//	$ go install
//	$ cd _examples/mandelbrot2/
//	/home/jnml/src/modernc.org/qbecc/_examples/mandelbrot2
//	$ ls
//	main.c  mandelbrot.c
//	$ gcc -c *.c && gcc *.o && ./a.out
//	--- ASCII Mandelbrot Set ---
//	.......,,,,,,,---------------------''''''''```:~&&*& `''''''-----,,,,,,,,,,,,,
//	.......,,,,,---------------------'''''''''```:!~= @*!:`''''''------,,,,,,,,,,,
//	......,,,,,--------------------'''''''''````:!*=`#.*~:```'''''------,,,,,,,,,,
//	.....,,,,---------------------'''''''''````:~,=`* :@,~:````''''-------,,,,,,,,
//	.....,,,--------------------'''''''''```:::!~=&    -'*!:````''''-------,,,,,,,
//	....,,,--------------------''''''''``::::!!!~'      :*!!::````'''-------,,,,,,
//	....,,-------------------''''''''``:!~*~~~~*=@*    ,#=**!::::&:`''-------,,,,,
//	...,,-------------------''''''````:!=-:@===' ,~#. `&*::-**~~~#~:''--------,,,,
//	...,,-----------------'''''``````::!=   !-~             '#&  .&!`''-------,,,,
//	...,----------------'''````````:::!~*'  =                 '  &=:``'--------,,,
//	..,---------------''``````````:::!~'&`,                      ~~:``''--------,,
//	..,------------'''`::::`````:::!!~`.-                       #@~!:`''--------,,
//	..---------'''''``!=~!!!!!!!!!!!~*@'                         '=**`'''--------,
//	.,-----'''''''```::#=**~*,=*~~~~*#'*                           !.`'''--------,
//	.----''''''''````:!~&=@,& !#-=**= #                           '=!:'''---------
//	.--''''''''`````:!!*='  =. * :#&@.                            @&!`''''--------
//	.-''''''''`````:!!~@#'@       @'.,                            &!!`''''--------
//	.''''''''````::&**=#&           :                              ~:`''''--------
//	.''''''`::::!!~='# .!           &                             '!``''''--------
//	.``::!@!!:!~~~=-&  `                                         @!:``''''--------
//	.                                                          !&*!:``''''--------
//	.``::!@!!:!~~~=-&  `                                         @!:``''''--------
//	.''''''`::::!!~='# .!           &                             '!``''''--------
//	.''''''''````::&**=#&           :                              ~:`''''--------
//	.-''''''''`````:!!~@#'@       @'.,                            &!!`''''--------
//	.--''''''''`````:!!*='  =. * :#&@.                            @&!`''''--------
//	.----''''''''````:!~&=@,& !#-=**= #                           '=!:'''---------
//	.,-----'''''''```::#=**~*,=*~~~~*#'*                           !.`'''--------,
//	..---------'''''``!=~!!!!!!!!!!!~*@'                         '=**`'''--------,
//	..,------------'''`::::`````:::!!~`.-                       #@~!:`''--------,,
//	..,---------------''``````````:::!~'&`,                      ~~:``''--------,,
//	...,----------------'''````````:::!~*'  =                 '  &=:``'--------,,,
//	...,,-----------------'''''``````::!=   !-~             '#&  .&!`''-------,,,,
//	...,,-------------------''''''````:!=-:@===' ,~#. `&*::-**~~~#~:''--------,,,,
//	....,,-------------------''''''''``:!~*~~~~*=@*    ,#=**!::::&:`''-------,,,,,
//	....,,,--------------------''''''''``::::!!!~'      :*!!::````'''-------,,,,,,
//	.....,,,--------------------'''''''''```:::!~=&    -'*!:````''''-------,,,,,,,
//	.....,,,,---------------------'''''''''````:~,=`* :@,~:````''''-------,,,,,,,,
//	......,,,,,--------------------'''''''''````:!*=`#.*~:```'''''------,,,,,,,,,,
//	.......,,,,,---------------------'''''''''```:!~= @*!:`''''''------,,,,,,,,,,,
//	$ rm *.o && qbecc --keep-ssa -c *.c && qbecc -o main.go *.o && go run .
//	        ... same output
//	$ 
//
//
// [ABI0]: https://tip.golang.org/doc/asm
// [CSmith]: https://en.wikipedia.org/wiki/Csmith
// [QBE]: https://c9x.me/compile/
// [TCC]: https://bellard.org/tcc/
// [Valgrind]: https://en.wikipedia.org/wiki/Valgrind
// [ccgo/v4]: https://pkg.go.dev/modernc.org/ccgo/v4
// [issue #1]: https://gitlab.com/cznic/qbecc/-/issues/1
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
