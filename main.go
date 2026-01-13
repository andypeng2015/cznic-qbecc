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
//		goos: linux
//		goarch: amd64
//		pkg: modernc.org/qbecc/lib
//		cpu: AMD Ryzen 9 3900X 12-Core Processor
//		HostCC: gcc (Debian 14.2.0-19) 14.2.0
//		ccgo: v4.30.1
//
//	                                arg   HostCC_O2   HostCC_O1       QBECC   HostCC_O0        CCGO      GOABI0
//	-----------------------------------------------------------------------------------------------------------
//	                      cert:aes.c-24       1.000       0.859       2.179       2.254       1.112       2.239
//	                cert:almabench.c-24       1.000       1.009       1.269       1.417       2.807       3.658
//	              cert:binarytrees.c-24       1.000       1.068       1.188       1.283       2.369       2.841
//	                   cert:bisect.c-24       1.000       1.005       1.166       1.664       1.047       1.215
//	                    cert:chomp.c-24       1.000       1.059       1.117       1.428       1.037       1.393
//	                 cert:fannkuch.c-24       1.000       0.923       1.059       2.440       1.218       1.060
//	                      cert:fft.c-24       1.000       0.898       1.191       0.555       0.970       1.422
//	                    cert:fftsp.c-24       1.000       0.951       1.050       1.048       1.146       1.589
//	                     cert:fftw.c-24       1.000       1.036       1.344       3.961       1.462       1.447
//	                      cert:fib.c-24       1.000       2.558       3.639       4.356       3.076       4.390
//	                   cert:integr.c-24       1.000       3.386       3.383       3.793       3.490       3.738
//	              cert:knucleotide.c-24       1.000       1.048       1.102       1.352       1.442       1.500
//	                    cert:lists.c-24       1.000       1.037       1.018       1.765       0.957       0.965
//	               cert:mandelbrot.c-24       1.000       1.068       1.366       2.666       1.068       1.377
//	                    cert:nbody.c-24       1.000       1.302       1.579       3.274       3.518       4.238
//	                   cert:nsieve.c-24       1.000       0.727       1.016       1.763       0.739       1.055
//	               cert:nsievebits.c-24       1.000       1.075       1.351       3.043       1.233       1.332
//	                   cert:perlin.c-24       1.000       1.095       1.864       2.541       3.132       5.935
//	                    cert:qsort.c-24       1.000       1.000       1.366       1.716       1.485       1.973
//	                     cert:sha1.c-24       1.000       0.682       0.908       1.689       0.955       1.053
//	                     cert:sha3.c-24       1.000       1.071      11.850       5.889       2.375      12.006
//	                cert:siphash24.c-24       1.000       1.388       2.468       4.035       1.561       2.532
//	                 cert:spectral.c-24       1.000       2.142       4.568       2.909       2.148       4.626
//	                    cert:vmach.c-24       1.000       1.099       1.400       1.609       1.129       1.595
//	                qjs:array_for.js-24       1.000       0.904       3.991       1.822       3.184       4.723
//	             qjs:array_for_in.js-24       1.000       1.292       3.242       2.503       4.429       7.218
//	             qjs:array_for_of.js-24       1.000       1.145       4.897       2.950       6.123      10.238
//	   qjs:array_hole_length_decr.js-24       1.000       1.102       3.366       2.493       4.280       7.186
//	        qjs:array_length_decr.js-24       1.000       1.042       3.615       2.351       4.431       7.886
//	                qjs:array_pop.js-24       1.000       1.017       4.805       2.611       4.811       8.132
//	        qjs:array_prop_create.js-24       1.000       0.896       3.308       1.764       2.684       5.223
//	               qjs:array_push.js-24       1.000       1.265       5.439       2.659       4.872       8.466
//	               qjs:array_read.js-24       1.000       0.702       2.797       1.763       2.934       3.924
//	              qjs:array_slice.js-24       1.000       1.091       3.661       3.254       6.352       9.554
//	              qjs:array_write.js-24       1.000       0.748       2.943       2.093       2.707       4.959
//	                 qjs:date_now.js-24       1.000       0.931       4.793       1.877       8.606      11.843
//	               qjs:date_parse.js-24       1.000       1.095       2.402       1.971       3.439       4.845
//	            qjs:empty_do_loop.js-24       1.000       0.466       2.456       0.930       1.629       2.881
//	          qjs:empty_down_loop.js-24       1.000       0.469       2.398       0.813       1.326       2.560
//	         qjs:empty_down_loop2.js-24       1.000       0.886       3.100       1.712       3.025       6.481
//	               qjs:empty_loop.js-24       1.000       0.625       3.043       1.180       1.515       3.316
//	              qjs:factorial10.js-24       1.000       0.701       4.443       1.442       2.684       5.366
//	              qjs:float_arith.js-24       1.000       0.970       3.829       1.641       2.479       4.559
//	      qjs:float_toExponential.js-24       1.000       1.171       3.212       2.334       2.733       5.611
//	            qjs:float_toFixed.js-24       1.000       1.161       3.669       2.508       2.898       6.197
//	        qjs:float_toPrecision.js-24       1.000       1.102       3.116       2.212       2.663       5.170
//	           qjs:float_toString.js-24       1.000       1.107       2.473       2.145       2.056       3.934
//	          qjs:float_to_string.js-24       1.000       1.150       2.153       2.142       1.991       3.668
//	                qjs:func_call.js-24       1.000       0.900       5.504       1.599       2.745       6.184
//	        qjs:func_closure_call.js-24       1.000       0.930       6.939       2.058       3.547       8.010
//	          qjs:global_destruct.js-24       1.000       1.345       3.842       3.335       5.362       8.694
//	   qjs:global_destruct_strict.js-24       1.000       1.355       3.886       3.327       5.360       8.624
//	         qjs:global_func_call.js-24       1.000       0.898       5.781       2.050       3.693       7.065
//	              qjs:global_read.js-24       1.000       1.179       4.283       3.095       4.571       7.519
//	             qjs:global_write.js-24       1.000       1.014       3.423       2.541       3.904       6.934
//	      qjs:global_write_strict.js-24       1.000       1.008       3.429       2.513       3.914       6.832
//	                qjs:int_arith.js-24       1.000       0.547       2.815       1.078       1.616       3.121
//	             qjs:int_toString.js-24       1.000       1.294       4.313       2.351       4.002       7.919
//	            qjs:int_to_string.js-24       1.000       1.156       4.166       2.089       3.584       7.291
//	           qjs:int_to_string2.js-24       1.000       1.352       2.832       2.297       3.755       7.097
//	           qjs:local_destruct.js-24       1.000       1.266       2.758       2.828       3.678       6.517
//	               qjs:map_delete.js-24       1.000       1.167       4.294       2.568       4.236       7.537
//	           qjs:map_set_bigint.js-24       1.000       1.055       5.781       2.882       4.849       9.667
//	              qjs:map_set_int.js-24       1.000       1.047       4.740       2.433       3.852       7.897
//	           qjs:map_set_string.js-24       1.000       1.134       4.244       2.426       3.935       7.338
//	                 qjs:math_min.js-24       1.000       0.817       5.471       2.399       3.697       7.082
//	               qjs:prop_clone.js-24       1.000       1.274       2.722       2.741       3.201       5.813
//	              qjs:prop_create.js-24       1.000       1.034       2.583       2.283       2.451       4.513
//	              qjs:prop_delete.js-24       1.000       1.194       2.746       2.519       3.089       5.659
//	                qjs:prop_read.js-24       1.000       1.150       4.527       2.799       4.186       6.505
//	              qjs:prop_update.js-24       1.000       1.319       4.585       3.195       5.753       9.736
//	               qjs:prop_write.js-24       1.000       0.708       3.276       2.736       4.048       5.671
//	             qjs:regexp_ascii.js-24       1.000       1.149       2.459       2.234       2.684       4.655
//	             qjs:regexp_utf16.js-24       1.000       1.206       2.522       2.382       2.866       4.967
//	            qjs:string_build1.js-24       1.000       1.201       2.965       1.751       2.552       4.774
//	           qjs:string_build1x.js-24       1.000       1.198       2.953       1.723       2.511       4.726
//	            qjs:string_build2.js-24       1.000       1.185       3.084       1.975       3.761       6.667
//	           qjs:string_build2c.js-24       1.000       1.155       2.832       1.671       2.253       4.140
//	            qjs:string_build3.js-24       1.000       1.116       2.848       1.986       3.638       6.375
//	            qjs:string_build4.js-24       1.000       1.154       3.010       1.984       3.681       6.724
//	      qjs:string_build_large1.js-24       1.000       1.173       2.545       1.981       3.222       5.600
//	      qjs:string_build_large2.js-24       1.000       1.173       2.802       2.095       3.689       6.420
//	          qjs:string_to_float.js-24       1.000       1.081       2.689       2.395       2.508       4.315
//	            qjs:string_to_int.js-24       1.000       1.132       2.934       2.199       2.831       5.434
//	         qjs:typed_array_read.js-24       1.000       0.634       3.027       1.552       2.984       4.244
//	        qjs:typed_array_write.js-24       1.000       0.810       2.832       1.782       2.625       4.708
//	          qjs:weak_map_delete.js-24       1.000       1.147       3.260       2.369       3.391       5.919
//	             qjs:weak_map_set.js-24       1.000       1.162       4.535       2.751       4.750       8.400
//	                          sqlite-24       1.000       1.147       1.838       1.817       2.996       4.159
//	-----------------------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.050       2.804       2.138       2.708       4.505
//	                                      HostCC_O2   HostCC_O1       QBECC   HostCC_O0        CCGO      GOABI0
//
//
//		goos: linux
//		goarch: arm64
//		pkg: modernc.org/qbecc/lib
//		cpu: ARM Cortex-A76 4-Core Processor
//		HostCC: gcc (Debian 12.2.0-14+deb12u1) 12.2.0
//		ccgo: v4.30.1
//
//	                                arg   HostCC_O2   HostCC_O1        CCGO       QBECC   HostCC_O0
//	-----------------------------------------------------------------------------------------------
//	                       cert:aes.c-4       1.000       0.825       1.117       3.534       2.158
//	                 cert:almabench.c-4       1.000       0.888       3.334       1.512       1.322
//	               cert:binarytrees.c-4       1.000       0.990       1.997       1.158       1.144
//	                    cert:bisect.c-4       1.000       0.939       1.069       1.232       1.273
//	                     cert:chomp.c-4       1.000       1.033       1.201       1.705       1.662
//	                  cert:fannkuch.c-4       1.000       0.907       1.347       1.624       2.927
//	                       cert:fft.c-4       1.000       1.013       1.257       1.102       1.405
//	                     cert:fftsp.c-4       1.000       0.896       2.071       1.440       2.240
//	                      cert:fftw.c-4       1.000       1.219       1.647       2.376       4.365
//	                       cert:fib.c-4       1.000       1.600       2.298       2.888       2.445
//	                    cert:integr.c-4       1.000       1.818       4.204       3.564       4.530
//	               cert:knucleotide.c-4       1.000       0.912       1.589       1.214       1.469
//	                     cert:lists.c-4       1.000       0.942       0.978       1.426       3.442
//	                cert:mandelbrot.c-4       1.000       1.012       1.133       1.202       2.131
//	                     cert:nbody.c-4       1.000       1.226       3.625       1.884       3.540
//	                    cert:nsieve.c-4       1.000       0.985       1.067       1.175       2.016
//	                cert:nsievebits.c-4       1.000       0.974       1.133       1.437       1.982
//	                    cert:perlin.c-4       1.000       1.015       5.698       3.907       3.922
//	                     cert:qsort.c-4       1.000       0.846       1.289       1.550       1.481
//	                      cert:sha1.c-4       1.000       0.611       1.108       2.058       1.501
//	                      cert:sha3.c-4       1.000       1.133       3.420      10.292       6.745
//	                 cert:siphash24.c-4       1.000       1.244       1.637       4.188       6.617
//	                  cert:spectral.c-4       1.000       1.438       1.630       2.845       3.377
//	                     cert:vmach.c-4       1.000       0.811       1.051       1.865       2.937
//	                 qjs:array_for.js-4       1.000       1.172       6.469      12.047       3.491
//	              qjs:array_for_in.js-4       1.000       1.472       6.102       6.175       3.016
//	              qjs:array_for_of.js-4       1.000       0.988       8.140       8.938       4.105
//	    qjs:array_hole_length_decr.js-4       1.000       1.136       5.202       7.188       3.661
//	         qjs:array_length_decr.js-4       1.000       0.960       5.971       7.294       3.091
//	                 qjs:array_pop.js-4       1.000       1.071       6.632       9.401       3.841
//	         qjs:array_prop_create.js-4       1.000       1.006       3.305       8.208       2.866
//	                qjs:array_push.js-4       1.000       1.019       5.501       8.050       3.477
//	                qjs:array_read.js-4       1.000       1.139       6.889      11.405       3.499
//	               qjs:array_slice.js-4       1.000       1.222       6.264       6.189       2.614
//	               qjs:array_write.js-4       1.000       1.167       4.821      10.103       2.903
//	                  qjs:date_now.js-4       1.000       0.913       7.508       7.702       3.184
//	                qjs:date_parse.js-4       1.000       1.004       3.746       3.648       2.187
//	             qjs:empty_do_loop.js-4       1.000       1.285       4.790      13.730       3.106
//	           qjs:empty_down_loop.js-4       1.000       1.111       3.171      10.270       2.716
//	          qjs:empty_down_loop2.js-4       1.000       1.266       5.283      10.672       3.747
//	                qjs:empty_loop.js-4       1.000       1.243       3.089      10.643       2.856
//	               qjs:factorial10.js-4       1.000       0.935       6.093      12.150       3.596
//	               qjs:float_arith.js-4       1.000       1.352       4.663      11.963       3.578
//	       qjs:float_toExponential.js-4       1.000       1.195       3.317       5.093       2.585
//	             qjs:float_toFixed.js-4       1.000       1.197       3.875       5.628       2.917
//	         qjs:float_toPrecision.js-4       1.000       1.174       3.738       6.287       2.886
//	            qjs:float_toString.js-4       1.000       1.136       3.189       5.129       2.976
//	           qjs:float_to_string.js-4       1.000       1.190       2.767       4.125       2.931
//	                 qjs:func_call.js-4       1.000       0.973       4.740      11.675       2.849
//	         qjs:func_closure_call.js-4       1.000       1.045       5.084      11.485       3.046
//	           qjs:global_destruct.js-4       1.000       1.055       6.160       6.767       3.756
//	    qjs:global_destruct_strict.js-4       1.000       1.031       6.171       6.892       3.756
//	          qjs:global_func_call.js-4       1.000       0.914       5.410      11.052       3.629
//	               qjs:global_read.js-4       1.000       1.010       6.881      10.866       5.415
//	              qjs:global_write.js-4       1.000       1.084       5.296       9.524       4.218
//	       qjs:global_write_strict.js-4       1.000       1.212       5.564       9.493       4.179
//	                 qjs:int_arith.js-4       1.000       1.236       4.724      11.705       3.585
//	              qjs:int_toString.js-4       1.000       1.241       5.664       7.318       2.785
//	             qjs:int_to_string.js-4       1.000       1.348       6.351       7.303       3.072
//	            qjs:int_to_string2.js-4       1.000       1.423       4.728       5.344       2.523
//	            qjs:local_destruct.js-4       1.000       1.112       3.940       4.013       2.786
//	                qjs:map_delete.js-4       1.000       1.146       5.081       7.089       3.277
//	            qjs:map_set_bigint.js-4       1.000       1.020       5.868       9.744       3.870
//	               qjs:map_set_int.js-4       1.000       1.042       5.409       8.338       3.372
//	            qjs:map_set_string.js-4       1.000       1.080       4.285       5.952       2.937
//	                  qjs:math_min.js-4       1.000       1.003       5.647      10.579       3.926
//	                qjs:prop_clone.js-4       1.000       1.083       3.484       4.205       3.169
//	               qjs:prop_create.js-4       1.000       1.218       3.776       5.490       3.517
//	               qjs:prop_delete.js-4       1.000       0.992       3.866       4.482       2.822
//	                 qjs:prop_read.js-4       1.000       1.035       7.152      11.714       4.702
//	               qjs:prop_update.js-4       1.000       1.052       7.028       9.425       4.094
//	                qjs:prop_write.js-4       1.000       1.006       5.771       9.667       4.013
//	              qjs:regexp_ascii.js-4       1.000       1.050       3.629       4.205       2.414
//	              qjs:regexp_utf16.js-4       1.000       1.026       3.631       4.106       2.431
//	             qjs:string_build1.js-4       1.000       1.313       3.517       7.924       3.200
//	            qjs:string_build1x.js-4       1.000       1.467       3.824       8.447       3.424
//	             qjs:string_build2.js-4       1.000       1.106       5.294       5.177       2.489
//	            qjs:string_build2c.js-4       1.000       1.178       2.934       6.165       2.588
//	             qjs:string_build3.js-4       1.000       1.246       5.141       5.598       2.633
//	             qjs:string_build4.js-4       1.000       1.034       4.850       5.129       2.421
//	       qjs:string_build_large1.js-4       1.000       1.335       4.365       4.638       2.568
//	       qjs:string_build_large2.js-4       1.000       1.265       4.829       5.151       2.497
//	           qjs:string_to_float.js-4       1.000       1.206       3.073       6.067       3.292
//	             qjs:string_to_int.js-4       1.000       1.043       3.230       5.513       2.368
//	          qjs:typed_array_read.js-4       1.000       1.253       7.733      11.195       3.431
//	         qjs:typed_array_write.js-4       1.000       1.150       4.456       9.041       2.499
//	           qjs:weak_map_delete.js-4       1.000       1.094       4.269       5.497       3.245
//	              qjs:weak_map_set.js-4       1.000       0.983       5.492       7.541       3.289
//	                           sqlite-4       1.000       1.162       2.931       2.105       2.310
//	-----------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.097       3.610       5.131       2.936
//	                                      HostCC_O2   HostCC_O1        CCGO       QBECC   HostCC_O0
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
//  * 2026-01-12: Re-enabled linux/arm64 support.
//  * 2025-10-03: Dropped linux/arm64 support, see [issue #5].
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
