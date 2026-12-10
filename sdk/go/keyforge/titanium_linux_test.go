//go:build linux

package keyforge

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestPublicFilePolicy(t *testing.T) {
	d := t.TempDir()
	good := filepath.Join(d, "good")
	data := bytes.Repeat([]byte{0x42}, MaxPublicFile)
	if e := os.WriteFile(good, data, 0600); e != nil {
		t.Fatal(e)
	}
	if b, e := ReadPublic(good); e != nil || !bytes.Equal(b, data) {
		t.Fatal("regular bounded input rejected", e)
	}
	large := filepath.Join(d, "large")
	if e := os.WriteFile(large, append(data, 0), 0600); e != nil {
		t.Fatal(e)
	}
	link := filepath.Join(d, "link")
	if e := os.Symlink(good, link); e != nil {
		t.Fatal(e)
	}
	parent := filepath.Join(d, "parent")
	if e := os.Symlink(d, parent); e != nil {
		t.Fatal(e)
	}
	fifo := filepath.Join(d, "fifo")
	if e := syscall.Mkfifo(fifo, 0600); e != nil {
		t.Fatal(e)
	}
	for _, p := range []string{"", d, large, link, filepath.Join(parent, "good"), fifo, "/dev/zero", "/proc/self/status"} {
		t.Run(filepath.Base(p), func(t *testing.T) {
			if _, e := ReadPublic(p); e == nil {
				t.Fatal("unsafe input accepted")
			}
		})
	}
}

func TestPublicFileSubstitution(t *testing.T) {
	d := t.TempDir()
	victim := filepath.Join(d, "victim")
	next := filepath.Join(d, "next")
	secret := filepath.Join(d, "secret")
	if e := os.WriteFile(secret, []byte("not public"), 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(victim, []byte("public"), 0600); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 500; i++ {
			var e error
			if i%2 == 0 {
				e = os.Symlink(secret, next)
			} else {
				e = os.WriteFile(next, []byte("public"), 0600)
			}
			if e == nil {
				e = os.Rename(next, victim)
			}
			if e != nil {
				done <- e
				return
			}
		}
		done <- nil
	}()
	for i := 0; i < 1000; i++ {
		b, e := ReadPublic(victim)
		if e == nil && !bytes.Equal(b, []byte("public")) {
			t.Fatal("path substitution followed")
		}
	}
	if e := <-done; e != nil {
		t.Fatal(e)
	}
}

func TestAnonymousStageNoName(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "out")
	e := writeWith(ctx, p, []byte("public test"), func(w io.Writer, b []byte) (int, error) {
		f := w.(*os.File)
		s, e := f.Stat()
		if e != nil || s.Sys().(*syscall.Stat_t).Nlink != 0 {
			t.Fatal("staging not anonymous")
		}
		if list, e := os.ReadDir(d); e != nil || len(list) != 0 {
			t.Fatal("visible staging")
		}
		return w.Write(b)
	})
	if e != nil {
		t.Fatal(e)
	}
	s, e := os.Stat(p)
	if e != nil || s.Sys().(*syscall.Stat_t).Nlink != 1 {
		t.Fatal("publication link count")
	}
}

// Child writes only a public sentinel, then waits for a forced process death.
func TestTitaniumCrashChild(t *testing.T) {
	if os.Getenv("KEYFORGE_CRASH_CHILD") != "1" {
		return
	}
	d := os.Getenv("KEYFORGE_CRASH_DIR")
	_ = writeWith(context.Background(), filepath.Join(d, "out"), []byte("public crash fixture"), func(w io.Writer, b []byte) (int, error) {
		n, e := w.Write(b)
		if e != nil {
			os.Exit(3)
		}
		if e = w.(*os.File).Sync(); e != nil {
			os.Exit(4)
		}
		if e = os.WriteFile(filepath.Join(d, "ready"), []byte("ready"), 0600); e != nil {
			os.Exit(5)
		}
		time.Sleep(30 * time.Second)
		return n, nil
	})
	os.Exit(6)
}
func TestKilledBeforePublish(t *testing.T) {
	d := t.TempDir()
	cmd := exec.Command(os.Args[0], "-test.run=^TestTitaniumCrashChild$")
	cmd.Env = append(os.Environ(), "KEYFORGE_CRASH_CHILD=1", "KEYFORGE_CRASH_DIR="+d)
	if e := cmd.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = cmd.Process.Kill(); _ = cmd.Wait() }()
	deadline := time.Now().Add(5 * time.Second)
	for {
		if _, e := os.Stat(filepath.Join(d, "ready")); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child never reached staged write")
		}
		time.Sleep(5 * time.Millisecond)
	}
	if e := cmd.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	if e := cmd.Wait(); e == nil {
		t.Fatal("child not killed")
	}
	if e := os.Remove(filepath.Join(d, "ready")); e != nil {
		t.Fatal(e)
	}
	if entries, e := os.ReadDir(d); e != nil || len(entries) != 0 {
		t.Fatal("crash residue or premature output")
	}
}

func TestLinuxPermissionChange(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "out")
	e := writeWith(ctx, p, []byte("public"), func(w io.Writer, b []byte) (int, error) {
		if e := os.Chmod(d, 0777); e != nil {
			t.Fatal(e)
		}
		return w.Write(b)
	})
	if e == nil {
		t.Fatal("changed permissions accepted")
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("unexpected publication")
	}
}

func TestRepeatedGenerationAndDescriptors(t *testing.T) {
	d := t.TempDir()
	before, e := os.ReadDir("/proc/self/fd")
	if e != nil {
		t.Fatal(e)
	}
	for i := 0; i < 192; i++ {
		p := filepath.Join(d, "out")
		bits := []int{256, 512, 1024}[i%3]
		if e = GenerateFile(ctx, "os", bits, p); e != nil {
			t.Fatal(e)
		}
		s, e := os.Stat(p)
		if e != nil || s.Size() != int64(bits/8) || s.Mode().Perm() != 0600 {
			t.Fatal("wrong output")
		}
		if e = os.Remove(p); e != nil {
			t.Fatal(e)
		}
	}
	after, e := os.ReadDir("/proc/self/fd")
	if e != nil || len(after) > len(before) {
		t.Fatalf("descriptor growth %d -> %d", len(before), len(after))
	}
	if list, e := os.ReadDir(d); e != nil || len(list) != 0 {
		t.Fatal("residual output")
	}
	t.Logf("192 file generations, descriptors %d -> %d", len(before), len(after))
}
