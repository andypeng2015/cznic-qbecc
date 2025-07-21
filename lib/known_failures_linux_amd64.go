// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

var blacklist = map[string]struct{}{
	// ---------------------------------------------- "CompCert-3.6/test/c"

	// GO EXEC FAIL

	"qsort.c": {}, //TODO rework func ptrs

	// ------------------------------------------ "tcc-0.9.27/tests/tests2"

	// C COMPILE FAIL

	// Wont'fix: unsupported type
	"78_vla_label.c":    {},
	"79_vla_continue.c": {},
	"80_flexarray.c":    {},
	"90_struct-init.c":  {},

	// C EQUAL FAIL

	"92_enum_bitfield.c": {}, // Won't fix: Depends on GCC-specific unsigned enums

	// -------------------- "gcc-9.1.0/gcc/testsuite/gcc.c-torture/execute"

	// C COMPILE FAIL

	// Wont'fix: assembler statements not supported
	"20001009-2.c":              {},
	"20030222-1.c":              {},
	"20050203-1.c":              {},
	"20061031-1.c":              {},
	"20071211-1.c":              {},
	"20071220-1.c":              {},
	"20071220-2.c":              {},
	"20080122-1.c":              {},
	"85_asm-outside-function.c": {},
	"960312-1.c":                {},
	"98_al_ax_extend.c":         {},
	"990130-1.c":                {},
	"990413-2.c":                {},
	"bitfld-5.c":                {},
	"pr38533.c":                 {},
	"pr40022.c":                 {},
	"pr40657.c":                 {},
	"pr41239.c":                 {},
	"pr43385.c":                 {},
	"pr43560.c":                 {},
	"pr44852.c":                 {},
	"pr45695.c":                 {},
	"pr46309.c":                 {},
	"pr47925.c":                 {},
	"pr49218.c":                 {},
	"pr49279.c":                 {},
	"pr51581-1.c":               {},
	"pr51581-2.c":               {},
	"pr51933.c":                 {},
	"pr52286.c":                 {},
	"pr56205.c":                 {},
	"pr56866.c":                 {},
	"pr56982.c":                 {},
	"pr57344-1.c":               {},
	"pr57344-2.c":               {},
	"pr57344-3.c":               {},
	"pr57344-4.c":               {},
	"pr58277-1.c":               {},
	"pr58419.c":                 {},
	"pr63641.c":                 {},
	"pr65053-1.c":               {},
	"pr65053-2.c":               {},
	"pr65648.c":                 {},
	"pr65956.c":                 {},
	"pr68328.c":                 {},
	"pr69320-2.c":               {},
	"pr69691.c":                 {},
	"pr78438.c":                 {},
	"pr78726.c":                 {},
	"pr79354.c":                 {},
	"pr79737-2.c":               {},
	"pr80421.c":                 {},
	"pr81588.c":                 {},
	"pr82954.c":                 {},
	"pr84478.c":                 {},
	"pr84524.c":                 {},
	"pr85156.c":                 {},
	"pr85756.c":                 {},
	"pr88904.c":                 {},
	"stkalign.c":                {},

	// Wont'fix: assembler not supported
	"pr51447.c": {},

	// Wont'fix: unsupported type
	"20010209-1.c":                 {},
	"20010904-1.c":                 {},
	"20010904-2.c":                 {},
	"20010924-1.c":                 {},
	"20020412-1.c":                 {},
	"20030109-1.c":                 {},
	"20040308-1.c":                 {},
	"20040411-1.c":                 {},
	"20040423-1.c":                 {},
	"20040811-1.c":                 {},
	"20041218-2.c":                 {},
	"20050613-1.c":                 {},
	"20070919-1.c":                 {},
	"920721-2.c":                   {},
	"920929-1.c":                   {},
	"921017-1.c":                   {},
	"align-3.c":                    {},
	"align-nest.c":                 {},
	"builtin-types-compatible-p.c": {},
	"pr22061-1.c":                  {},
	"pr22061-4.c":                  {},
	"pr28865.c":                    {},
	"pr33382.c":                    {},
	"pr41935.c":                    {},
	"pr43220.c":                    {},
	"pr65369.c":                    {},
	"pr79286.c":                    {},
	"pr82210.c":                    {},
	"vla-dealloc-1.c":              {},

	// Wont'fix: nested functions not supported
	"20000822-1.c":   {},
	"20010605-1.c":   {},
	"20030501-1.c":   {},
	"20040520-1.c":   {},
	"20061220-1.c":   {},
	"20090219-1.c":   {},
	"920612-2.c":     {},
	"921215-1.c":     {},
	"931002-1.c":     {},
	"nest-align-1.c": {},
	"nest-stdar-1.c": {},
	"nestfunc-1.c":   {},
	"nestfunc-3.c":   {},
	"nestfunc-2.c":   {},
	"nestfunc-7.c":   {},
	"pr22061-3.c":    {},

	// Wont'fix: taking address of a label not supported
	"920302-1.c":    {},
	"920501-5.c":    {},
	"990208-1.c":    {},
	"comp-goto-1.c": {},
	"pr70460.c":     {},
	"pr71494.c":     {},

	// Wont'fix: indirect goto statements not supported
	"20040302-1.c": {},
	"20041214-1.c": {},
	"920501-3.c":   {},
	"920501-4.c":   {},

	// Wont'fix: arguments ... do not match signature ... (missing prototype?)
	"20010122-1.c":       {},
	"20030323-1.c":       {},
	"20030330-1.c":       {},
	"20030811-1.c":       {},
	"920501-1.c":         {},
	"921202-1.c":         {},
	"921208-2.c":         {},
	"builtin-constant.c": {},
	"frame-address.c":    {},
	"pr17377.c":          {},
	"pr19449.c":          {},
	"pr64006.c":          {},
	"pr67037.c":          {},
	"pr68381.c":          {},
	"pr71554.c":          {},
	"pr84169.c":          {},
	"pr85095.c":          {},
	"pr89434.c":          {},
	"81_types.c":         {},

	// Wont'fix: label declarations not supported
	"920415-1.c":    {},
	"920428-2.c":    {},
	"920501-7.c":    {},
	"920721-4.c":    {},
	"930406-1.c":    {},
	"980526-1.c":    {},
	"comp-goto-2.c": {},
	"nestfunc-5.c":  {},
	"nestfunc-6.c":  {},
	"pr24135.c":     {},

	// C EXEC FAIL

	"20000914-1.c": {}, // Won't fix: Depends on GCC-specific unsigned enums
	"20021127-1.c": {}, // Won't fix: linker specific resolution order
	"20031003-1.c": {}, // Won't fix: platform specific floating point handling
	"20090113-2.c": {}, // Won't fix: https://g.co/gemini/share/bcd5c858c626
	"970217-1.c":   {}, // Won't fix: unsupported type
	"pr32244-1.c":  {}, // Won't fix: https://g.co/gemini/share/46d2317fe36d
	"pr34971.c":    {}, // Won't fix: https://g.co/gemini/share/46d2317fe36d
	"pr77767.c":    {}, // Won't fix: unsupported type

	// GO EXEC FAIL

	"20101011-1.c": {}, // Won't fix: unsupported signal handling
	"va-arg-14.c":  {}, // Won't fix: artificially complex variadics, not seen in the wild

	"conversion.c": {}, //TODO dtoui fails
	"pr34456.c":    {}, //TODO rework func ptrs


	"pr20100-1.c": {}, //TODO regression

	// ====================================================================

	// "tcc-0.9.27/tests/tests2",

	// "gcc-9.1.0/gcc/testsuite/gcc.c-torture/execute",
}
