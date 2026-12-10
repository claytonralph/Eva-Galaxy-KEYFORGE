//go:build linux

package keyforge

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestLinuxUnsafeDirectory(t *testing.T) {
	d := t.TempDir()
	if e := os.Chmod(d, 0777); e != nil {
		t.Fatal(e)
	}
	if e := GenerateFile(ctx, "os", 256, filepath.Join(d, "key")); e == nil {
		t.Fatal("shared dir accepted")
	}
	if f, _ := os.ReadDir(d); len(f) != 0 {
		t.Fatal("output left")
	}
}
func TestLinuxDirectoryReplacement(t *testing.T) {
	root := t.TempDir()
	d := filepath.Join(root, "original")
	moved := filepath.Join(root, "moved")
	if e := os.Mkdir(d, 0700); e != nil {
		t.Fatal(e)
	}
	e := writeWith(ctx, filepath.Join(d, "key"), []byte{1, 2}, func(w io.Writer, b []byte) (int, error) {
		if e := os.Rename(d, moved); e != nil {
			t.Fatal(e)
		}
		if e := os.Mkdir(d, 0700); e != nil {
			t.Fatal(e)
		}
		return w.Write(b)
	})
	if e == nil {
		t.Fatal("replacement accepted")
	}
	for _, p := range []string{d, moved} {
		if f, _ := os.ReadDir(p); len(f) != 0 {
			t.Fatal("output left", p)
		}
	}
}
func TestLinuxCancellationBeforePublish(t *testing.T) {
	d := t.TempDir()
	c, cancel := context.WithCancel(ctx)
	defer cancel()
	e := writeWith(c, filepath.Join(d, "key"), []byte{1, 2}, func(w io.Writer, b []byte) (int, error) { n, e := w.Write(b); cancel(); return n, e })
	if e == nil {
		t.Fatal("cancel ignored")
	}
	if f, _ := os.ReadDir(d); len(f) != 0 {
		t.Fatal("staging remains")
	}
}
func TestLinuxDestinationRace(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "key")
	e := writeWith(ctx, p, []byte{1, 2}, func(w io.Writer, b []byte) (int, error) {
		if e := os.WriteFile(p, []byte("existing"), 0600); e != nil {
			t.Fatal(e)
		}
		return w.Write(b)
	})
	if e == nil {
		t.Fatal("overwrite")
	}
	b, _ := os.ReadFile(p)
	if string(b) != "existing" {
		t.Fatal("modified")
	}
	if f, _ := os.ReadDir(d); len(f) != 1 {
		t.Fatal("staging remains")
	}
}
