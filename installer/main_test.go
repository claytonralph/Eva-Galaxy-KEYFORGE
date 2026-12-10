package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestInstallAndReject(t *testing.T) {
	d := t.TempDir()
	src := filepath.Join(d, "payload")
	root := filepath.Join(d, "root")
	for _, p := range []string{src, root} {
		if e := os.Mkdir(p, 0700); e != nil {
			t.Fatal(e)
		}
	}
	p := filepath.Join(src, "app.exe")
	if e := os.WriteFile(p, []byte("public fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	m := map[string]string{"app.exe": fmt.Sprintf("%x", sha256.Sum256([]byte("public fixture")))}
	dest, e := install(src, root, m)
	if e != nil {
		t.Fatal(e)
	}
	if e = verify(dest, m); e != nil {
		t.Fatal(e)
	}
	if _, e = install(src, root, m); e == nil {
		t.Fatal("overwrote installation")
	}
	if e = verify(dest, m); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(p, []byte("modified"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = verify(src, m); e == nil {
		t.Fatal("tampering accepted")
	}
	if e = os.WriteFile(p, []byte("public fixture"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(src, "extra"), nil, 0600); e != nil {
		t.Fatal(e)
	}
	if e = verify(src, m); e == nil {
		t.Fatal("extra file accepted")
	}
	if e = os.Remove(filepath.Join(src, "extra")); e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(p); e != nil {
		t.Fatal(e)
	}
	if e = verify(src, m); e == nil {
		t.Fatal("missing file accepted")
	}
}
func TestLinkAndManifest(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "manifest")
	b := []byte(fmt.Sprintf("%064d  ../bad\n", 0))
	if e := os.WriteFile(p, b, 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := loadManifest(p, fmt.Sprintf("%x", sha256.Sum256(b))); e == nil {
		t.Fatal("traversal accepted")
	}
	if _, e := loadManifest(p, "bad"); e == nil {
		t.Fatal("wrong manifest accepted")
	}
	link := filepath.Join(d, "link")
	if e := os.Symlink(p, link); e != nil {
		t.Skip("symlink creation unavailable")
	}
	if e := plain(link, false); e == nil {
		t.Fatal("symlink accepted")
	}
}
