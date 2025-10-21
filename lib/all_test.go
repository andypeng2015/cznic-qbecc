// Copyright 2025 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package qbecc // import "modernc.org/qbecc/lib"

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"modernc.org/ccgo/v4/lib"
	"modernc.org/ccorpus2"
	"modernc.org/fileutil"
	util "modernc.org/fileutil/ccgo"
	"modernc.org/quickjs"
)

const (
	assets     = "~/src/modernc.org/ccorpus2"
	gccBinTO   = 60 * time.Second
	gccTO      = 40 * time.Second
	goTO       = 4 * gccBinTO
	makeTO     = 10 * time.Minute
	valgrindTO = 10 * gccTO
)

var (
	csmithTestCasesLimit int
	csmithTestTimeLimit  time.Duration
	dbg                  bool
	debugInfo            bool
	disableVet           bool
	dumpSSA              bool
	extendedErrors       bool
	keep                 bool
	re                   *regexp.Regexp
	skipGoABI0           bool
	trcOutput            bool
	valgrind             string
	xtrc                 bool

	enableGoABI0 = map[string]bool{
		"linux/amd64": true,
	}
)

func TestMain(m *testing.M) {
	if gcc == "" {
		panic(todo("host C compiler not found"))
	}

	flag.BoolVar(&dbg, "dbg", false, "")
	flag.BoolVar(&dbgInit, "dbginit", false, "")
	flag.BoolVar(&debugInfo, "g", false, "")
	flag.BoolVar(&disableVet, "disable-vet", false, "")
	flag.BoolVar(&dumpSSA, "dump-ssa", false, "")
	flag.BoolVar(&extendedErrors, "extended-errors", false, "")
	flag.BoolVar(&keep, "keep", false, "")
	flag.BoolVar(&skipGoABI0, "skipgoabi0", !enableGoABI0[target], "")
	flag.BoolVar(&trcOutput, "trco", false, "")
	flag.BoolVar(&xtrc, "trc", false, "")
	flag.DurationVar(&csmithTestTimeLimit, "csmith", 1*time.Hour, "")
	flag.IntVar(&csmithTestCasesLimit, "csmithn", 1000, "")
	oNoValgrind := flag.Bool("no-valgrind", false, "")
	oRE := flag.String("re", "", "")

	flag.Parse()
	if s := *oRE; s != "" {
		re = regexp.MustCompile(s)
	}
	if !*oNoValgrind {
		if s, err := exec.LookPath("valgrind"); err == nil {
			valgrind = s
		}
	}
	rc := m.Run()
	os.Exit(rc)
}

type parallelTest struct {
	sync.Mutex

	errs  []error
	limit chan struct{}
	wg    sync.WaitGroup

	failed   atomic.Int32
	files    atomic.Int32
	gccFails atomic.Int32
	passed   atomic.Int32
	skipped  atomic.Int32
}

func newParalelTest(max int) (r *parallelTest) {
	if max <= 0 {
		max = runtime.GOMAXPROCS(0)
	}
	return &parallelTest{
		limit: make(chan struct{}, max),
	}
}

func (p *parallelTest) exec(run func() error) {
	p.limit <- struct{}{}
	p.wg.Add(1)

	go func() {
		defer func() {
			p.wg.Done()
			<-p.limit
		}()

		p.err(run())
	}()
}

func (p *parallelTest) wait() (errs []error) {
	p.wg.Wait()
	sort.Slice(p.errs, func(i, j int) bool { return p.errs[i].Error() < p.errs[j].Error() })
	return p.errs
}

func (p *parallelTest) err(err error) {
	if err == nil {
		return
	}

	p.Lock()
	p.errs = append(p.errs, err)
	p.Unlock()
}

var notPlanned = map[string]struct{}{
	// ----------------------------------------------------- C COMPILE

	// Assembler.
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
	"pr49390.c":                 {},
	"pr51447.c":                 {},
	"pr51581-1.c":               {},
	"pr51581-2.c":               {},
	"pr51877.c":                 {},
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

	// Unsupported type.
	"0015-calls13.c":               {},
	"20000801-3.c":                 {},
	"20010209-1.c":                 {},
	"20010904-1.c":                 {},
	"20010904-2.c":                 {},
	"20020227-1.c":                 {},
	"20020412-1.c":                 {},
	"20040308-1.c":                 {},
	"20040411-1.c":                 {},
	"20040423-1.c":                 {},
	"20040811-1.c":                 {},
	"20041124-1.c":                 {},
	"20041201-1.c":                 {},
	"20041218-2.c":                 {},
	"20050316-1.c":                 {},
	"20050316-2.c":                 {},
	"20050316-3.c":                 {},
	"20050604-1.c":                 {},
	"20050607-1.c":                 {},
	"20060420-1.c":                 {},
	"20070614-1.c":                 {},
	"20070919-1.c":                 {},
	"20071120-1.c":                 {},
	"20090113-3.c":                 {},
	"78_vla_label.c":               {},
	"79_vla_continue.c":            {},
	"80_flexarray.c":               {},
	"90_struct-init.c":             {},
	"920721-2.c":                   {},
	"920728-1.c":                   {},
	"920929-1.c":                   {},
	"921017-1.c":                   {},
	"960512-1.c":                   {},
	"970217-1.c":                   {},
	"align-3.c":                    {},
	"align-nest.c":                 {},
	"builtin-types-compatible-p.c": {},
	"complex-2.c":                  {},
	"complex-4.c":                  {},
	"complex-5.c":                  {},
	"complex-7.c":                  {},
	"issue117.c":                   {},
	"issue142.c":                   {},
	"long-double-load.c":           {},
	"pr22061-1.c":                  {},
	"pr22061-4.c":                  {},
	"pr23135.c":                    {},
	"pr23324.c":                    {},
	"pr38151.c":                    {},
	"pr41935.c":                    {},
	"pr42248.c":                    {},
	"pr42570.c":                    {},
	"pr43220.c":                    {},
	"pr49644.c":                    {},
	"pr53645-2.c":                  {},
	"pr53645.c":                    {},
	"pr56837.c":                    {},
	"pr60960.c":                    {},
	"pr65369.c":                    {},
	"pr65427.c":                    {},
	"pr70903.c":                    {},
	"pr71626-1.c":                  {},
	"pr77767.c":                    {},
	"pr79286.c":                    {},
	"pr80692.c":                    {},
	"pr82210.c":                    {},
	"pr85169.c":                    {},
	"pr85331.c":                    {},
	"scal-to-vec1.c":               {},
	"scal-to-vec2.c":               {},
	"scal-to-vec3.c":               {},
	"simd-1.c":                     {},
	"simd-2.c":                     {},
	"simd-4.c":                     {},
	"simd-5.c":                     {},
	"simd-6.c":                     {},
	"vla-dealloc-1.c":              {},
	"zero-struct-1.c":              {},
	"zero-struct-2.c":              {},

	// Flexible array member.
	"20010924-1.c": {},
	"20030109-1.c": {},
	"pr28865.c":    {},
	"pr33382.c":    {},

	// Nested functions.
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

	// Taking address of a label.
	"920302-1.c":    {},
	"920501-5.c":    {},
	"990208-1.c":    {},
	"comp-goto-1.c": {},
	"pr70460.c":     {},
	"pr71494.c":     {},

	// Indirect goto statements.
	"20040302-1.c": {},
	"20041214-1.c": {},
	"20071210-1.c": {},
	"920501-3.c":   {},
	"920501-4.c":   {},

	// Arguments ... do not match signature ... (missing prototype?), unsupported builtin.
	"20010122-1.c":       {},
	"20030323-1.c":       {},
	"20030330-1.c":       {},
	"20030811-1.c":       {},
	"20051012-1.c":       {},
	"20080502-1.c":       {},
	"81_types.c":         {},
	"920501-1.c":         {},
	"921202-1.c":         {},
	"921208-2.c":         {},
	"built-in-setjmp.c":  {},
	"builtin-bitops-1.c": {},
	"builtin-constant.c": {},
	"ffs-1.c":            {},
	"ffs-2.c":            {},
	"frame-address.c":    {},
	"pr17377.c":          {},
	"pr19449.c":          {},
	"pr35456.c":          {},
	"pr39228.c":          {},
	"pr47237.c":          {},
	"pr60003.c":          {},
	"pr61725.c":          {},
	"pr64006.c":          {},
	"pr64242.c":          {},
	"pr67037.c":          {},
	"pr68381.c":          {},
	"pr71554.c":          {},
	"pr84169.c":          {},
	"pr85095.c":          {},
	"pr89434.c":          {},

	// Label declarations.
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

	// Unsupported type for va_arg.
	"73_arm64.c":         {},
	"920625-1.c":         {},
	"920908-1.c":         {},
	"931004-10.c":        {},
	"931004-12.c":        {},
	"931004-14.c":        {},
	"931004-2.c":         {},
	"931004-4.c":         {},
	"931004-6.c":         {},
	"931004-8.c":         {},
	"pr44575.c":          {},
	"stdarg-3.c":         {},
	"strct-stdarg-1.c":   {},
	"strct-varg-1.c":     {},
	"va-arg-22.c":        {},
	"va-arg-pack-1.c":    {},
	"vararg-complex-1.c": {},
	"vararg.c":           {},

	// Gcc-specific extension.
	"20010605-2.c": {},
	"20020411-1.c": {},
	"20030910-1.c": {},
	"20050121-1.c": {},
	"complex-1.c":  {},
	"complex-6.c":  {},
	"pr38969.c":    {},

	// __builtin_classify_type.
	"20040709-1.c": {},
	"20040709-2.c": {},

	// /usr/bin/ld fails.
	"930513-1.c": {},
	"pr54937.c":  {},

	// __attribute__ ((alias("..."))).
	"alias-2.c": {},
	"alias-3.c": {},
	"alias-4.c": {},

	// Other.
	"76_dollars_in_identifiers.c": {}, // '$' in identifiers
	"pr34154.c":                   {}, // case ranges not supported

	// -------------------------------------------------------- C EXEC

	"20021127-1.c":     {}, // linker specific resolution order
	"20031003-1.c":     {}, // platform specific floating point handling
	"20090113-2.c":     {}, // https://g.co/gemini/share/bcd5c858c626
	"bitfield-basic.c": {}, // gcc specific (implementation-defined) union layout/size
	"bitfld-3.c":       {}, // gcc-specific bit field arithmetic
	"pr32244-1.c":      {}, // https://g.co/gemini/share/46d2317fe36d
	"pr34971.c":        {}, // https://g.co/gemini/share/46d2317fe36d
	"string-opt-18.c":  {}, // gcc specific optimization of memcpy with overlapping memory areas.

	// ------------------------------------------------------- GO EXEC

	"20101011-1.c":  {}, // unsupported signal handling
	"issue23.c":     {}, // Uses the %Lf format verb but we do not support long double
	"macro-paste.c": {}, // puts particular nonnegative return value is not POSIX-defined.
	"setjmp.c":      {}, // not supported
	"setjmp2.c":     {}, // not supported
	"va-arg-14.c":   {}, // artificially complex variadics, not seen in the wild
	"whitespace.c":  {}, // puts particular non-negative return value is not POSIX-defined.
}

func TestExec(t *testing.T) {
	t.Logf("using C compiler at %s", gcc)
	t.Logf("valgrind: %s", valgrind)
	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		t.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	id := 0
	for _, v := range []string{
		"CompCert-3.6/test/c",
		"ccgo/bug",
		"gcc-9.1.0/gcc/testsuite/gcc.c-torture/execute",
		"github.com/vnmakarov/mir/c-tests/andrewchambers_c",
		"github.com/vnmakarov/mir/c-tests/lacc",
		"github.com/vnmakarov/mir/c-tests/new",
		"tcc-0.9.27/tests/tests2",
	} {
		t.Run(v, func(t *testing.T) {
			testExec(t, &id, destDir, v, re)
		})
	}
}

var (
	bad = []byte("require-effective-target int128")
)

func testExec(t *testing.T, id *int, destDir, suite string, re *regexp.Regexp) {
	srcDir := "assets/" + suite
	files, err := ccorpus2.FS.ReadDir(srcDir)
	if err != nil {
		t.Fatal(err)
	}

	p := newParalelTest(-1)
	for _, v := range files {
		nm := v.Name()
		if filepath.Ext(nm) != ".c" {
			continue
		}

		p.files.Add(1)
		switch {
		case re != nil:
			if !re.MatchString(nm) {
				continue
			}
		default:
			if _, ok := notPlanned[filepath.Base(nm)]; ok {
				p.skipped.Add(1)
				continue
			}

			if _, ok := blacklist[filepath.Base(nm)]; ok {
				p.skipped.Add(1)
				continue
			}
		}

		fsName := srcDir + "/" + nm
		b, err := ccorpus2.FS.ReadFile(fsName)
		if err != nil {
			t.Fatal(err)
		}

		if bytes.Contains(b[:min(len(b), 1000)], bad) {
			p.skipped.Add(1)
			continue
		}

		sid := fmt.Sprintf("%04d", *id)
		(*id)++
		p.exec(func() error {
			fn := filepath.Join(destDir, fmt.Sprintf("main%s.c", sid))
			if err := os.WriteFile(fn, b, 0660); err != nil {
				return fmt.Errorf("%s: %s: %v", sid, nm, err)
			}

			return testExec2(t, p, suite, nm, fn, sid, assets+"/"+fsName)
		})
	}
	for _, v := range p.wait() {
		t.Error(v)
	}
	t.Logf("%s: files=%v gcc fails=%v skipped=%v failed=%v passed=%v",
		suite, p.files.Load(), p.gccFails.Load(), p.skipped.Load(), p.failed.Load(), p.passed.Load())
}

func binPath(s string) string {
	switch goos {
	case "windows":
		return s + ".exe"
	default:
		return "./" + s
	}
}

// These tests use gcc-specific enum signedness
var gccEnums = map[string]struct{}{
	"20030714-1.c":       {},
	"92_enum_bitfield.c": {},
	"20000914-1.c":       {},
}

func testExec2(t *testing.T, p *parallelTest, suite, testNm, fn, sid, fsName string) (err error) {
	if dbg {
		trc("", testNm, fn, fsName)
	}
	gccBin := binPath(fmt.Sprintf("%s.cc.out", fn))
	args := []string{gcc, fn, "-O0", "-g", "-o", gccBin, "-lm"}

	if _, err = shell(gccTO, args[0], args[1:]...); err != nil {
		p.gccFails.Add(1)
		return nil
	}

	gccBinOut, err := shell(gccBinTO, gccBin)
	if err != nil {
		p.gccFails.Add(1)
		return nil
	}

	if trcOutput {
		t.Logf("gcc out:\n%s", gccBinOut)
	}

	if goos == "windows" {
		t.Skip("windows targets not supported")
	}

	if valgrind != "" {
		if _, err := shell(valgrindTO, valgrind,
			"--tool=memcheck",
			"--leak-check=no",
			"--track-origins=yes",
			"--error-exitcode=1",
			"--num-callers=100",
			//"--verbose",
			"--track-fds=yes",
			gccBin,
		); err != nil {
			p.gccFails.Add(1)
			return nil
		}
	}

	qbeccBin := binPath(fmt.Sprintf("%s.out", fn))
	args = []string{
		os.Args[0],
		"-o", qbeccBin,
		"-g",
		"--keep-ssa",
		"--ssa-header", fmt.Sprintf("# %s\n\n", fsName),
		fn,
		"-lm",
	}
	if extendedErrors {
		args = append(args, "--extended-errors")
	}
	if dumpSSA {
		args = append(args, "--dump-ssa")
	}
	if _, ok := gccEnums[filepath.Base(fsName)]; ok {
		args = append(args, "--unsigned-enums")
	}
	task, err := NewTask(&Options{
		Stdout:     io.Discard,
		Stderr:     io.Discard,
		GOMAXPROCS: 1, // Test is already parallel
	}, args...)
	if err != nil {
		t.Logf("C COMPILE FAIL: %s\nerr=%v", fsName, err)
		p.failed.Add(1)
		return err
	}

	if err = task.Main(); err != nil {
		t.Logf("C COMPILE FAIL: %s\nerr=%v", fsName, err)
		p.failed.Add(1)
		return err
	}

	qbeccBinOut, err := shell(gccBinTO, qbeccBin)
	if err != nil {
		t.Logf("C EXEC FAIL: %s\nerr=%v\n%s", fsName, err, qbeccBinOut)
		p.failed.Add(1)
		return err
	}

	if !bytes.Equal(gccBinOut, qbeccBinOut) {
		t.Logf("C EQUAL FAIL: %s", fsName)
		p.failed.Add(1)
		return fmt.Errorf("output differs\ngot\n%s\nwant\n%s", qbeccBinOut, gccBinOut)
	}

	// https://g.co/gemini/share/7b73afbf3681
	if valgrind != "" {
		valgrindOut, err := shell(valgrindTO, valgrind,
			"--tool=memcheck",
			"--leak-check=no",
			"--track-origins=yes",
			"--error-exitcode=1",
			"--num-callers=100",
			//"--verbose",
			"--track-fds=yes",
			qbeccBin,
		)
		if err != nil {
			t.Logf("VALGRIND FAIL: %s", fsName)
			p.failed.Add(1)
			return fmt.Errorf("err=%v out=%s", err, valgrindOut)
		}
	}

	if skipGoABI0 {
		if xtrc {
			trc("%v: %s", sid, fsName)
		}
		p.passed.Add(1)
		return
	}

	dir := fmt.Sprintf("%s.dir", fn)
	if err = os.Mkdir(dir, 0770); err != nil {
		t.Logf("C COMPILE FAIL: %s\nerr=%v", fsName, err)
		p.failed.Add(1)
		return err
	}

	if !keep {
		defer os.RemoveAll(dir)
	}

	base := filepath.Base(fn)
	qbeccAsm := filepath.Join(dir, fmt.Sprintf("%s.s", base))
	args = []string{
		os.Args[0],
		"-o", qbeccAsm,
		"--goabi0",
		qbeccBin,
	}
	if extendedErrors {
		args = append(args, "--extended-errors")
	}
	if dumpSSA {
		args = append(args, "--dump-ssa")
	}
	if task, err = NewTask(&Options{
		Stdout:     io.Discard,
		Stderr:     io.Discard,
		GOMAXPROCS: 1, // Test is already parallel
	}, args...); err != nil {
		t.Logf("GO COMPILE FAIL: %s\nerr=%v", fsName, err)
		p.failed.Add(1)
		return err
	}
	if err = task.Main(); err != nil {
		t.Logf("GO COMPILE FAIL: %s\nerr=%v", fsName, err)
		p.failed.Add(1)
		return err
	}

	if !disableVet {
		// No more usable with injected atomics.
		// goOut, err := shell(goTO, "go", "vet", "./"+dir)
		// if err != nil {
		// 	t.Logf("GO VET FAIL: %s\nerr=%v\n%s", fsName, err, goOut)
		// 	p.failed.Add(1)
		// 	return err
		// }
	}

	goOut, err := shell(goTO, "go", "run", "./"+dir)
	if err != nil {
		t.Logf("GO EXEC FAIL: %s\nerr=%v\n%s", fsName, err, goOut)
		p.failed.Add(1)
		return err
	}

	if !bytes.Equal(gccBinOut, goOut) {
		t.Logf("GO EQUAL FAIL: %s", fsName)
		p.failed.Add(1)
		return fmt.Errorf("output differs\ngot\n%s\nwant\n%s", goOut, gccBinOut)
	}

	if xtrc {
		trc("%v: %s", sid, fsName)
	}
	p.passed.Add(1)
	return nil
}

var installOnce sync.Once

func install() error {
	if out, err := shell(goTO, "go", "install", "-v", ".."); err != nil {
		return fmt.Errorf("FAIL err=%v out=%s", err, out)
	}

	return nil
}

func TestZlib(t *testing.T) {
	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		t.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	dir := filepath.Join(destDir, "zlib")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, dir, "assets/github.com/madler/zlib", nil); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(filepath.Join(dir, "configure"), 0755); err != nil {
		t.Fatal(err)
	}

	for _, v := range []string{
		"Makefile",
		"configure.log",
		"zconf.h",
		"zlib.pc",
	} {
		if err := os.Chmod(filepath.Join(dir, v), 0660); err != nil {
			t.Fatal(err)
		}
	}

	installOnce.Do(func() {
		if err := install(); err != nil {
			t.Fatal(err)
		}
	})

	if err := util.InDir(dir, func() error {
		out, err := shellEcho(5*time.Minute, "sh", "-c", "CC=qbecc ./configure --static --64 && make test")
		if err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if s := string(out); !strings.Contains(s, "*** zlib test OK ***") || !strings.Contains(s, "*** zlib 64-bit test OK ***") {
			return fmt.Errorf("FAIL out=%s", out)
		}

		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func shellEcho(timeout time.Duration, cmd string, args ...string) (out []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)

	defer cancel()

	b := bytes.NewBuffer(nil)

	xec := exec.CommandContext(ctx, cmd, args...)
	xec.Stdout = io.MultiWriter(b, os.Stdout)
	xec.Stderr = io.MultiWriter(b, os.Stderr)
	err = xec.Run()
	return b.Bytes(), err
}

func shellQuiet(timeout time.Duration, cmd string, args ...string) (out []byte, err error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)

	defer cancel()

	return exec.CommandContext(ctx, cmd, args...).CombinedOutput()
}

func TestQuickJS(t *testing.T) {
	switch target {
	case "linux/arm64":
		t.Skip("TODO")
		//	jnml@rpi5:~/src/modernc.org/qbecc/lib $ go test -v -timeout 24h -run QuickJS -no-valgrind |& tee log
		//	=== RUN   TestQuickJS
		//	mkdir -p .obj .obj/examples .obj/tests
		//	qbecc -g -Wall -MMD -MF .obj/qjs.o.d -Wno-array-bounds -Wno-format-truncation -Wno-infinite-recursion -fwrapv  -D_GNU_SOURCE -DCONFIG_VERSION=\"2025-09-13\" -O2 -c -o .obj/qjs.o qjs.c
		//	qbecc -g -Wall -MMD -MF .obj/qjsc.o.d -Wno-array-bounds -Wno-format-truncation -Wno-infinite-recursion -fwrapv  -D_GNU_SOURCE -DCONFIG_VERSION=\"2025-09-13\" -DCONFIG_CC=\"qbecc\" -DCONFIG_PREFIX=\"/usr/local\" -O2 -c -o .obj/qjsc.o qjsc.c
		//	qbecc -g -Wall -MMD -MF .obj/quickjs.o.d -Wno-array-bounds -Wno-format-truncation -Wno-infinite-recursion -fwrapv  -D_GNU_SOURCE -DCONFIG_VERSION=\"2025-09-13\" -O2 -c -o .obj/quickjs.o quickjs.c
		//	-: exit status 1 quickjs.s: Assembler messages:
		//	quickjs.s:710924: Warning: value 0xffffffffff10 truncated to 0xff10
		//	quickjs.s:710930: Warning: value 0xfffffffffed4 truncated to 0xfed4
		//	quickjs.s:710936: Warning: value 0xfffffffffed4 truncated to 0xfed4
		//	quickjs.s:710942: Warning: value 0xfffffffffe98 truncated to 0xfe98
		//	quickjs.s:710948: Warning: value 0xfffffffffe98 truncated to 0xfe98
		//	quickjs.s:710954: Warning: value 0xfffffffffe5c truncated to 0xfe5c
		//	quickjs.s:710960: Warning: value 0xfffffffffe5c truncated to 0xfe5c
		//	quickjs.s:710966: Warning: value 0xfffffffffe20 truncated to 0xfe20
		//	quickjs.s:749939: Warning: value 0xffffffffffff truncated to 0xffff
		//	quickjs.s:795839: Error: symbol `.L91' is already defined
		//	quickjs.s:795836: Error: conditional branch out of range
		//
		//	make: *** [Makefile:329: .obj/quickjs.o] Error 1
		//	    all_test.go:926: FAIL err=exit status 2
		//	--- FAIL: TestQuickJS (15.30s)
		//	FAIL
		//	exit status 1
		//	FAIL	modernc.org/qbecc/lib	15.306s
		//	jnml@rpi5:~/src/modernc.org/qbecc/lib $
	}

	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		t.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	dir := filepath.Join(destDir, "quickjs")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, dir, "assets/github.com/bellard/quickjs", nil); err != nil {
		t.Fatal(err)
	}

	installOnce.Do(func() {
		if err := install(); err != nil {
			t.Fatal(err)
		}
	})

	if err := util.InDir(dir, func() error {
		if _, err := shellEcho(time.Minute,
			"sed",
			"-i",
			"-e", `s/DEFINES+=-DHAVE_CLOSEFROM/# DEFINES+=-DHAVE_CLOSEFROM/`,
			"Makefile",
		); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}
		if _, err := shellEcho(time.Minute,
			"sed",
			"-i",
			"-e", `s/DIRECT_DISPATCH \+1/DIRECT_DISPATCH 0/`,
			"-e", `s/#define CONFIG_STACK_CHECK/#define NO_CONFIG_STACK_CHECK/`,
			"quickjs.c",
		); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}
		if _, err := shellEcho(time.Minute,
			"sed",
			"-i",
			"-e", `s/ret = select(fd_max.*/ret = 0;/`,
			"quickjs-libc.c",
		); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(10*time.Minute, "sh", "-c", "QBECCFLAGS=--keep-ssa,--extended-errors make CC=qbecc qjs"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		switch {
		case valgrind != "" && !testing.Short():
			if _, err := shellEcho(30*time.Minute,
				valgrind,
				"--tool=memcheck",
				"--leak-check=full",
				"--track-origins=yes",
				"--error-exitcode=1",
				"./qjs", "--std", "tests/microbench.js",
			); err != nil {
				return fmt.Errorf("FAIL err=%v", err)
			}
		default:
			out, err := shellEcho(10*time.Minute, "./qjs", "--std", filepath.Join("tests", "microbench.js"))
			if err != nil {
				return fmt.Errorf("FAIL/C err=%v", err)
			}

			if strings.Contains(strings.ToLower(string(out)), "error") {
				return fmt.Errorf("FAIL/C error(s) detected")
			}
		}

		if skipGoABI0 {
			return nil
		}

		if _, err := shellEcho(10*time.Minute, "qbecc", "--goabi0", "-o", filepath.Join("goabi0", "qjs.go"), "qjs"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		out, err := shellEcho(10*time.Minute, "go", "run", "./goabi0", "--", filepath.Join("tests", "microbench.js"))
		if err != nil {
			return fmt.Errorf("FAIL/GOAB0 err=%v", err)
		}

		if strings.Contains(strings.ToLower(string(out)), "error") {
			return fmt.Errorf("FAIL/GOABI0 error(s) detected")
		}

		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSQLite(t *testing.T) {
	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		t.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	dir := filepath.Join(destDir, "sqlite")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, dir, "assets/sqlite-amalgamation", nil); err != nil {
		t.Fatal(err)
	}

	if _, err := util.CopyFile(filepath.Join(dir, "speedtest1.c"), filepath.Join("testdata", "sqlite", "speedtest1.c"), nil); err != nil {
		t.Fatal(err)
	}

	installOnce.Do(func() {
		if err := install(); err != nil {
			t.Fatal(err)
		}
	})

	if err := util.InDir(dir, func() error {
		if _, err := shellEcho(10*time.Minute, "sh", "-c", "QBECCFLAGS=--keep-ssa,--extended-errors qbecc -g -w -DSQLITE_ENABLE_RTREE speedtest1.c sqlite3.c -lm"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		switch {
		case valgrind != "" && !testing.Short():
			if _, err := shellEcho(30*time.Minute,
				valgrind,
				"--tool=memcheck",
				"--leak-check=no", //TODO should be "=full". Report the leak upstream and re-enable when fixed.
				"--track-origins=yes",
				"--error-exitcode=1",
				"./a.out",
			); err != nil {
				return fmt.Errorf("FAIL err=%v", err)
			}
		default:
			out, err := shellEcho(10*time.Minute, "./a.out")
			if err != nil {
				return fmt.Errorf("FAIL/C err=%v", err)
			}

			if strings.Contains(strings.ToLower(string(out)), "error") {
				return fmt.Errorf("FAIL/C error(s) detected")
			}
		}

		if skipGoABI0 {
			return nil
		}

		if _, err := shellEcho(10*time.Minute, "qbecc", "--goabi0", "-o", filepath.Join("goabi0", "speedtest1.go"), "a.out"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		out, err := shellEcho(10*time.Minute, "go", "run", "./goabi0")
		if err != nil {
			return fmt.Errorf("FAIL/GOAB0 err=%v", err)
		}

		if strings.Contains(strings.ToLower(string(out)), "error") {
			return fmt.Errorf("FAIL/GOABI0 error(s) detected")
		}

		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

var csmithFixedBugs = []string{
	// ccgo/v4
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 1110506964",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 1338573550",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 1416441494",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 15739796933983044010",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 169375684",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 1833258637",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 1885311141",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 2205128324",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 2273393378",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 241244373",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 2517344771",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 2648215054",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 2876930815",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 2877850218",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 2949258094",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3043990076",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3100949894",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3126091077",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3130410542",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3329111231",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3363122597",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3365074920",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3578720023",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3645367888",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3919255949",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3980073540",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 4058772172",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 4101947480",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 4130344133",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 4146870674",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 424465590",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 517639208",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 56498550",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 890611563",
	"--bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 963985971",
	"--bitfields --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --max-nested-struct-level 10 -s 1236173074",
	"--bitfields --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --max-nested-struct-level 10 -s 1906742816",
	"--bitfields --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --max-nested-struct-level 10 -s 3629008936",
	"--bitfields --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --max-nested-struct-level 10 -s 612971101",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 12695610754882428028",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 1701143130",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 1714958724",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 20004725738999789",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 2764862066367832004",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 3088696074888013",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 3654957324",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid --bitfields -s 8032246412188002",
	"--no-bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 1302111308",
	"--no-bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3285852464",
	"--no-bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3609090094",
	"--no-bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 3720922579",
	"--no-bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 4263172072",
	"--no-bitfields --max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 572192313",

	// qbecc
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 10063486911929202209", // only needed enlarged timeouts
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 10973190519080589711", // https://gitlab.com/cznic/qbecc/-/issues/5
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 15024275419590464623", // https://gitlab.com/cznic/qbecc/-/issues/1
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 15682870601789034028", // https://gitlab.com/cznic/qbecc/-/issues/4
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 16158483724416576105",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 5230333844509866022",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 5230333844509866022",
	"--max-nested-struct-level 10 --no-const-pointers --no-consts --no-packed-struct --no-volatile-pointers --no-volatiles --paranoid -s 92087308333874441",
}

func TestCSmith(t *testing.T) {
	switch {
	case testing.Short():
		t.Skip("skipped: -short")
	}

	switch target {
	case "linux/arm64":
		t.Skip("TODO https://gitlab.com/cznic/qbecc/-/issues/5")
	}

	t.Logf("using C compiler at %s", gcc)
	t.Logf("valgrind: %s", valgrind)
	csmithBin, err := exec.LookPath("csmith")
	if err != nil {
		t.Skip("csmith not found in $PATH")
	}

	p := newParalelTest(-1)

	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		t.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	csmithDefaultArgs := strings.Join([]string{
		"--max-nested-struct-level", "10", // --max-nested-struct-level <num>: limit maximum nested level of structs to <num>(default 0). Only works in the exhaustive mode.
		"--no-const-pointers",    // --const-pointers | --no-const-pointers: enable | disable const pointers (enabled by default).
		"--no-consts",            // --consts | --no-consts: enable | disable const qualifier (enabled by default).
		"--no-packed-struct",     // --packed-struct | --no-packed-struct: enable | disable packed structs by adding #pragma pack(1) before struct definition (disabled by default).
		"--no-volatile-pointers", // --volatile-pointers | --no-volatile-pointers: enable | disable volatile pointers (enabled by default).
		"--no-volatiles",         // --volatiles | --no-volatiles: enable | disable volatiles (enabled by default).
		"--paranoid",             // --paranoid | --no-paranoid: enable | disable pointer-related assertions (disabled by default).
	}, " ")

	t0 := time.Now()
	fixedBugs := csmithFixedBugs
	var stop atomic.Bool
next:
	for id := 0; !stop.Load() && id < csmithTestCasesLimit; id++ {
		if time.Since(t0) > csmithTestTimeLimit {
			break
		}

		hasSeed := false
		var csmithArgs string
		switch {
		case len(fixedBugs) != 0:
			csmithArgs = fixedBugs[0]
			fixedBugs = fixedBugs[1:]
			hasSeed = true
		default:
			csmithArgs = csmithDefaultArgs
		}

		switch {
		case re != nil:
			if !re.MatchString(csmithArgs) {
				continue
			}

			stop.Store(true) // single shot, eg. -re 1110506964 to run the fixed bugs '... -s 1110506964'
		default:
			for _, v := range csmithBlacklist {
				if strings.Contains(csmithArgs, v) {
					continue next
				}
			}
		}

		func(id int) {
			p.exec(func() (err error) {
				dir := filepath.Join(destDir, fmt.Sprintf("csmith%v", id))
				if err := os.MkdirAll(dir, 0770); err != nil {
					t.Fatal(err)
				}

				if !keep {
					defer os.RemoveAll(dir)
				}
				if err = execCSmith(t, p, dir, csmithBin, csmithArgs, hasSeed, fmt.Sprintf("%06d", id)); err != nil {
					stop.Store(true)
				}
				return err
			})
		}(id)
	}
	for _, v := range p.wait() {
		t.Error(v)
	}
	t.Logf("files=%v gcc fails=%v skipped=%v failed=%v passed=%v",
		p.files.Load(), p.gccFails.Load(), p.skipped.Load(), p.failed.Load(), p.passed.Load())
}

var (
	seed = []byte("* Seed:")
)

func execCSmith(t *testing.T, p *parallelTest, dir, csmithBin, csmithArgs string, hasSeed bool, sid string) (err error) {
	if dbg {
		trc("%s: run csmith", time.Now().Format(time.DateTime))
	}
	csOut, err := exec.Command(csmithBin, strings.Split(csmithArgs, " ")...).Output()
	if err != nil {
		p.gccFails.Add(1)
		return fmt.Errorf("csmith: %s", err)
	}

	if !hasSeed {
		x := bytes.Index(csOut, seed)
		b := csOut[x+len(seed):]
		x = bytes.IndexByte(b, '\n')
		csmithArgs += " -s " + strings.TrimSpace(string(b[:x])) + " #"
	}

	if dbg {
		trc("%s: write main.c", time.Now().Format(time.DateTime))
	}
	cfile := filepath.Join(dir, "main.c")
	b := []byte("//go:build ingore\n\n")
	if err := os.WriteFile(cfile, append(b, csOut...), 0660); err != nil {
		p.gccFails.Add(1)
		return fmt.Errorf("os.WriteFile: %s", err)
	}

	if dbg {
		trc("%s: run gcc", time.Now().Format(time.DateTime))
	}
	gccBin := binPath(filepath.Join(dir, "gcc.out"))
	csp := fmt.Sprintf("-I%s", filepath.FromSlash("/usr/include/csmith"))
	if s := os.Getenv("CSMITH_PATH"); s != "" {
		csp = fmt.Sprintf("-I%s", s)
	}
	args := []string{gcc, cfile, csp, "-O0", "-o", gccBin, "-lm", "-lpthread"}
	if _, err = shell(gccTO, args[0], args[1:]...); err != nil {
		p.gccFails.Add(1)
		return nil
	}

	if dbg {
		trc("%s: run gcc bin", time.Now().Format(time.DateTime))
	}
	gccBinOut, err := shell(gccBinTO, gccBin)
	if err != nil {
		p.gccFails.Add(1)
		return nil
	}

	if valgrind != "" {
		if _, err := shell(10*time.Minute, valgrind,
			"--tool=memcheck",
			"--leak-check=no",
			"--track-origins=yes",
			"--error-exitcode=1",
			"--num-callers=20",
			//"--verbose",
			"--track-fds=yes",
			gccBin,
		); err != nil {
			p.gccFails.Add(1)
			return nil
		}
	}

	qbeccBin := binPath(filepath.Join(dir, "qbecc.out"))
	args = []string{
		os.Args[0],
		"-o", qbeccBin,
		"--keep-ssa",
		cfile,
		csp,
		"-lm",
		//TODO "-lpthread",
	}
	task, err := NewTask(&Options{
		Stdout:     io.Discard,
		Stderr:     io.Discard,
		GOMAXPROCS: 1, // Test is already parallel
	}, args...)
	if err != nil {
		err = fmt.Errorf("C COMPILE FAIL: args=%s err=%v", csmithArgs, err)
		p.failed.Add(1)
		return err
	}

	if dbg {
		trc("%s: run qbecc", time.Now().Format(time.DateTime))
	}
	if err = task.Main(); err != nil {
		err = fmt.Errorf("C COMPILE FAIL: args=%s err=%v", csmithArgs, err)
		p.failed.Add(1)
		return err
	}

	if dbg {
		trc("%s: run qbecc bin", time.Now().Format(time.DateTime))
	}
	qbeccBinOut, err := shell(gccBinTO, qbeccBin)
	if err != nil {
		err = fmt.Errorf("C EXEC FAIL: args=%s err=%v", csmithArgs, err)
		p.failed.Add(1)
		return err
	}

	if !bytes.Equal(gccBinOut, qbeccBinOut) {
		err = fmt.Errorf("C EQUAL FAIL: args=%s", csmithArgs)
		p.failed.Add(1)
		return err
	}

	if valgrind != "" {
		valgrindOut, err := shell(20*time.Minute, valgrind,
			"--tool=memcheck",
			"--leak-check=no",
			"--track-origins=yes",
			"--error-exitcode=1",
			"--num-callers=20",
			//"--verbose",
			"--track-fds=yes",
			qbeccBin,
		)
		if err != nil {
			t.Logf("VALGRIND FAIL: %s", csmithArgs)
			p.failed.Add(1)
			return fmt.Errorf("err=%v out=%s", err, valgrindOut)
		}
	}

	if skipGoABI0 {
		if xtrc {
			trc("%s: %s %s", sid, dir, csmithArgs)
		}
		p.passed.Add(1)
		return nil
	}

	if dbg {
		trc("%s: run qbecc --goabi0", time.Now().Format(time.DateTime))
	}
	qbeccAsm := filepath.Join(dir, "main.s")
	args = []string{
		os.Args[0],
		"-o", qbeccAsm,
		"--goabi0",
		qbeccBin,
	}
	if task, err = NewTask(&Options{
		Stdout:     io.Discard,
		Stderr:     io.Discard,
		GOMAXPROCS: 1, // Test is already parallel
	}, args...); err != nil {
		err = fmt.Errorf("GO COMPILE FAIL: args=%s", csmithArgs)
		p.failed.Add(1)
		return err
	}

	if err = task.Main(); err != nil {
		err = fmt.Errorf("GO COMPILE FAIL: args=%s", csmithArgs)
		p.failed.Add(1)
		return err
	}

	if dbg {
		trc("%s: run go vet", time.Now().Format(time.DateTime))
	}
	if !disableVet {
		if _, err := shell(goTO, "go", "vet", "./"+dir); err != nil {
			err = fmt.Errorf("GO VET FAIL: args=%s", csmithArgs)
			p.failed.Add(1)
			return err
		}
	}

	if dbg {
		trc("%s: run go run ./dir", time.Now().Format(time.DateTime))
	}
	goOut, err := shell(goTO, "go", "run", "./"+dir)
	if err != nil {
		err = fmt.Errorf("GO EXEC FAIL: args=%s\ndir=%s err=%s", csmithArgs, dir, err)
		p.failed.Add(1)
		return err
	}

	if !bytes.Equal(gccBinOut, goOut) {
		err = fmt.Errorf("GO EQUAL FAIL: args=%s", csmithArgs)
		p.failed.Add(1)
		return err
	}

	if dbg {
		trc("%s: done", time.Now().Format(time.DateTime))
	}
	if xtrc {
		trc("%s: %s %s", sid, dir, csmithArgs)
	}
	p.passed.Add(1)
	return nil
}

const (
	benchmarks     = "CompCert-3.6/test/c"
	benchmarksCopy = "Results/knucleotide-input.txt"
)

// Do not change these numbers.
var benchmarkArgs = map[string]int{
	"binarytrees.c": 15,
	"fannkuch.c":    10,
	"fft.c":         19,
	"fftsp.c":       14,
	"fib.c":         40,
	"integr.c":      300000000,
	"lists.c":       15000,
	"mandelbrot.c":  3000,
	"nbody.c":       3000000,
	"nsievebits.c":  12,
	"nsieve.c":      11,
	"qsort.c":       500000,
	"spectral.c":    1750,
}

func benchmarkHostCC(b *testing.B, opt string) {
	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		b.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	srcDir := "assets/" + benchmarks
	buf, err := ccorpus2.FS.ReadFile(filepath.Join(srcDir, benchmarksCopy))
	if err != nil {
		b.Fatal(err)
	}

	data := filepath.Join(destDir, benchmarksCopy)
	os.MkdirAll(filepath.Dir(data), 0770)
	if err := os.WriteFile(data, buf, 0660); err != nil {
		b.Fatal(err)
	}

	files, err := ccorpus2.FS.ReadDir(srcDir)
	if err != nil {
		b.Fatal(err)
	}

	util.InDir(destDir, func() error {
		for _, v := range files {
			nm := v.Name()
			if filepath.Ext(nm) != ".c" {
				continue
			}

			fsName := srcDir + "/" + nm
			buf, err := ccorpus2.FS.ReadFile(fsName)
			if err != nil {
				b.Fatal(err)
			}

			fn := filepath.Base(nm)
			if err := os.WriteFile(fn, buf, 0660); err != nil {
				b.Fatal(err)
			}

			gccBin := binPath(fmt.Sprintf("%s.cc.out", fn))
			args := []string{gcc, fn, opt, "-o", gccBin, "-lm"}

			if _, err = shell(gccTO, args[0], args[1:]...); err != nil {
				b.Fatal(fn, err)
			}

			b.Run(fmt.Sprintf("cert:%s", fn), func(b *testing.B) {
				var args []string
				if n := benchmarkArgs[fn]; n != 0 {
					args = append(args, fmt.Sprint(n))
				}
				for i := 0; i < b.N; i++ {
					exec.Command(gccBin, args...).Run()
				}
			})
		}
		return nil
	})

	qdir := filepath.Join(destDir, "quickjs")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, qdir, "assets/github.com/bellard/quickjs", nil); err != nil {
		b.Fatal(err)
	}

	if err := util.InDir(qdir, func() error {
		if _, err := shellEcho(time.Minute,
			"sed",
			"-i",
			"-e", fmt.Sprintf(`s/-O2/%s/`, opt),
			"Makefile",
		); err != nil {
			b.Fatal(err)
		}

		if _, err := shellEcho(10*time.Minute, "sh", "-c", "make qjs 2>&1 > /dev/null"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		return nil
	}); err != nil {
		b.Fatal(err)
	}

	qjsBin := "./" + filepath.Join(qdir, "qjs")
	m, err := filepath.Glob(filepath.Join("testdata", "quickjs", "*.js"))
	if err != nil {
		b.Fatal(err)
	}

	for _, v := range m {
		base := filepath.Base(v)
		b.Run(fmt.Sprintf("qjs:%s", base), func(b *testing.B) {
			buf, err := os.ReadFile(v)
			if err != nil {
				b.Fatal(err)
			}

			buf = bytes.Replace(buf, []byte("$N"), []byte(fmt.Sprint(b.N)), 1)
			ofn := filepath.Join(qdir, base)
			if err := os.WriteFile(ofn, buf, 0660); err != nil {
				b.Fatal(err)
			}

			cmd := exec.Command(qjsBin, "--std", ofn)
			b.ResetTimer()
			if out, err := cmd.CombinedOutput(); err != nil {
				b.Fatalf("err=%v out=%s", err, out)
			}
		})
	}

	dir := filepath.Join(destDir, "sqlite")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, dir, "assets/sqlite-amalgamation", nil); err != nil {
		b.Fatal(err)
	}

	if _, err := util.CopyFile(filepath.Join(dir, "speedtest1.c"), filepath.Join("testdata", "sqlite", "speedtest1.c"), nil); err != nil {
		b.Fatal(err)
	}

	if err := util.InDir(dir, func() error {
		if _, err := shellEcho(10*time.Minute, gcc, opt, "-w", "-DSQLITE_ENABLE_RTREE", "speedtest1.c", "sqlite3.c", "-lm"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		b.Run("sqlite", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out, err := shellQuiet(10*time.Minute, "./a.out")
				if err != nil {
					b.Errorf("err=%v", err)
				}

				if strings.Contains(strings.ToLower(string(out)), "error") {
					b.Errorf("error(s) detected")
				}
			}
		})
		return nil
	}); err != nil {
		b.Fatal(err)
	}
}

func BenchmarkHostCC_O0(b *testing.B) {
	benchmarkHostCC(b, "-O0")
}

func BenchmarkHostCC_O1(b *testing.B) {
	benchmarkHostCC(b, "-O1")
}

func BenchmarkHostCC_O2(b *testing.B) {
	benchmarkHostCC(b, "-O2")
}

func BenchmarkQBECC(b *testing.B) {
	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		b.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	srcDir := "assets/" + benchmarks
	buf, err := ccorpus2.FS.ReadFile(filepath.Join(srcDir, benchmarksCopy))
	if err != nil {
		b.Fatal(err)
	}

	data := filepath.Join(destDir, benchmarksCopy)
	os.MkdirAll(filepath.Dir(data), 0770)
	if err := os.WriteFile(data, buf, 0660); err != nil {
		b.Fatal(err)
	}

	files, err := ccorpus2.FS.ReadDir(srcDir)
	if err != nil {
		b.Fatal(err)
	}

	util.InDir(destDir, func() error {
		for _, v := range files {
			nm := v.Name()
			if filepath.Ext(nm) != ".c" {
				continue
			}

			fsName := srcDir + "/" + nm
			buf, err := ccorpus2.FS.ReadFile(fsName)
			if err != nil {
				b.Fatal(err)
			}

			fn := filepath.Base(nm)
			if err := os.WriteFile(fn, buf, 0660); err != nil {
				b.Fatal(err)
			}

			qbeccBin := binPath(fmt.Sprintf("%s.out", fn))
			args := []string{
				os.Args[0],
				"-o", qbeccBin,
				fn,
				"-lm",
			}
			task, err := NewTask(&Options{
				Stdout: io.Discard,
				Stderr: io.Discard,
			}, args...)
			if err != nil {
				b.Fatal(err)
			}

			if err = task.Main(); err != nil {
				b.Fatal(err)
			}

			b.Run(fmt.Sprintf("cert:%s", fn), func(b *testing.B) {
				var args []string
				if n := benchmarkArgs[fn]; n != 0 {
					args = append(args, fmt.Sprint(n))
				}
				for i := 0; i < b.N; i++ {
					exec.Command(qbeccBin, args...).Run()
				}
			})
		}
		return nil
	})

	installOnce.Do(func() {
		if err := install(); err != nil {
			b.Fatal(err)
		}
	})

	qdir := filepath.Join(destDir, "quickjs")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, qdir, "assets/github.com/bellard/quickjs", nil); err != nil {
		b.Fatal(err)
	}

	if target != "linux/arm64" { //TODO
		if err := util.InDir(qdir, func() error {
			if _, err := shellEcho(time.Minute,
				"sed",
				"-i",
				"-e", `s/DEFINES+=-DHAVE_CLOSEFROM/# DEFINES+=-DHAVE_CLOSEFROM/`,
				"Makefile",
			); err != nil {
				return fmt.Errorf("FAIL err=%v", err)
			}

			if _, err := shellEcho(time.Minute,
				"sed",
				"-i",
				"-e", `s/DIRECT_DISPATCH \+1/DIRECT_DISPATCH 0/`,
				"-e", `s/#define CONFIG_STACK_CHECK/#define NO_CONFIG_STACK_CHECK/`,
				"quickjs.c",
			); err != nil {
				return fmt.Errorf("FAIL err=%v", err)
			}

			if _, err := shellEcho(time.Minute,
				"sed",
				"-i",
				"-e", `s/ret = select(fd_max.*/ret = 0;/`,
				"quickjs-libc.c",
			); err != nil {
				return fmt.Errorf("FAIL err=%v", err)
			}

			if _, err := shellEcho(10*time.Minute, "sh", "-c", "QBECCFLAGS=--extended-errors make CC=qbecc qjs 2>&1 > /dev/null"); err != nil {
				return fmt.Errorf("FAIL err=%v", err)
			}

			return nil
		}); err != nil {
			b.Fatal(err)
		}

		qjsBin := "./" + filepath.Join(qdir, "qjs")
		m, err := filepath.Glob(filepath.Join("testdata", "quickjs", "*.js"))
		if err != nil {
			b.Fatal(err)
		}

		for _, v := range m {
			base := filepath.Base(v)
			b.Run(fmt.Sprintf("qjs:%s", base), func(b *testing.B) {
				buf, err := os.ReadFile(v)
				if err != nil {
					b.Fatal(err)
				}

				buf = bytes.Replace(buf, []byte("$N"), []byte(fmt.Sprint(b.N)), 1)
				ofn := filepath.Join(qdir, base)
				if err := os.WriteFile(ofn, buf, 0660); err != nil {
					b.Fatal(err)
				}

				cmd := exec.Command(qjsBin, "--std", ofn)
				b.ResetTimer()
				if out, err := cmd.CombinedOutput(); err != nil {
					b.Fatalf("err=%v out=%s", err, out)
				}
			})
		}
	}

	dir := filepath.Join(destDir, "sqlite")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, dir, "assets/sqlite-amalgamation", nil); err != nil {
		b.Fatal(err)
	}

	if _, err := util.CopyFile(filepath.Join(dir, "speedtest1.c"), filepath.Join("testdata", "sqlite", "speedtest1.c"), nil); err != nil {
		b.Fatal(err)
	}

	if err := util.InDir(dir, func() error {
		if _, err := shellEcho(10*time.Minute, "qbecc", "-w", "-DSQLITE_ENABLE_RTREE", "speedtest1.c", "sqlite3.c", "-lm"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		b.Run("sqlite", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out, err := shellQuiet(10*time.Minute, "./a.out")
				if err != nil {
					b.Errorf("err=%v", err)
				}

				if strings.Contains(strings.ToLower(string(out)), "error") {
					b.Errorf("error(s) detected")
				}
			}
		})
		return nil
	}); err != nil {
		b.Fatal(err)
	}
}

func BenchmarkGOABI0(b *testing.B) {
	if skipGoABI0 {
		b.Skip()
	}

	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		b.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	srcDir := "assets/" + benchmarks
	buf, err := ccorpus2.FS.ReadFile(filepath.Join(srcDir, benchmarksCopy))
	if err != nil {
		b.Fatal(err)
	}

	data := filepath.Join(destDir, benchmarksCopy)
	os.MkdirAll(filepath.Dir(data), 0770)
	if err := os.WriteFile(data, buf, 0660); err != nil {
		b.Fatal(err)
	}

	files, err := ccorpus2.FS.ReadDir(srcDir)
	if err != nil {
		b.Fatal(err)
	}

	util.InDir(destDir, func() error {
		for _, v := range files {
			nm := v.Name()
			if filepath.Ext(nm) != ".c" {
				continue
			}

			fsName := srcDir + "/" + nm
			buf, err := ccorpus2.FS.ReadFile(fsName)
			if err != nil {
				b.Fatal(err)
			}

			fn := filepath.Base(nm)
			if err := os.WriteFile(fn, buf, 0660); err != nil {
				b.Fatal(err)
			}

			qbeccBin := binPath(fmt.Sprintf("%s.out", fn))
			args := []string{
				os.Args[0],
				"-o", qbeccBin,
				"--keep-ssa",
				fn,
				"-lm",
			}
			task, err := NewTask(&Options{
				Stdout: io.Discard,
				Stderr: io.Discard,
			}, args...)
			if err != nil {
				b.Fatal(err)
			}

			if err = task.Main(); err != nil {
				b.Fatal(err)
			}

			dir := fmt.Sprintf("%s.dir", fn)
			if err = os.Mkdir(dir, 0770); err != nil {
				b.Fatal(err)
			}

			qbeccAsm := filepath.Join(dir, fmt.Sprintf("%s.s", fn))
			args = []string{
				os.Args[0],
				"-o", qbeccAsm,
				"--goabi0",
				qbeccBin,
			}
			if task, err = NewTask(&Options{
				Stdout: io.Discard,
				Stderr: io.Discard,
			}, args...); err != nil {
				b.Fatal(err)
			}
			if err = task.Main(); err != nil {
				b.Fatal(err)
			}

			goabi0Bin := binPath(fmt.Sprintf("%s.goabi0.out", fn))
			goOut, err := shell(goTO, "go", "build", "-o", goabi0Bin, "./"+dir)
			if err != nil {
				b.Fatalf("err=%v out=%s", err, goOut)
				return err
			}

			b.Run(fmt.Sprintf("cert:%s", fn), func(b *testing.B) {
				var args []string
				if n := benchmarkArgs[fn]; n != 0 {
					args = append(args, fmt.Sprint(n))
				}
				for i := 0; i < b.N; i++ {
					exec.Command(goabi0Bin, args...).Run()
				}
			})
		}
		return nil
	})

	installOnce.Do(func() {
		if err := install(); err != nil {
			b.Fatal(err)
		}
	})

	qdir := filepath.Join(destDir, "quickjs")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, qdir, "assets/github.com/bellard/quickjs", nil); err != nil {
		b.Fatal(err)
	}

	if err := util.InDir(qdir, func() error {
		if _, err := shellEcho(time.Minute,
			"sed",
			"-i",
			"-e", `s/DEFINES+=-DHAVE_CLOSEFROM/# DEFINES+=-DHAVE_CLOSEFROM/`,
			"Makefile",
		); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(time.Minute,
			"sed",
			"-i",
			"-e", `s/DIRECT_DISPATCH \+1/DIRECT_DISPATCH 0/`,
			"-e", `s/#define CONFIG_STACK_CHECK/#define NO_CONFIG_STACK_CHECK/`,
			"quickjs.c",
		); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(time.Minute,
			"sed",
			"-i",
			"-e", `s/ret = select(fd_max.*/ret = 0;/`,
			"quickjs-libc.c",
		); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(10*time.Minute, "sh", "-c", "QBECCFLAGS=--keep-ssa,--extended-errors make CC=qbecc qjs 2>&1 > /dev/null"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(10*time.Minute, "qbecc", "--goabi0", "-o", filepath.Join("goabi0", "qjs.go"), "qjs"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(10*time.Minute, "go", "build", "-o", "qjs-goabi0", "./goabi0"); err != nil {
			return fmt.Errorf("FAIL/GOAB0 err=%v", err)
		}

		return nil
	}); err != nil {
		b.Fatal(err)
	}

	qjsBin := "./" + filepath.Join(qdir, "qjs-goabi0")
	m, err := filepath.Glob(filepath.Join("testdata", "quickjs", "*.js"))
	if err != nil {
		b.Fatal(err)
	}

	for _, v := range m {
		base := filepath.Base(v)
		b.Run(fmt.Sprintf("qjs:%s", base), func(b *testing.B) {
			buf, err := os.ReadFile(v)
			if err != nil {
				b.Fatal(err)
			}

			buf = bytes.Replace(buf, []byte("$N"), []byte(fmt.Sprint(b.N)), 1)
			ofn := filepath.Join(qdir, base)
			if err := os.WriteFile(ofn, buf, 0660); err != nil {
				b.Fatal(err)
			}

			cmd := exec.Command(qjsBin, "--std", ofn)
			b.ResetTimer()
			if out, err := cmd.CombinedOutput(); err != nil {
				b.Fatalf("err=%v out=%s", err, out)
			}
		})
	}

	dir := filepath.Join(destDir, "sqlite")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, dir, "assets/sqlite-amalgamation", nil); err != nil {
		b.Fatal(err)
	}

	if _, err := util.CopyFile(filepath.Join(dir, "speedtest1.c"), filepath.Join("testdata", "sqlite", "speedtest1.c"), nil); err != nil {
		b.Fatal(err)
	}

	if err := util.InDir(dir, func() error {
		if _, err := shellEcho(10*time.Minute, "qbecc", "--keep-ssa", "-w", "-DSQLITE_ENABLE_RTREE", "speedtest1.c", "sqlite3.c", "-lm"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(10*time.Minute, "qbecc", "--goabi0", "-o", filepath.Join("goabi0", "speedtest1.go"), "a.out"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		if _, err := shellEcho(10*time.Minute, "go", "build", "-o", "speedtest1", "./goabi0"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		b.Run("sqlite", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out, err := shellQuiet(10*time.Minute, "./speedtest1")
				if err != nil {
					b.Errorf("err=%v", err)
				}

				if strings.Contains(strings.ToLower(string(out)), "error") {
					b.Errorf("error(s) detected")
				}
			}
		})
		return nil
	}); err != nil {
		b.Fatal(err)
	}
}

func BenchmarkCCGO(b *testing.B) {
	const destDir = "tmp"
	os.RemoveAll(destDir)
	if err := os.Mkdir(destDir, 0770); err != nil {
		b.Fatal(err)
	}

	if !keep {
		defer os.RemoveAll(destDir)
	}

	srcDir := "assets/" + benchmarks
	buf, err := ccorpus2.FS.ReadFile(filepath.Join(srcDir, benchmarksCopy))
	if err != nil {
		b.Fatal(err)
	}

	data := filepath.Join(destDir, benchmarksCopy)
	os.MkdirAll(filepath.Dir(data), 0770)
	if err := os.WriteFile(data, buf, 0660); err != nil {
		b.Fatal(err)
	}

	files, err := ccorpus2.FS.ReadDir(srcDir)
	if err != nil {
		b.Fatal(err)
	}

	util.InDir(destDir, func() error {
		for _, v := range files {
			nm := v.Name()
			if filepath.Ext(nm) != ".c" {
				continue
			}

			fsName := srcDir + "/" + nm
			buf, err := ccorpus2.FS.ReadFile(fsName)
			if err != nil {
				b.Fatal(err)
			}

			fn := filepath.Base(nm)
			if err := os.WriteFile(fn, buf, 0660); err != nil {
				b.Fatal(err)
			}

			dir := fmt.Sprintf("%s.dir", fn)
			if err = os.Mkdir(dir, 0770); err != nil {
				b.Fatal(err)
			}

			ccgoGo := filepath.Join(dir, binPath(fmt.Sprintf("%s.go", fn)))
			args := []string{
				os.Args[0],
				"-o", ccgoGo,
				"-extended-errors",
				fn,
			}
			task := ccgo.NewTask(
				goos,
				goarch,
				args,
				io.Discard,
				io.Discard,
				nil,
			)
			if err = task.Main(); err != nil {
				b.Fatal(err)
			}

			ccgoBin := binPath(fmt.Sprintf("%s.ccgo.out", fn))
			goOut, err := shell(goTO, "go", "build", "-o", ccgoBin, "./"+dir)
			if err != nil {
				b.Fatalf("err=%v out=%s", err, goOut)
				return err
			}

			b.Run(fmt.Sprintf("cert:%s", fn), func(b *testing.B) {
				var args []string
				if n := benchmarkArgs[fn]; n != 0 {
					args = append(args, fmt.Sprint(n))
				}
				for i := 0; i < b.N; i++ {
					exec.Command(ccgoBin, args...).Run()
				}
			})
		}
		return nil
	})

	m, err := filepath.Glob(filepath.Join("testdata", "quickjs", "*.js"))
	if err != nil {
		b.Fatal(err)
	}

	for _, v := range m {
		base := filepath.Base(v)
		b.Run(fmt.Sprintf("qjs:%s", base), func(b *testing.B) {
			buf, err := os.ReadFile(v)
			if err != nil {
				b.Fatal(err)
			}

			buf = bytes.Replace(buf, []byte("$N"), []byte(fmt.Sprint(b.N)), 1)
			vm, err := quickjs.NewVM()
			if err != nil {
				b.Fatal(err)
			}

			defer vm.Close()

			if err := vm.StdAddHelpers(); err != nil {
				b.Fatal(err)
			}

			js := string(buf)
			b.ResetTimer()
			if _, err := vm.Eval(js, quickjs.EvalGlobal); err != nil {
				b.Fatal(err)
			}
			b.StopTimer()
		})
	}

	dir := filepath.Join(destDir, "sqlite")
	if _, _, err := fileutil.CopyDir(ccorpus2.FS, dir, "assets/sqlite-amalgamation", nil); err != nil {
		b.Fatal(err)
	}

	if _, err := util.CopyFile(filepath.Join(dir, "speedtest1.c"), filepath.Join("testdata", "sqlite", "speedtest1.c"), nil); err != nil {
		b.Fatal(err)
	}

	if err := util.InDir(dir, func() error {
		args := []string{
			"ccgo",
			"-DSQLITE_ENABLE_RTREE",
			"speedtest1.c",
			"sqlite3.c",
			"-o", "main.go",
		}
		task := ccgo.NewTask(
			goos,
			goarch,
			args,
			io.Discard,
			io.Discard,
			nil,
		)
		if err = task.Main(); err != nil {
			b.Fatal(err)
		}

		if _, err := shellEcho(10*time.Minute, "go", "build", "-o", "speedtest1", "main.go"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		b.Run("sqlite", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out, err := shellQuiet(10*time.Minute, "./speedtest1")
				if err != nil {
					b.Errorf("err=%v", err)
				}

				if strings.Contains(strings.ToLower(string(out)), "error") {
					b.Errorf("error(s) detected")
				}
			}
		})
		return nil
	}); err != nil {
		b.Fatal(err)
	}
}
