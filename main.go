// Copyright 2023 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command qbecc is a C compiler based on [QBE].
//
// Note: qbecc uses the host C compiler to find system include files and for
// linking executables.
//
// # Performance @ v0.1.16
//
//		goos: linux
//		goarch: amd64
//		pkg: modernc.org/qbecc/lib
//		cpu: AMD Ryzen 9 3900X 12-Core Processor
//		HostCC: gcc (Debian 14.2.0-19) 14.2.0
//		ccgo: v4.32.0
//
//	                                arg   HostCC_O2   HostCC_O1       QBECC   HostCC_O0        CCGO      GOABI0
//	-----------------------------------------------------------------------------------------------------------
//	                      cert:aes.c-24       1.000       0.846       2.135       2.264       1.100       2.202
//	                cert:almabench.c-24       1.000       0.978       1.218       1.450       2.701       3.513
//	              cert:binarytrees.c-24       1.000       1.047       1.160       1.287       2.356       2.786
//	                   cert:bisect.c-24       1.000       0.989       1.145       1.660       1.040       1.196
//	                    cert:chomp.c-24       1.000       1.046       1.103       1.418       1.015       1.404
//	                 cert:fannkuch.c-24       1.000       0.906       1.049       2.441       1.166       1.033
//	                      cert:fft.c-24       1.000       0.858       1.189       0.503       0.960       1.422
//	                    cert:fftsp.c-24       1.000       0.948       1.036       1.028       1.047       1.564
//	                     cert:fftw.c-24       1.000       0.999       1.324       3.884       1.431       1.437
//	                      cert:fib.c-24       1.000       2.541       3.604       4.347       3.047       4.378
//	                   cert:integr.c-24       1.000       3.349       3.357       3.750       3.435       3.677
//	              cert:knucleotide.c-24       1.000       1.021       1.069       1.346       1.413       1.465
//	                    cert:lists.c-24       1.000       0.955       0.981       1.821       0.915       0.933
//	               cert:mandelbrot.c-24       1.000       1.044       1.353       2.643       1.068       1.367
//	                    cert:nbody.c-24       1.000       1.274       1.555       3.210       3.401       4.320
//	                   cert:nsieve.c-24       1.000       0.709       0.938       1.747       0.738       1.063
//	               cert:nsievebits.c-24       1.000       1.050       1.332       3.025       1.193       1.437
//	                   cert:perlin.c-24       1.000       1.091       1.831       2.484       3.072       5.916
//	                    cert:qsort.c-24       1.000       0.987       1.335       1.716       1.484       1.982
//	                     cert:sha1.c-24       1.000       0.681       0.882       1.676       0.947       1.098
//	                     cert:sha3.c-24       1.000       1.048       2.040       5.750       2.347       2.206
//	                cert:siphash24.c-24       1.000       1.376       2.443       4.006       1.547       2.515
//	                 cert:spectral.c-24       1.000       2.122       4.566       2.845       2.144       4.571
//	                    cert:vmach.c-24       1.000       1.081       1.364       1.592       1.175       1.570
//	                qjs:array_for.js-24       1.000       0.849       5.644       1.807       2.798       5.101
//	             qjs:array_for_in.js-24       1.000       1.286       4.884       2.571       4.385       7.360
//	             qjs:array_for_of.js-24       1.000       1.151       7.411       2.955       5.873       9.995
//	   qjs:array_hole_length_decr.js-24       1.000       1.084       5.251       2.452       4.157       7.099
//	        qjs:array_length_decr.js-24       1.000       1.032       5.625       2.327       4.323       7.413
//	                qjs:array_pop.js-24       1.000       0.940       6.499       2.527       4.379       7.851
//	        qjs:array_prop_create.js-24       1.000       0.812       4.921       1.736       2.562       5.142
//	               qjs:array_push.js-24       1.000       1.260       7.719       2.677       4.516       8.307
//	               qjs:array_read.js-24       1.000       0.712       4.040       1.746       2.833       3.979
//	              qjs:array_slice.js-24       1.000       1.114       5.708       3.233       5.954       9.509
//	              qjs:array_write.js-24       1.000       0.736       4.379       2.065       2.811       4.880
//	                 qjs:date_now.js-24       1.000       0.873       6.422       1.954       7.605      11.175
//	               qjs:date_parse.js-24       1.000       1.104       2.973       1.983       3.195       4.750
//	            qjs:empty_do_loop.js-24       1.000       0.464       3.392       0.912       1.607       2.820
//	          qjs:empty_down_loop.js-24       1.000       0.459       3.473       0.804       1.245       2.502
//	         qjs:empty_down_loop2.js-24       1.000       0.875       4.772       1.701       3.085       6.420
//	               qjs:empty_loop.js-24       1.000       0.631       4.487       1.192       1.542       3.345
//	              qjs:factorial10.js-24       1.000       0.709       5.955       1.457       2.633       5.222
//	              qjs:float_arith.js-24       1.000       0.985       5.462       1.610       2.490       4.422
//	      qjs:float_toExponential.js-24       1.000       1.089       4.399       2.226       2.707       5.452
//	            qjs:float_toFixed.js-24       1.000       1.147       4.799       2.472       2.853       6.049
//	        qjs:float_toPrecision.js-24       1.000       1.093       4.307       2.209       2.607       5.106
//	           qjs:float_toString.js-24       1.000       1.090       3.574       2.100       1.969       3.885
//	          qjs:float_to_string.js-24       1.000       1.136       3.348       2.098       1.971       3.668
//	                qjs:func_call.js-24       1.000       0.884       6.786       1.558       2.638       6.084
//	        qjs:func_closure_call.js-24       1.000       0.919       8.591       2.011       3.218       7.786
//	          qjs:global_destruct.js-24       1.000       1.338       6.104       3.226       5.169       8.395
//	   qjs:global_destruct_strict.js-24       1.000       1.353       6.101       3.257       5.164       8.465
//	         qjs:global_func_call.js-24       1.000       0.919       7.410       2.070       3.591       7.070
//	              qjs:global_read.js-24       1.000       1.229       6.717       3.150       4.530       7.412
//	             qjs:global_write.js-24       1.000       1.052       5.612       2.592       4.007       6.899
//	      qjs:global_write_strict.js-24       1.000       1.042       5.570       2.600       3.957       6.884
//	                qjs:int_arith.js-24       1.000       0.575       3.887       1.077       1.655       3.099
//	             qjs:int_toString.js-24       1.000       1.316       5.697       2.339       3.843       8.054
//	            qjs:int_to_string.js-24       1.000       1.207       5.602       2.164       3.565       7.499
//	           qjs:int_to_string2.js-24       1.000       1.297       4.086       2.175       3.540       6.553
//	           qjs:local_destruct.js-24       1.000       1.283       4.302       2.768       3.559       6.267
//	               qjs:map_delete.js-24       1.000       1.164       5.756       2.543       3.947       7.509
//	           qjs:map_set_bigint.js-24       1.000       1.016       7.178       2.632       4.461       8.743
//	              qjs:map_set_int.js-24       1.000       0.968       6.151       2.310       3.734       7.303
//	           qjs:map_set_string.js-24       1.000       1.147       5.677       2.396       3.817       7.243
//	                 qjs:math_min.js-24       1.000       0.837       7.283       2.170       3.518       7.369
//	               qjs:prop_clone.js-24       1.000       1.318       4.159       2.833       3.321       5.936
//	              qjs:prop_create.js-24       1.000       1.092       4.146       2.376       2.588       4.715
//	              qjs:prop_delete.js-24       1.000       1.228       4.236       2.736       3.226       5.797
//	                qjs:prop_read.js-24       1.000       1.171       6.790       2.872       4.266       6.479
//	              qjs:prop_update.js-24       1.000       1.348       7.838       3.268       5.752       9.715
//	               qjs:prop_write.js-24       1.000       0.730       5.802       2.762       4.109       5.969
//	             qjs:regexp_ascii.js-24       1.000       1.183       3.586       2.328       2.760       4.738
//	             qjs:regexp_utf16.js-24       1.000       1.209       3.747       2.405       2.877       4.929
//	            qjs:string_build1.js-24       1.000       1.230       4.963       1.812       2.531       4.675
//	           qjs:string_build1x.js-24       1.000       1.236       5.016       1.759       2.542       4.670
//	            qjs:string_build2.js-24       1.000       1.199       4.471       2.051       3.947       6.883
//	           qjs:string_build2c.js-24       1.000       1.211       4.527       1.761       2.222       4.177
//	            qjs:string_build3.js-24       1.000       1.219       4.327       2.071       3.832       6.676
//	            qjs:string_build4.js-24       1.000       1.196       4.370       2.046       3.922       6.856
//	      qjs:string_build_large1.js-24       1.000       1.290       4.134       2.132       3.359       5.797
//	      qjs:string_build_large2.js-24       1.000       1.244       4.390       2.376       3.933       6.697
//	          qjs:string_to_float.js-24       1.000       1.095       4.898       2.305       2.474       4.243
//	            qjs:string_to_int.js-24       1.000       1.160       5.139       2.164       2.896       5.602
//	         qjs:typed_array_read.js-24       1.000       0.651       4.260       1.543       3.058       4.197
//	        qjs:typed_array_write.js-24       1.000       0.806       4.496       1.780       2.866       4.679
//	          qjs:weak_map_delete.js-24       1.000       1.130       4.709       2.379       3.340       5.885
//	             qjs:weak_map_set.js-24       1.000       1.118       5.971       2.577       4.273       7.803
//	                          sqlite-24       1.000       1.161       1.784       1.816       3.037       4.092
//	-----------------------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.048       3.605       2.133       2.665       4.390
//	                                      HostCC_O2   HostCC_O1       QBECC   HostCC_O0        CCGO      GOABI0
//
//		goos: linux
//		goarch: arm64
//		pkg: modernc.org/qbecc/lib
//		cpu: ARM Cortex-A76 4-Core Processor
//		HostCC: gcc (Debian 12.2.0-14+deb12u1) 12.2.0
//		ccgo: v4.32.1
//
//	                                arg   HostCC_O2   HostCC_O1       QBECC   HostCC_O0        CCGO
//	-----------------------------------------------------------------------------------------------
//	                       cert:aes.c-4       1.000       0.910       3.874       2.405       1.217
//	                 cert:almabench.c-4       1.000       0.971       1.533       1.442       3.784
//	               cert:binarytrees.c-4       1.000       1.052       1.346       1.261       2.019
//	                    cert:bisect.c-4       1.000       0.969       1.217       1.319       1.087
//	                     cert:chomp.c-4       1.000       1.049       1.656       1.721       1.153
//	                  cert:fannkuch.c-4       1.000       0.932       1.665       3.103       1.321
//	                       cert:fft.c-4       1.000       1.001       1.044       1.227       1.146
//	                     cert:fftsp.c-4       1.000       0.923       1.492       2.346       2.146
//	                      cert:fftw.c-4       1.000       1.198       2.337       4.410       1.614
//	                       cert:fib.c-4       1.000       1.713       3.009       2.622       2.451
//	                    cert:integr.c-4       1.000       1.895       3.679       4.768       4.303
//	               cert:knucleotide.c-4       1.000       0.979       1.317       1.589       1.565
//	                     cert:lists.c-4       1.000       0.957       1.373       3.712       0.999
//	                cert:mandelbrot.c-4       1.000       1.071       1.192       2.262       1.150
//	                     cert:nbody.c-4       1.000       1.201       1.765       3.511       3.444
//	                    cert:nsieve.c-4       1.000       1.011       1.159       1.814       1.063
//	                cert:nsievebits.c-4       1.000       0.973       1.401       1.868       1.106
//	                    cert:perlin.c-4       1.000       0.981       3.693       3.949       5.590
//	                     cert:qsort.c-4       1.000       0.888       1.517       1.581       1.363
//	                      cert:sha1.c-4       1.000       0.626       2.120       1.596       1.162
//	                      cert:sha3.c-4       1.000       1.116       6.600       6.945       3.299
//	                 cert:siphash24.c-4       1.000       1.226       4.059       6.810       1.610
//	                  cert:spectral.c-4       1.000       1.418       3.041       3.294       1.606
//	                     cert:vmach.c-4       1.000       0.812       1.901       3.037       1.046
//	                 qjs:array_for.js-4       1.000       1.091      11.574       3.375       6.018
//	              qjs:array_for_in.js-4       1.000       1.312       6.693       3.000       6.516
//	              qjs:array_for_of.js-4       1.000       0.954      10.005       4.109       9.569
//	    qjs:array_hole_length_decr.js-4       1.000       0.927       7.499       3.413       6.148
//	         qjs:array_length_decr.js-4       1.000       1.118      10.061       3.669       8.462
//	                 qjs:array_pop.js-4       1.000       1.024      10.060       3.935       8.692
//	         qjs:array_prop_create.js-4       1.000       1.023       8.909       2.917       4.814
//	                qjs:array_push.js-4       1.000       0.944      10.397       3.687       7.575
//	                qjs:array_read.js-4       1.000       1.042      11.023       3.199       8.700
//	               qjs:array_slice.js-4       1.000       1.123       7.304       2.787       7.875
//	               qjs:array_write.js-4       1.000       0.956       9.481       2.752       6.224
//	                  qjs:date_now.js-4       1.000       0.882       8.101       3.119       9.481
//	                qjs:date_parse.js-4       1.000       1.055       4.150       2.306       5.025
//	             qjs:empty_do_loop.js-4       1.000       1.215      13.263       3.119       6.592
//	           qjs:empty_down_loop.js-4       1.000       1.130      12.295       2.876       4.574
//	          qjs:empty_down_loop2.js-4       1.000       1.180      12.390       3.822       7.215
//	                qjs:empty_loop.js-4       1.000       1.310      13.404       3.422       4.947
//	               qjs:factorial10.js-4       1.000       0.945      12.298       3.741       7.883
//	               qjs:float_arith.js-4       1.000       1.340      14.408       3.548       6.390
//	       qjs:float_toExponential.js-4       1.000       1.223       6.798       2.975       5.235
//	             qjs:float_toFixed.js-4       1.000       1.080       5.998       2.711       5.050
//	         qjs:float_toPrecision.js-4       1.000       1.160       7.484       2.924       5.162
//	            qjs:float_toString.js-4       1.000       1.275       7.119       3.424       4.299
//	           qjs:float_to_string.js-4       1.000       1.295       6.105       3.310       3.760
//	                 qjs:func_call.js-4       1.000       1.023      13.125       3.163       6.655
//	         qjs:func_closure_call.js-4       1.000       1.017      13.700       3.108       6.886
//	           qjs:global_destruct.js-4       1.000       1.025       7.908       3.766       7.530
//	    qjs:global_destruct_strict.js-4       1.000       0.986       7.867       3.855       7.610
//	          qjs:global_func_call.js-4       1.000       0.925      11.601       3.642       7.357
//	               qjs:global_read.js-4       1.000       0.959      11.394       5.044       9.010
//	              qjs:global_write.js-4       1.000       1.216      13.333       4.838       8.482
//	       qjs:global_write_strict.js-4       1.000       1.041      10.687       4.278       7.425
//	                 qjs:int_arith.js-4       1.000       1.232      14.434       3.764       6.541
//	              qjs:int_toString.js-4       1.000       1.268       7.404       2.968       7.866
//	             qjs:int_to_string.js-4       1.000       1.113       6.968       2.702       7.657
//	            qjs:int_to_string2.js-4       1.000       1.220       5.415       2.284       6.178
//	            qjs:local_destruct.js-4       1.000       0.997       5.012       2.936       5.309
//	                qjs:map_delete.js-4       1.000       1.077       7.680       3.333       8.035
//	            qjs:map_set_bigint.js-4       1.000       1.014       9.924       4.067       9.533
//	               qjs:map_set_int.js-4       1.000       1.038       8.148       3.337       7.710
//	            qjs:map_set_string.js-4       1.000       0.985       6.773       2.851       6.291
//	                  qjs:math_min.js-4       1.000       1.012      11.918       4.402       7.700
//	                qjs:prop_clone.js-4       1.000       1.033       4.907       3.004       4.067
//	               qjs:prop_create.js-4       1.000       1.061       6.543       3.224       4.756
//	               qjs:prop_delete.js-4       1.000       1.193       6.731       3.329       5.621
//	                 qjs:prop_read.js-4       1.000       1.028      11.704       4.634       8.676
//	               qjs:prop_update.js-4       1.000       1.037      11.340       4.221       9.273
//	                qjs:prop_write.js-4       1.000       1.005      11.175       4.349      10.072
//	              qjs:regexp_ascii.js-4       1.000       0.976       4.815       2.361       5.546
//	              qjs:regexp_utf16.js-4       1.000       1.160       5.460       2.707       5.535
//	             qjs:string_build1.js-4       1.000       1.529       8.801       3.444       5.530
//	            qjs:string_build1x.js-4       1.000       1.322       9.081       3.417       5.742
//	             qjs:string_build2.js-4       1.000       1.120       6.699       2.710       7.693
//	            qjs:string_build2c.js-4       1.000       1.289       7.286       2.926       4.607
//	             qjs:string_build3.js-4       1.000       1.203       5.905       2.672       8.189
//	             qjs:string_build4.js-4       1.000       1.054       5.909       2.596       7.920
//	       qjs:string_build_large1.js-4       1.000       1.338       5.465       2.524       6.733
//	       qjs:string_build_large2.js-4       1.000       1.079       4.859       2.272       5.674
//	           qjs:string_to_float.js-4       1.000       1.283       7.024       3.287       3.638
//	             qjs:string_to_int.js-4       1.000       1.117       6.906       2.617       4.097
//	          qjs:typed_array_read.js-4       1.000       1.145      12.431       3.467       9.657
//	         qjs:typed_array_write.js-4       1.000       1.250       9.899       2.642       6.189
//	           qjs:weak_map_delete.js-4       1.000       1.042       5.911       2.832       6.275
//	              qjs:weak_map_set.js-4       1.000       1.117       8.041       3.482       7.056
//	                           sqlite-4       1.000       0.996       1.934       2.062       3.175
//	-----------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.088       5.600       3.009       4.522
//	                                      HostCC_O2   HostCC_O1       QBECC   HostCC_O0        CCGO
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
//	linux/arm64      Passes all tests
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
//   - 2026-01-12: Re-enabled linux/arm64 support.
//   - 2025-10-03: Dropped linux/arm64 support, see [issue #5].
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
