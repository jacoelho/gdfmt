package format_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/jacoelho/gdfmt/internal/format"
)

// corpus reads the .gd files below the directory that GDFMT_CORPUS names.
func corpus(tb testing.TB) []string {
	tb.Helper()
	root := os.Getenv("GDFMT_CORPUS")
	if root == "" {
		return nil
	}
	var sources []string
	err := filepath.WalkDir(root, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(name) != ".gd" {
			return err
		}
		src, err := os.ReadFile(name)
		sources = append(sources, string(src))
		return err
	})
	if err != nil {
		tb.Fatal(err)
	}
	return sources
}

func BenchmarkCorpus(b *testing.B) {
	sources := corpus(b)
	if len(sources) == 0 {
		b.Skip("GDFMT_CORPUS names no directory with .gd files")
	}
	size := 0
	for _, src := range sources {
		size += len(src)
	}
	b.SetBytes(int64(size))
	b.ReportAllocs()
	for b.Loop() {
		for _, src := range sources {
			if _, err := format.Source(src); err != nil {
				b.Fatal(err)
			}
		}
	}
}
