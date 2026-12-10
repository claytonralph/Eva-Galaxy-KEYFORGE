//go:build windows

package keyforge

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestFinalAbsoluteCrashChild(t *testing.T) {
	mode := os.Getenv("KF_FINAL_MODE")
	if mode == "" {
		return
	}
	d := os.Getenv("KF_FINAL_DIR")
	pause := func() {
		if e := os.WriteFile(filepath.Join(d, "ready"), []byte("ready"), 0600); e != nil {
			os.Exit(3)
		}
		time.Sleep(60 * time.Second)
		os.Exit(4)
	}
	writer := func(w io.Writer, b []byte) (int, error) {
		if mode == "mid" {
			n, e := w.Write(b[:7])
			if e != nil {
				os.Exit(5)
			}
			if e = w.(*os.File).Sync(); e != nil {
				os.Exit(6)
			}
			pause()
			return n, nil
		}
		return w.Write(b)
	}
	after := func() {
		if mode == "renamed" {
			pause()
		}
	}
	if e := writeLifecycle(context.Background(), filepath.Join(d, "out.bin"), []byte("public test data"), writer, after, clearOnClose); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(7)
	}
	os.Exit(8)
}
func TestFinalAbsoluteCrashCampaign(t *testing.T) {
	for i := 0; i < 101; i++ {
		mode := "mid"
		if i == 100 {
			mode = "renamed"
		}
		d := t.TempDir()
		c := exec.Command(os.Args[0], "-test.run=^TestFinalAbsoluteCrashChild$")
		c.Env = append(os.Environ(), "KF_FINAL_MODE="+mode, "KF_FINAL_DIR="+d)
		var log bytes.Buffer
		c.Stdout = &log
		c.Stderr = &log
		if e := c.Start(); e != nil {
			t.Fatal(e)
		}
		deadline := time.Now().Add(8 * time.Second)
		for {
			if _, e := os.Stat(filepath.Join(d, "ready")); e == nil {
				break
			}
			if time.Now().After(deadline) {
				_ = c.Process.Kill()
				_ = c.Wait()
				t.Fatalf("%s fixture not ready: %s", mode, log.String())
			}
			time.Sleep(10 * time.Millisecond)
		}
		if e := c.Process.Kill(); e != nil {
			_ = c.Wait()
			t.Fatal(e)
		}
		if e := c.Wait(); e == nil {
			t.Fatal("not killed")
		}
		if e := os.Remove(filepath.Join(d, "ready")); e != nil {
			t.Fatal(e)
		}
		ls, e := os.ReadDir(d)
		if e != nil || len(ls) != 0 {
			t.Fatalf("%s residue: %v %v", mode, ls, e)
		}
	}
	t.Log("100 mid-write kills and 1 post-rename/pre-retain kill: no named residue")
}
func TestFinalAbsolutePublicationAndFailure(t *testing.T) {
	d := t.TempDir()
	data := []byte("public deterministic fixture")
	w := func(w io.Writer, b []byte) (int, error) { return w.Write(b) }
	for i := 0; i < 1000; i++ {
		p := filepath.Join(d, fmt.Sprintf("out-%d", i))
		if e := writeWith(context.Background(), p, data, w); e != nil {
			t.Fatal(e)
		}
		if b, e := os.ReadFile(p); e != nil || !bytes.Equal(b, data) {
			t.Fatal("bad publication")
		}
		if e := os.Remove(p); e != nil {
			t.Fatal(e)
		}
	}
	called := false
	sentinel := errors.New("injected disposition failure")
	e := writeLifecycle(context.Background(), filepath.Join(d, "failed"), data, w, nil, func(syscall.Handle) error { called = true; return sentinel })
	if !called || !errors.Is(e, sentinel) {
		t.Fatalf("injection not reached: %v", e)
	}
	ls, e := os.ReadDir(d)
	if e != nil || len(ls) != 0 {
		t.Fatal("residue after disposition failure")
	}
	t.Log("1000 publications; injected disposition-clear failure leaves no named output")
}
