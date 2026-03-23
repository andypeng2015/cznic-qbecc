package qbecc

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

var (
	optY = flag.String("yes", "", "regexp for must parse")
	optN = flag.String("no", "", "regexp for must not parse")
	optI = flag.String("may", "", "regexp for may or may not parse")
)

func regexps(t testing.TB) (y, n, i *regexp.Regexp) {
	var err error
	if s := *optY; s != "" {
		if y, err = regexp.Compile(s); err != nil {
			t.Fatal(err)
		}
	}
	if s := *optN; s != "" {
		if n, err = regexp.Compile(s); err != nil {
			t.Fatal(err)
		}
	}
	if s := *optI; s != "" {
		if i, err = regexp.Compile(s); err != nil {
			t.Fatal(err)
		}
	}
	return y, n, i
}

func TestParser(t *testing.T) {
	y, n, i := regexps(t)
	var p QBEParser
	for _, path := range flag.Args() {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("FAIL: %v", err)
		}

		base := filepath.Base(path)
		switch _, err := p.Parse(path, src); {
		case (y == nil || y != nil && y.MatchString(base)) && err != nil:
			t.Errorf("%v: unexpected error: %v", path, err)
		case n != nil && n.MatchString(base) && err == nil:
			t.Errorf("%v: unexpected success", path)
		case i != nil && i.MatchString(base) && err != nil:
			// t.Logf("%v: %v", path, err)
		}
	}
	t.Logf("tested files: %v", len(flag.Args()))
}

func BenchmarkParser(b *testing.B) {
	var p QBEParser
	for _, path := range flag.Args() {
		src, err := os.ReadFile(path)
		if err != nil {
			b.Fatalf("FAIL: %v", err)
		}

		b.Run(path, func(b *testing.B) {
			b.ResetTimer()
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				if _, err = p.Parse(path, src); err != nil {
					b.Fatal(err)
				}
			}
			b.SetBytes(int64(len(src)))
		})
	}
}
