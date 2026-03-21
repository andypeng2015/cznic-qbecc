// Copyright 2026 The qbecc Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build linux && (amd64 || arm64)

package qbecc // import "modernc.org/qbecc/lib"

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"modernc.org/ccgo/v4/lib"
	"modernc.org/ccorpus2"
	"modernc.org/fileutil"
	util "modernc.org/fileutil/ccgo"
	"modernc.org/quickjs"
)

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
			goOut, err := shell(timeout, "go", "build", "-o", ccgoBin, "./"+dir)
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

		if _, err := shellEcho(timeout, "go", "build", "-o", "speedtest1", "main.go"); err != nil {
			return fmt.Errorf("FAIL err=%v", err)
		}

		b.Run("sqlite", func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				out, err := shellQuiet(timeout, "./speedtest1")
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
