//go:build windows

package keyforge

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
)

func TestWindowsProtectedDACL(t *testing.T) {
	d := t.TempDir()
	// The test directory is disposable. Grant inherited read access to Everyone.
	tool := filepath.Join(os.Getenv("SystemRoot"), "System32", "icacls.exe")
	if e := exec.Command(tool, d, "/grant", "*S-1-1-0:(OI)(CI)(RX)").Run(); e != nil {
		t.Fatal("cannot arrange broad inherited read ACL", e)
	}
	p := filepath.Join(d, "private.bin")
	if e := GenerateFile(ctx, "os", 256, p); e != nil {
		t.Fatal(e)
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	sid, e := processSID()
	if e != nil {
		t.Fatal(e)
	}
	u, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		t.Fatal(e)
	}
	h, e := syscall.CreateFile(u, winReadControl, syscall.FILE_SHARE_READ, nil, syscall.OPEN_EXISTING, 0, 0)
	if e != nil {
		t.Fatal(e)
	}
	defer syscall.CloseHandle(h)
	if e = verifyPrivate(h, sid); e != nil {
		t.Fatal(e)
	}
}
func TestWindowsStageCancellation(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "out.bin")
	c, cancel := context.WithCancel(ctx)
	defer cancel()
	e := writeWith(c, p, []byte{1, 2, 3}, func(w io.Writer, b []byte) (int, error) { n, e := w.Write(b); cancel(); return n, e })
	if !errors.Is(e, context.Canceled) {
		t.Fatalf("expected cancellation: %v", e)
	}
	entries, e := os.ReadDir(d)
	if e != nil || len(entries) != 0 {
		t.Fatal("staging residue on cooperative cancellation")
	}
}
func TestWindowsDestinationCollision(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "out.bin")
	e := writeWith(ctx, p, []byte{1, 2, 3}, func(w io.Writer, b []byte) (int, error) {
		if e := os.WriteFile(p, []byte("sentinel"), 0600); e != nil {
			return 0, e
		}
		return w.Write(b)
	})
	if e == nil {
		t.Fatal("publication replaced existing destination")
	}
	b, e := os.ReadFile(p)
	if e != nil || string(b) != "sentinel" {
		t.Fatal("destination altered")
	}
	a, e := os.ReadDir(d)
	if e != nil || len(a) != 1 {
		t.Fatal("staging residue")
	}
}
func TestWindowsPublicReadIsolation(t *testing.T) {
	p := filepath.Join(t.TempDir(), "data.bin")
	if e := os.WriteFile(p, []byte("public"), 0600); e != nil {
		t.Fatal(e)
	}
	f, e := os.OpenFile(p, os.O_WRONLY, 0)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = ReadPublic(p); e == nil {
		f.Close()
		t.Fatal("accepted concurrently open writer")
	}
	if e = f.Close(); e != nil {
		t.Fatal(e)
	}
	b, e := ReadPublic(p)
	if e != nil || string(b) != "public" {
		t.Fatalf("public read: %v", e)
	}
}
func TestWindowsSymlinkPolicy(t *testing.T) {
	d := t.TempDir()
	target := filepath.Join(d, "target")
	if e := os.Mkdir(target, 0700); e != nil {
		t.Fatal(e)
	}
	link := filepath.Join(d, "link")
	if e := os.Symlink(target, link); e != nil {
		t.Skip("symlink creation unavailable")
	}
	if e := GenerateFile(ctx, "os", 256, filepath.Join(link, "key.bin")); e == nil {
		t.Fatal("symlink parent accepted")
	}
	p := filepath.Join(target, "public.bin")
	if e := os.WriteFile(p, []byte("public"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := ReadPublic(filepath.Join(link, "public.bin")); e == nil {
		t.Fatal("symlink parent read accepted")
	}
}

func TestWindowsJunctionPolicy(t *testing.T) {
	d := t.TempDir()
	target := filepath.Join(d, "target")
	if e := os.Mkdir(target, 0700); e != nil {
		t.Fatal(e)
	}
	link := filepath.Join(d, "junction")
	if e := absoluteJunction(link, target); e != nil {
		t.Fatal("native junction fixture unavailable", e)
	}
	defer os.Remove(link)
	if e := GenerateFile(ctx, "os", 256, filepath.Join(link, "key.bin")); e == nil {
		t.Fatal("junction parent accepted")
	}
	p := filepath.Join(target, "key.bin")
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("unexpected output through junction")
	}
}
func TestWindowsPinnedParent(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "parent")
	if e := os.Mkdir(p, 0700); e != nil {
		t.Fatal(e)
	}
	e := writeWith(ctx, filepath.Join(p, "key.bin"), []byte{1, 2, 3}, func(w io.Writer, b []byte) (int, error) {
		if e := os.Rename(p, filepath.Join(d, "moved")); e == nil {
			return 0, errors.New("pinned parent moved")
		}
		return w.Write(b)
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(filepath.Join(p, "key.bin")); e != nil {
		t.Fatal(e)
	}
}
