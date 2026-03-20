// Copyright 2023 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command qbecc is a C compiler based on [QBE].
//
// Note: qbecc uses the host C compiler to find system include files and for
// linking executables.
//
// # Performance @ v0.1.14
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
//	                      cert:aes.c-24       1.000       0.842       2.166       2.271       1.104       2.209
//	                cert:almabench.c-24       1.000       1.000       1.266       1.434       2.753       3.818
//	              cert:binarytrees.c-24       1.000       1.077       1.216       1.341       2.428       2.887
//	                   cert:bisect.c-24       1.000       0.985       1.164       1.651       1.037       1.200
//	                    cert:chomp.c-24       1.000       1.064       1.147       1.464       1.035       1.445
//	                 cert:fannkuch.c-24       1.000       0.903       1.064       2.456       1.162       1.027
//	                      cert:fft.c-24       1.000       0.885       1.170       0.496       1.183       1.562
//	                    cert:fftsp.c-24       1.000       0.928       1.029       1.009       1.036       1.554
//	                     cert:fftw.c-24       1.000       1.010       1.381       3.931       1.439       1.451
//	                      cert:fib.c-24       1.000       2.521       3.611       4.349       3.259       4.377
//	                   cert:integr.c-24       1.000       3.364       3.360       3.758       3.469       3.689
//	              cert:knucleotide.c-24       1.000       1.021       1.086       1.343       1.406       1.447
//	                    cert:lists.c-24       1.000       0.978       0.990       2.282       0.929       0.941
//	               cert:mandelbrot.c-24       1.000       1.059       1.373       2.664       1.076       1.382
//	                    cert:nbody.c-24       1.000       1.282       1.559       3.220       3.448       4.206
//	                   cert:nsieve.c-24       1.000       0.696       0.980       1.874       0.736       1.051
//	               cert:nsievebits.c-24       1.000       1.053       1.337       3.090       1.208       1.357
//	                   cert:perlin.c-24       1.000       1.064       1.830       2.473       3.069       5.836
//	                    cert:qsort.c-24       1.000       0.980       1.331       1.706       1.480       1.990
//	                     cert:sha1.c-24       1.000       0.675       0.881       1.666       0.939       1.096
//	                     cert:sha3.c-24       1.000       1.092      12.073       5.911       2.410      12.127
//	                cert:siphash24.c-24       1.000       1.428       2.494       4.074       1.576       2.559
//	                 cert:spectral.c-24       1.000       2.193       4.676       2.911       2.184       4.681
//	                    cert:vmach.c-24       1.000       1.128       1.415       1.627       1.188       1.601
//	                qjs:array_for.js-24       1.000       0.867       5.790       1.846       2.903       5.258
//	             qjs:array_for_in.js-24       1.000       1.296       5.142       2.763       4.564       7.529
//	             qjs:array_for_of.js-24       1.000       1.163       6.969       3.011       5.994      10.374
//	   qjs:array_hole_length_decr.js-24       1.000       1.102       5.312       2.530       4.233       7.304
//	        qjs:array_length_decr.js-24       1.000       0.977       5.638       2.369       4.448       7.815
//	                qjs:array_pop.js-24       1.000       1.014       6.933       2.650       4.697       8.403
//	        qjs:array_prop_create.js-24       1.000       0.876       4.964       1.766       2.657       5.789
//	               qjs:array_push.js-24       1.000       1.272       7.832       2.790       4.649       8.686
//	               qjs:array_read.js-24       1.000       0.713       4.036       1.769       2.902       4.063
//	              qjs:array_slice.js-24       1.000       1.113       5.576       3.262       6.068       9.789
//	              qjs:array_write.js-24       1.000       0.783       4.412       2.092       2.902       5.118
//	                 qjs:date_now.js-24       1.000       0.874       6.492       1.888       7.786      11.365
//	               qjs:date_parse.js-24       1.000       1.085       3.207       1.971       3.223       4.696
//	            qjs:empty_do_loop.js-24       1.000       0.468       3.512       0.934       1.640       2.788
//	          qjs:empty_down_loop.js-24       1.000       0.457       3.509       0.814       1.262       2.553
//	         qjs:empty_down_loop2.js-24       1.000       0.876       4.878       1.694       3.051       6.441
//	               qjs:empty_loop.js-24       1.000       0.735       4.526       1.184       1.522       3.372
//	              qjs:factorial10.js-24       1.000       0.710       5.734       1.452       2.646       5.409
//	              qjs:float_arith.js-24       1.000       0.980       5.423       1.640       2.484       4.381
//	      qjs:float_toExponential.js-24       1.000       1.146       4.791       2.318       2.776       5.513
//	            qjs:float_toFixed.js-24       1.000       1.160       4.937       2.531       3.001       6.254
//	        qjs:float_toPrecision.js-24       1.000       1.097       4.589       2.221       2.667       5.231
//	           qjs:float_toString.js-24       1.000       1.107       3.966       2.127       2.064       3.933
//	          qjs:float_to_string.js-24       1.000       1.167       3.374       2.109       1.987       3.657
//	                qjs:func_call.js-24       1.000       0.888       6.648       1.570       2.657       6.118
//	        qjs:func_closure_call.js-24       1.000       0.938       8.560       2.032       3.302       7.985
//	          qjs:global_destruct.js-24       1.000       1.321       5.764       3.263       5.190       8.493
//	   qjs:global_destruct_strict.js-24       1.000       1.278       5.723       3.293       5.069       8.559
//	         qjs:global_func_call.js-24       1.000       0.908       7.341       2.049       3.591       7.100
//	              qjs:global_read.js-24       1.000       1.183       6.464       3.096       4.436       7.631
//	             qjs:global_write.js-24       1.000       1.008       5.250       2.536       3.776       6.832
//	      qjs:global_write_strict.js-24       1.000       0.998       5.228       2.509       3.796       6.674
//	                qjs:int_arith.js-24       1.000       0.550       3.817       1.052       1.600       3.037
//	             qjs:int_toString.js-24       1.000       1.224       5.621       2.224       3.648       7.503
//	            qjs:int_to_string.js-24       1.000       1.128       5.605       2.070       3.371       7.173
//	           qjs:int_to_string2.js-24       1.000       1.298       3.828       2.148       3.376       6.439
//	           qjs:local_destruct.js-24       1.000       1.073       3.698       2.464       3.053       5.524
//	               qjs:map_delete.js-24       1.000       1.097       5.856       2.477       3.769       7.293
//	           qjs:map_set_bigint.js-24       1.000       1.064       7.885       2.866       4.704       9.694
//	              qjs:map_set_int.js-24       1.000       1.014       6.563       2.389       3.774       7.992
//	           qjs:map_set_string.js-24       1.000       1.183       6.169       2.526       3.800       7.593
//	                 qjs:math_min.js-24       1.000       0.818       7.335       2.209       3.594       7.254
//	               qjs:prop_clone.js-24       1.000       1.255       4.034       2.838       3.216       5.829
//	              qjs:prop_create.js-24       1.000       1.043       3.967       2.301       2.430       4.511
//	              qjs:prop_delete.js-24       1.000       1.177       4.045       2.624       3.030       5.725
//	                qjs:prop_read.js-24       1.000       1.135       6.445       2.774       4.027       6.588
//	              qjs:prop_update.js-24       1.000       1.300       7.422       3.145       5.526       9.415
//	               qjs:prop_write.js-24       1.000       0.694       5.220       2.696       3.848       5.876
//	             qjs:regexp_ascii.js-24       1.000       1.159       3.523       2.312       2.682       4.800
//	             qjs:regexp_utf16.js-24       1.000       1.181       3.748       2.421       2.818       4.976
//	            qjs:string_build1.js-24       1.000       1.185       4.537       1.727       2.475       4.866
//	           qjs:string_build1x.js-24       1.000       1.018       4.538       1.733       2.472       4.771
//	            qjs:string_build2.js-24       1.000       1.142       4.322       2.010       3.704       6.837
//	           qjs:string_build2c.js-24       1.000       1.162       4.223       1.683       2.135       4.155
//	            qjs:string_build3.js-24       1.000       1.174       4.133       1.993       3.623       6.513
//	            qjs:string_build4.js-24       1.000       1.149       4.257       1.981       3.750       6.793
//	      qjs:string_build_large1.js-24       1.000       1.243       4.090       2.134       3.252       5.835
//	      qjs:string_build_large2.js-24       1.000       1.223       4.246       2.175       3.814       6.610
//	          qjs:string_to_float.js-24       1.000       1.063       4.620       2.201       2.406       4.157
//	            qjs:string_to_int.js-24       1.000       1.101       4.989       2.092       2.873       5.315
//	         qjs:typed_array_read.js-24       1.000       0.627       4.191       1.513       3.021       4.137
//	        qjs:typed_array_write.js-24       1.000       0.797       4.433       1.755       2.900       4.763
//	          qjs:weak_map_delete.js-24       1.000       1.133       4.666       2.326       3.307       5.860
//	             qjs:weak_map_set.js-24       1.000       1.208       6.713       2.818       4.801       8.795
//	                          sqlite-24       1.000       1.131       1.836       1.816       3.083       4.143
//	-----------------------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.040       3.670       2.138       2.665       4.515
//	                                      HostCC_O2   HostCC_O1       QBECC   HostCC_O0        CCGO      GOABI0
//
//
//		goos: linux
//		goarch: arm64
//		pkg: modernc.org/qbecc/lib
//		cpu: ARM Cortex-A76 4-Core Processor
//		HostCC: gcc (Debian 12.2.0-14+deb12u1) 12.2.0
//		ccgo: v4.32.1
//
//	                                arg   HostCC_O2   HostCC_O1        CCGO       QBECC   HostCC_O0
//	-----------------------------------------------------------------------------------------------
//	                       cert:aes.c-4       1.000       0.899       1.175       3.755       2.374
//	                 cert:almabench.c-4       1.000       0.943       3.770       1.502       1.409
//	               cert:binarytrees.c-4       1.000       1.017       2.000       1.271       1.222
//	                    cert:bisect.c-4       1.000       0.947       1.062       1.193       1.291
//	                     cert:chomp.c-4       1.000       1.028       1.176       1.679       1.691
//	                  cert:fannkuch.c-4       1.000       0.908       1.327       1.686       3.051
//	                       cert:fft.c-4       1.000       1.008       1.274       1.087       1.415
//	                     cert:fftsp.c-4       1.000       0.923       2.006       1.391       2.323
//	                      cert:fftw.c-4       1.000       1.264       1.705       2.450       4.560
//	                       cert:fib.c-4       1.000       1.735       2.396       2.935       2.633
//	                    cert:integr.c-4       1.000       1.896       4.548       3.682       4.775
//	               cert:knucleotide.c-4       1.000       0.940       1.546       1.260       1.524
//	                     cert:lists.c-4       1.000       0.938       0.978       1.410       3.584
//	                cert:mandelbrot.c-4       1.000       1.099       1.240       1.297       2.308
//	                     cert:nbody.c-4       1.000       1.238       3.576       1.911       3.602
//	                    cert:nsieve.c-4       1.000       0.984       1.060       1.143       2.035
//	                cert:nsievebits.c-4       1.000       0.952       1.116       1.432       2.008
//	                    cert:perlin.c-4       1.000       1.007       5.697       4.048       3.948
//	                     cert:qsort.c-4       1.000       0.920       1.357       1.509       1.597
//	                      cert:sha1.c-4       1.000       0.644       1.152       2.179       1.599
//	                      cert:sha3.c-4       1.000       1.125       3.386      10.503       6.804
//	                 cert:siphash24.c-4       1.000       1.215       1.610       3.959       6.683
//	                  cert:spectral.c-4       1.000       1.344       1.640       2.649       3.092
//	                     cert:vmach.c-4       1.000       0.799       0.987       1.934       2.951
//	                 qjs:array_for.js-4       1.000       1.067       5.482      11.217       3.133
//	              qjs:array_for_in.js-4       1.000       1.249       5.595       6.720       2.844
//	              qjs:array_for_of.js-4       1.000       0.960       7.464      10.881       3.982
//	    qjs:array_hole_length_decr.js-4       1.000       0.962       4.961       7.475       3.872
//	         qjs:array_length_decr.js-4       1.000       1.002       6.343       8.623       3.256
//	                 qjs:array_pop.js-4       1.000       1.093       7.229      11.595       4.051
//	         qjs:array_prop_create.js-4       1.000       1.185       4.288      10.299       3.396
//	                qjs:array_push.js-4       1.000       1.024       6.046      10.114       4.054
//	                qjs:array_read.js-4       1.000       1.081       6.912      11.990       3.474
//	               qjs:array_slice.js-4       1.000       1.114       5.411       7.083       2.607
//	               qjs:array_write.js-4       1.000       1.071       4.970       9.884       2.959
//	                  qjs:date_now.js-4       1.000       0.947       6.874       8.378       3.191
//	                qjs:date_parse.js-4       1.000       1.016       3.651       4.053       2.232
//	             qjs:empty_do_loop.js-4       1.000       1.333       5.023      14.073       3.243
//	           qjs:empty_down_loop.js-4       1.000       1.361       3.781      14.672       3.152
//	          qjs:empty_down_loop2.js-4       1.000       1.116       5.384      11.543       3.389
//	                qjs:empty_loop.js-4       1.000       1.213       3.629      12.884       2.937
//	               qjs:factorial10.js-4       1.000       0.910       5.493      11.418       3.522
//	               qjs:float_arith.js-4       1.000       1.342       4.888      14.729       3.540
//	       qjs:float_toExponential.js-4       1.000       1.259       3.721       6.659       3.022
//	             qjs:float_toFixed.js-4       1.000       1.215       3.870       7.565       2.978
//	         qjs:float_toPrecision.js-4       1.000       1.184       3.827       6.692       2.975
//	            qjs:float_toString.js-4       1.000       1.234       3.225       6.261       3.373
//	           qjs:float_to_string.js-4       1.000       1.244       2.905       5.322       3.191
//	                 qjs:func_call.js-4       1.000       0.965       4.493      11.020       2.784
//	         qjs:func_closure_call.js-4       1.000       1.097       5.369      12.504       3.937
//	           qjs:global_destruct.js-4       1.000       1.150       6.658       8.946       4.313
//	    qjs:global_destruct_strict.js-4       1.000       1.266       6.696       9.438       4.396
//	          qjs:global_func_call.js-4       1.000       1.082       6.455      12.600       4.092
//	               qjs:global_read.js-4       1.000       0.916       6.664      11.425       5.226
//	              qjs:global_write.js-4       1.000       1.353       6.555      12.673       4.933
//	       qjs:global_write_strict.js-4       1.000       1.246       6.635      12.564       4.873
//	                 qjs:int_arith.js-4       1.000       1.101       4.195      11.502       3.273
//	              qjs:int_toString.js-4       1.000       1.214       5.827       6.955       2.624
//	             qjs:int_to_string.js-4       1.000       1.348       5.851       9.291       3.126
//	            qjs:int_to_string2.js-4       1.000       1.227       4.780       5.135       2.251
//	            qjs:local_destruct.js-4       1.000       1.049       4.057       5.272       2.949
//	                qjs:map_delete.js-4       1.000       1.151       4.778       7.161       3.137
//	            qjs:map_set_bigint.js-4       1.000       1.139       6.132      10.197       4.012
//	               qjs:map_set_int.js-4       1.000       0.923       4.669       8.495       3.025
//	            qjs:map_set_string.js-4       1.000       1.002       4.488       6.627       2.852
//	                  qjs:math_min.js-4       1.000       0.883       5.637      10.688       4.032
//	                qjs:prop_clone.js-4       1.000       1.039       3.267       4.780       2.968
//	               qjs:prop_create.js-4       1.000       1.179       4.231       6.621       3.481
//	               qjs:prop_delete.js-4       1.000       1.007       3.829       5.387       2.933
//	                 qjs:prop_read.js-4       1.000       1.189       7.130      12.807       4.840
//	               qjs:prop_update.js-4       1.000       1.088       7.209      10.797       4.355
//	                qjs:prop_write.js-4       1.000       1.026       6.270      11.530       3.891
//	              qjs:regexp_ascii.js-4       1.000       1.074       3.719       5.232       2.583
//	              qjs:regexp_utf16.js-4       1.000       1.096       4.192       5.446       2.690
//	             qjs:string_build1.js-4       1.000       1.341       3.862       8.131       3.539
//	            qjs:string_build1x.js-4       1.000       1.346       3.593       8.915       3.314
//	             qjs:string_build2.js-4       1.000       1.168       5.388       6.185       2.790
//	            qjs:string_build2c.js-4       1.000       1.326       3.421       7.857       2.954
//	             qjs:string_build3.js-4       1.000       1.373       5.651       6.117       2.635
//	             qjs:string_build4.js-4       1.000       1.114       5.290       6.097       2.719
//	       qjs:string_build_large1.js-4       1.000       1.141       4.097       4.944       2.354
//	       qjs:string_build_large2.js-4       1.000       1.414       5.144       5.789       2.629
//	           qjs:string_to_float.js-4       1.000       1.262       2.669       7.233       3.178
//	             qjs:string_to_int.js-4       1.000       1.280       3.350       7.932       2.731
//	          qjs:typed_array_read.js-4       1.000       1.106       7.097      11.768       3.412
//	         qjs:typed_array_write.js-4       1.000       1.240       4.533      10.732       2.598
//	           qjs:weak_map_delete.js-4       1.000       1.177       4.461       6.363       3.122
//	              qjs:weak_map_set.js-4       1.000       1.068       5.346       7.316       3.300
//	                           sqlite-4       1.000       1.056       2.854       2.084       2.209
//	-----------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.112       3.680       5.660       3.032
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
