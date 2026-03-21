// Copyright 2023 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command qbecc is a C compiler based on [QBE].
//
// Note: qbecc uses the host C compiler to find system include files and for
// linking executables.
//
// # Performance @ v0.1.15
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
//	                      cert:aes.c-24       1.000       0.856       2.143       2.267       1.151       2.216
//	                cert:almabench.c-24       1.000       0.994       1.250       1.429       2.857       3.590
//	              cert:binarytrees.c-24       1.000       1.070       1.194       1.333       2.488       2.852
//	                   cert:bisect.c-24       1.000       0.999       1.164       1.687       1.083       1.214
//	                    cert:chomp.c-24       1.000       1.078       1.122       1.472       1.046       1.431
//	                 cert:fannkuch.c-24       1.000       0.920       1.066       2.505       1.212       1.038
//	                      cert:fft.c-24       1.000       0.876       1.194       0.517       0.968       1.405
//	                    cert:fftsp.c-24       1.000       0.936       1.028       1.025       1.069       1.550
//	                     cert:fftw.c-24       1.000       1.017       1.353       3.985       1.505       1.458
//	                      cert:fib.c-24       1.000       2.575       3.676       4.424       3.427       4.462
//	                   cert:integr.c-24       1.000       3.364       3.399       3.800       3.510       3.726
//	              cert:knucleotide.c-24       1.000       1.066       1.125       1.384       1.455       1.524
//	                    cert:lists.c-24       1.000       1.038       1.038       1.951       0.964       0.990
//	               cert:mandelbrot.c-24       1.000       1.075       1.381       2.711       1.104       1.406
//	                    cert:nbody.c-24       1.000       1.322       1.593       3.325       3.561       4.333
//	                   cert:nsieve.c-24       1.000       0.787       1.049       1.815       0.864       1.171
//	               cert:nsievebits.c-24       1.000       1.076       1.385       3.150       1.248       1.425
//	                   cert:perlin.c-24       1.000       1.086       1.860       2.552       3.142       6.074
//	                    cert:qsort.c-24       1.000       1.012       1.373       1.767       1.521       2.089
//	                     cert:sha1.c-24       1.000       0.683       0.900       1.705       0.967       1.150
//	                     cert:sha3.c-24       1.000       1.060       2.087       5.921       2.408       2.313
//	                cert:siphash24.c-24       1.000       1.396       2.480       4.067       1.577       2.614
//	                 cert:spectral.c-24       1.000       2.178       4.694       2.930       2.213       4.797
//	                    cert:vmach.c-24       1.000       1.108       1.400       1.646       1.208       1.641
//	                qjs:array_for.js-24       1.000       0.863       5.548       2.164       2.875       5.218
//	             qjs:array_for_in.js-24       1.000       1.423       4.970       2.712       4.530       7.551
//	             qjs:array_for_of.js-24       1.000       1.190       7.021       3.075       6.021      10.906
//	   qjs:array_hole_length_decr.js-24       1.000       1.103       5.350       2.482       4.299       7.297
//	        qjs:array_length_decr.js-24       1.000       1.015       5.713       2.391       4.493       7.728
//	                qjs:array_pop.js-24       1.000       0.988       6.842       2.591       4.724       8.313
//	        qjs:array_prop_create.js-24       1.000       0.812       4.926       1.764       2.643       5.184
//	               qjs:array_push.js-24       1.000       1.274       7.650       2.685       5.067       8.630
//	               qjs:array_read.js-24       1.000       0.705       3.967       1.775       2.972       4.069
//	              qjs:array_slice.js-24       1.000       1.127       5.738       3.312       6.272       9.870
//	              qjs:array_write.js-24       1.000       0.743       4.369       2.089       2.969       5.032
//	                 qjs:date_now.js-24       1.000       0.866       6.307       1.950       8.073      11.278
//	               qjs:date_parse.js-24       1.000       1.104       3.026       1.989       3.380       4.764
//	            qjs:empty_do_loop.js-24       1.000       0.459       3.473       0.929       1.777       2.874
//	          qjs:empty_down_loop.js-24       1.000       0.457       3.482       0.805       1.379       2.547
//	         qjs:empty_down_loop2.js-24       1.000       0.907       4.882       1.713       3.166       6.626
//	               qjs:empty_loop.js-24       1.000       0.652       4.530       1.192       1.748       3.412
//	              qjs:factorial10.js-24       1.000       0.729       5.931       1.479       2.756       5.485
//	              qjs:float_arith.js-24       1.000       1.003       5.507       1.621       2.545       4.467
//	      qjs:float_toExponential.js-24       1.000       1.190       4.572       2.316       2.811       5.535
//	            qjs:float_toFixed.js-24       1.000       1.204       4.856       2.538       2.950       6.198
//	        qjs:float_toPrecision.js-24       1.000       1.143       4.432       2.229       2.682       5.206
//	           qjs:float_toString.js-24       1.000       1.154       3.713       2.173       2.060       3.991
//	          qjs:float_to_string.js-24       1.000       1.179       3.365       2.177       1.995       3.645
//	                qjs:func_call.js-24       1.000       0.893       6.672       1.594       2.665       6.178
//	        qjs:func_closure_call.js-24       1.000       0.938       8.581       2.051       3.261       8.113
//	          qjs:global_destruct.js-24       1.000       1.402       5.895       3.419       5.297       8.883
//	   qjs:global_destruct_strict.js-24       1.000       1.459       5.997       3.417       5.329       8.928
//	         qjs:global_func_call.js-24       1.000       0.928       7.400       2.084       3.604       7.213
//	              qjs:global_read.js-24       1.000       1.232       6.652       3.197       4.606       7.590
//	             qjs:global_write.js-24       1.000       1.028       5.335       2.558       3.866       6.807
//	      qjs:global_write_strict.js-24       1.000       1.041       5.359       2.606       3.919       6.872
//	                qjs:int_arith.js-24       1.000       0.614       3.817       1.089       1.626       3.161
//	             qjs:int_toString.js-24       1.000       1.382       5.578       2.347       3.787       7.879
//	            qjs:int_to_string.js-24       1.000       1.292       5.588       2.182       3.539       7.401
//	           qjs:int_to_string2.js-24       1.000       1.397       4.010       2.244       3.471       6.628
//	           qjs:local_destruct.js-24       1.000       1.344       4.043       2.736       3.412       6.279
//	               qjs:map_delete.js-24       1.000       1.236       6.100       2.551       4.009       7.661
//	           qjs:map_set_bigint.js-24       1.000       1.172       8.017       2.953       4.802       9.826
//	              qjs:map_set_int.js-24       1.000       1.177       6.749       2.475       3.870       8.159
//	           qjs:map_set_string.js-24       1.000       1.298       6.171       2.574       3.859       7.765
//	                 qjs:math_min.js-24       1.000       0.826       7.309       2.257       3.475       7.633
//	               qjs:prop_clone.js-24       1.000       1.218       3.927       2.755       3.140       5.746
//	              qjs:prop_create.js-24       1.000       1.022       3.943       2.262       2.411       4.459
//	              qjs:prop_delete.js-24       1.000       1.206       4.091       2.598       3.052       5.744
//	                qjs:prop_read.js-24       1.000       1.162       6.703       2.843       4.173       6.616
//	              qjs:prop_update.js-24       1.000       1.331       7.705       3.237       5.624       9.892
//	               qjs:prop_write.js-24       1.000       0.718       5.572       2.791       3.967       6.133
//	             qjs:regexp_ascii.js-24       1.000       1.152       3.512       2.260       2.628       4.818
//	             qjs:regexp_utf16.js-24       1.000       1.184       3.718       2.377       2.797       5.033
//	            qjs:string_build1.js-24       1.000       1.208       4.791       1.763       2.509       4.865
//	           qjs:string_build1x.js-24       1.000       1.225       4.806       1.761       2.524       4.830
//	            qjs:string_build2.js-24       1.000       1.196       4.429       2.030       3.782       7.094
//	           qjs:string_build2c.js-24       1.000       1.243       4.429       1.746       2.203       4.378
//	            qjs:string_build3.js-24       1.000       1.318       4.229       2.031       3.660       6.829
//	            qjs:string_build4.js-24       1.000       1.247       4.280       1.999       3.791       7.119
//	      qjs:string_build_large1.js-24       1.000       1.414       4.089       2.128       3.295       6.064
//	      qjs:string_build_large2.js-24       1.000       1.350       4.363       2.219       3.871       7.073
//	          qjs:string_to_float.js-24       1.000       1.000       4.346       2.130       2.283       4.186
//	            qjs:string_to_int.js-24       1.000       1.123       4.925       2.155       2.898       5.559
//	         qjs:typed_array_read.js-24       1.000       0.629       4.160       1.582       3.050       4.324
//	        qjs:typed_array_write.js-24       1.000       0.773       4.449       1.785       2.928       4.847
//	          qjs:weak_map_delete.js-24       1.000       1.142       4.463       2.313       3.314       5.947
//	             qjs:weak_map_set.js-24       1.000       1.279       6.702       2.912       4.824       9.100
//	                          sqlite-24       1.000       1.155       1.816       1.886       3.136       4.374
//	-----------------------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.072       3.618       2.168       2.722       4.511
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
//	                       cert:aes.c-4       1.000       0.918       1.183       3.947       2.320
//	                 cert:almabench.c-4       1.000       0.967       3.472       1.481       1.361
//	               cert:binarytrees.c-4       1.000       1.073       1.960       1.260       1.157
//	                    cert:bisect.c-4       1.000       0.958       1.051       1.191       1.266
//	                     cert:chomp.c-4       1.000       1.043       1.148       1.671       1.622
//	                  cert:fannkuch.c-4       1.000       0.929       1.316       1.672       2.974
//	                       cert:fft.c-4       1.000       1.043       1.367       1.089       1.381
//	                     cert:fftsp.c-4       1.000       0.919       2.025       1.433       2.175
//	                      cert:fftw.c-4       1.000       1.214       1.576       2.326       4.173
//	                       cert:fib.c-4       1.000       1.852       2.405       2.890       2.641
//	                    cert:integr.c-4       1.000       1.985       4.509       3.750       4.693
//	               cert:knucleotide.c-4       1.000       0.963       1.474       1.274       1.479
//	                     cert:lists.c-4       1.000       0.969       0.973       1.443       3.537
//	                cert:mandelbrot.c-4       1.000       1.073       1.105       1.282       2.195
//	                     cert:nbody.c-4       1.000       1.324       3.559       1.924       3.578
//	                    cert:nsieve.c-4       1.000       0.968       1.087       1.131       1.863
//	                cert:nsievebits.c-4       1.000       0.962       1.157       1.501       1.961
//	                    cert:perlin.c-4       1.000       1.033       5.423       3.931       3.801
//	                     cert:qsort.c-4       1.000       0.936       1.313       1.529       1.532
//	                      cert:sha1.c-4       1.000       0.660       1.177       2.093       1.572
//	                      cert:sha3.c-4       1.000       1.133       3.242       6.812       6.504
//	                 cert:siphash24.c-4       1.000       1.237       1.570       4.135       6.423
//	                  cert:spectral.c-4       1.000       1.352       1.544       2.826       2.979
//	                     cert:vmach.c-4       1.000       0.852       1.020       1.939       2.945
//	                 qjs:array_for.js-4       1.000       1.404       6.516      12.591       3.548
//	              qjs:array_for_in.js-4       1.000       1.422       6.443       7.411       3.084
//	              qjs:array_for_of.js-4       1.000       1.124       8.550      10.597       4.283
//	    qjs:array_hole_length_decr.js-4       1.000       1.168       5.522       8.416       3.691
//	         qjs:array_length_decr.js-4       1.000       1.268       6.741      10.679       3.499
//	                 qjs:array_pop.js-4       1.000       1.172       7.006      10.154       3.735
//	         qjs:array_prop_create.js-4       1.000       1.242       3.751       9.883       3.193
//	                qjs:array_push.js-4       1.000       1.129       5.672      10.333       3.764
//	                qjs:array_read.js-4       1.000       1.091       6.809      12.617       3.359
//	               qjs:array_slice.js-4       1.000       1.135       4.792       6.147       2.325
//	               qjs:array_write.js-4       1.000       1.094       4.265      10.233       2.696
//	                  qjs:date_now.js-4       1.000       0.842       6.615       7.738       2.886
//	                qjs:date_parse.js-4       1.000       1.080       3.925       4.284       2.255
//	             qjs:empty_do_loop.js-4       1.000       1.343       4.875      14.016       3.187
//	           qjs:empty_down_loop.js-4       1.000       1.240       3.327      12.235       2.903
//	          qjs:empty_down_loop2.js-4       1.000       1.361       5.947      11.949       3.632
//	                qjs:empty_loop.js-4       1.000       1.425       3.494      13.198       3.237
//	               qjs:factorial10.js-4       1.000       0.859       4.795      11.374       3.293
//	               qjs:float_arith.js-4       1.000       1.555       5.192      14.061       3.580
//	       qjs:float_toExponential.js-4       1.000       1.174       3.406       6.610       2.784
//	             qjs:float_toFixed.js-4       1.000       1.161       3.655       6.685       2.825
//	         qjs:float_toPrecision.js-4       1.000       1.113       3.767       6.685       2.714
//	            qjs:float_toString.js-4       1.000       1.264       3.129       6.617       3.304
//	           qjs:float_to_string.js-4       1.000       1.116       2.528       4.914       2.796
//	                 qjs:func_call.js-4       1.000       0.921       4.636      11.940       2.769
//	         qjs:func_closure_call.js-4       1.000       1.019       5.059      12.108       2.962
//	           qjs:global_destruct.js-4       1.000       1.019       5.968       7.886       3.704
//	    qjs:global_destruct_strict.js-4       1.000       1.200       6.886       9.721       4.352
//	          qjs:global_func_call.js-4       1.000       1.021       6.760      12.003       3.931
//	               qjs:global_read.js-4       1.000       1.008       7.694      12.852       5.253
//	              qjs:global_write.js-4       1.000       1.236       5.677      12.990       4.485
//	       qjs:global_write_strict.js-4       1.000       1.225       6.437      11.368       4.436
//	                 qjs:int_arith.js-4       1.000       1.330       4.763      12.934       3.625
//	              qjs:int_toString.js-4       1.000       1.281       6.009       7.454       2.818
//	             qjs:int_to_string.js-4       1.000       1.325       5.901       8.003       2.927
//	            qjs:int_to_string2.js-4       1.000       1.499       5.106       5.917       2.582
//	            qjs:local_destruct.js-4       1.000       1.174       4.409       5.921       3.160
//	                qjs:map_delete.js-4       1.000       1.212       4.566       7.437       3.213
//	            qjs:map_set_bigint.js-4       1.000       1.184       6.151      10.137       4.002
//	               qjs:map_set_int.js-4       1.000       0.931       4.459       7.517       3.133
//	            qjs:map_set_string.js-4       1.000       1.267       4.781       7.346       3.147
//	                  qjs:math_min.js-4       1.000       1.013       6.245      11.869       4.355
//	                qjs:prop_clone.js-4       1.000       1.162       3.670       5.590       3.254
//	               qjs:prop_create.js-4       1.000       1.321       3.721       6.868       3.431
//	               qjs:prop_delete.js-4       1.000       1.141       3.940       5.865       3.245
//	                 qjs:prop_read.js-4       1.000       0.999       6.969      12.159       4.758
//	               qjs:prop_update.js-4       1.000       0.933       6.214      10.114       3.892
//	                qjs:prop_write.js-4       1.000       0.955       6.478       9.795       4.031
//	              qjs:regexp_ascii.js-4       1.000       1.080       3.685       5.546       2.690
//	              qjs:regexp_utf16.js-4       1.000       1.128       3.413       5.095       2.589
//	             qjs:string_build1.js-4       1.000       1.223       3.691       7.947       3.024
//	            qjs:string_build1x.js-4       1.000       1.461       3.840       9.506       3.483
//	             qjs:string_build2.js-4       1.000       1.241       4.637       5.931       2.734
//	            qjs:string_build2c.js-4       1.000       1.330       2.987       7.006       2.639
//	             qjs:string_build3.js-4       1.000       1.201       4.817       6.016       2.677
//	             qjs:string_build4.js-4       1.000       1.288       5.784       6.272       2.846
//	       qjs:string_build_large1.js-4       1.000       1.341       4.129       5.371       2.469
//	       qjs:string_build_large2.js-4       1.000       1.119       4.760       5.081       2.356
//	           qjs:string_to_float.js-4       1.000       1.235       2.662       6.772       3.249
//	             qjs:string_to_int.js-4       1.000       1.317       3.277       7.030       2.806
//	          qjs:typed_array_read.js-4       1.000       1.163       7.402      12.008       3.550
//	         qjs:typed_array_write.js-4       1.000       1.103       4.742      10.207       2.596
//	           qjs:weak_map_delete.js-4       1.000       1.044       3.991       6.392       3.111
//	              qjs:weak_map_set.js-4       1.000       1.055       5.480       8.601       3.480
//	                           sqlite-4       1.000       1.144       2.507       2.016       2.204
//	-----------------------------------------------------------------------------------------------
//	                            geomean       1.000       1.141       3.623       5.644       2.978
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
