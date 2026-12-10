//go:build windows

package keyforge

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

// The child uses public deterministic bytes, never generated secret material.
func TestGenesisAbsoluteCrashChild(t *testing.T) {
	if os.Getenv("KF_ABSOLUTE_CHILD") != "1" {
		return
	}
	d := os.Getenv("KF_ABSOLUTE_DIR")
	_ = writeWith(context.Background(), filepath.Join(d, "out.bin"), []byte("public crash fixture"), func(w io.Writer, b []byte) (int, error) {
		n, e := w.Write(b[:7])
		if e != nil {
			os.Exit(3)
		}
		if e = w.(*os.File).Sync(); e != nil {
			os.Exit(4)
		}
		if e = os.WriteFile(filepath.Join(d, "ready"), []byte("ready"), 0600); e != nil {
			os.Exit(5)
		}
		time.Sleep(60 * time.Second)
		return n, nil
	})
	os.Exit(6)
}
func TestGenesisAbsoluteInterruptedPublication(t *testing.T) {
	d := t.TempDir()
	c := exec.Command(os.Args[0], "-test.run=^TestGenesisAbsoluteCrashChild$")
	c.Env = append(os.Environ(), "KF_ABSOLUTE_CHILD=1", "KF_ABSOLUTE_DIR="+d)
	if e := c.Start(); e != nil {
		t.Fatal(e)
	}
	defer func() { _ = c.Process.Kill(); _ = c.Wait() }()
	deadline := time.Now().Add(15 * time.Second)
	for {
		if _, e := os.Stat(filepath.Join(d, "ready")); e == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("child did not reach partial stage")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if e := c.Process.Kill(); e != nil {
		t.Fatal(e)
	}
	if e := c.Wait(); e == nil {
		t.Fatal("child not killed")
	}
	if _, e := os.Lstat(filepath.Join(d, "out.bin")); !os.IsNotExist(e) {
		t.Fatal("partial output published")
	}
	if e := os.Remove(filepath.Join(d, "ready")); e != nil {
		t.Fatal(e)
	}
	ls, e := os.ReadDir(d)
	if e != nil || len(ls) != 0 {
		t.Fatal("crash residue present")
	}
	t.Log("forced termination leaves no named residue; no power-loss claim")
}

// Create a real NTFS junction via the filesystem API, without PowerShell or shell quoting.
func absoluteJunction(link, target string) error {
	if e := os.Mkdir(link, 0700); e != nil {
		return e
	}
	u, e := syscall.UTF16PtrFromString(link)
	if e != nil {
		return e
	}
	h, e := syscall.CreateFile(u, syscall.GENERIC_WRITE, 0, nil, syscall.OPEN_EXISTING, 0x02200000, 0)
	if e != nil {
		return e
	}
	defer syscall.CloseHandle(h)
	sub, e := syscall.UTF16FromString(`\??\` + target)
	if e != nil {
		return e
	}
	print, e := syscall.UTF16FromString(target)
	if e != nil {
		return e
	}
	data := make([]byte, 16+2*(len(sub)+len(print)))
	put16 := func(i int, v uint16) { data[i] = byte(v); data[i+1] = byte(v >> 8) }
	data[0] = 3
	data[3] = 0xa0
	put16(4, uint16(len(data)-8))
	put16(10, uint16(2*(len(sub)-1)))
	put16(12, uint16(2*len(sub)))
	put16(14, uint16(2*(len(print)-1)))
	for i, v := range append(sub, print...) {
		put16(16+2*i, v)
	}
	var n uint32
	return syscall.DeviceIoControl(h, 0x000900a4, &data[0], uint32(len(data)), nil, 0, &n, nil)
}
func TestGenesisAbsoluteJunctionAndPinnedRename(t *testing.T) {
	d := t.TempDir()
	target := filepath.Join(d, "target")
	p := filepath.Join(d, "parent")
	j := filepath.Join(d, "junction")
	for _, x := range []string{target, p} {
		if e := os.Mkdir(x, 0700); e != nil {
			t.Fatal(e)
		}
	}
	if e := absoluteJunction(j, target); e != nil {
		t.Fatal("native junction fixture unavailable", e)
	}
	defer os.Remove(j)
	if e := GenerateFile(context.Background(), "os", 256, filepath.Join(j, "out.bin")); e == nil {
		t.Fatal("junction write accepted")
	}
	if _, e := os.Lstat(filepath.Join(target, "out.bin")); !os.IsNotExist(e) {
		t.Fatal("redirected output")
	}
	if e := os.WriteFile(filepath.Join(target, "public.bin"), []byte("public"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := ReadPublic(filepath.Join(j, "public.bin")); e == nil {
		t.Fatal("junction read accepted")
	}
	// Attack is concurrent with an actual staged write, not a mock.
	e := writeWith(context.Background(), filepath.Join(p, "out.bin"), []byte("public"), func(w io.Writer, b []byte) (int, error) {
		done := make(chan error, 1)
		go func() { done <- os.Rename(p, filepath.Join(d, "moved")) }()
		if e := <-done; e == nil {
			return 0, os.ErrInvalid
		}
		return w.Write(b)
	})
	if e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(p, "out.bin"))
	if e != nil || !bytes.Equal(b, []byte("public")) {
		t.Fatal("intact pinned output missing")
	}
	t.Log("static junction read/write rejected; concurrent parent rename denied during staged write")
}

// Run only on a disposable native Windows VM with a second existing standard
// account and a trusted, traversable shared root. No accounts are created here.
// A positive control is mandatory: inability to reach the directory is not a pass.
func TestGenesisAbsoluteMultiAccount(t *testing.T) {
	user, password, domain, root := os.Getenv("KF_SECOND_USER"), os.Getenv("KF_SECOND_PASSWORD"), os.Getenv("KF_SECOND_DOMAIN"), os.Getenv("KF_SHARED_ROOT")
	if user == "" || password == "" || root == "" {
		t.Fatal("NOT QUALIFIED: second standard account and shared root required")
	}
	if domain == "" {
		domain = "."
	}
	if !filepath.IsAbs(root) {
		t.Fatal("shared root must be absolute")
	}
	d, e := os.MkdirTemp(root, "kf-absolute-acl-")
	if e != nil {
		t.Fatal("cannot create disposable shared fixture")
	}
	defer os.RemoveAll(d)
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	owner, e := processSID()
	if e != nil {
		t.Fatal(e)
	}
	u, e := syscall.UTF16FromString(user)
	if e != nil {
		t.Fatal("invalid second account")
	}
	pw, e := syscall.UTF16FromString(password)
	if e != nil {
		t.Fatal("invalid password")
	}
	dm, e := syscall.UTF16FromString(domain)
	if e != nil {
		t.Fatal("invalid domain")
	}
	var tok syscall.Token
	logon := adv.NewProc("LogonUserW")
	r, _, err := logon.Call(uintptr(unsafe.Pointer(&u[0])), uintptr(unsafe.Pointer(&dm[0])), uintptr(unsafe.Pointer(&pw[0])), 2, 0, uintptr(unsafe.Pointer(&tok)))
	clear(pw)
	runtime.KeepAlive(u)
	runtime.KeepAlive(dm)
	if r == 0 {
		t.Fatalf("secondary logon unavailable: %v", err)
	}
	defer tok.Close()
	tokenUser, e := tok.GetTokenUser()
	if e != nil {
		t.Fatal("cannot inspect secondary token")
	}
	other := tokenUser.User.Sid
	same, _, _ := equalSid.Call(uintptr(unsafe.Pointer(owner)), uintptr(unsafe.Pointer(other)))
	if same != 0 {
		t.Fatal("second account is not distinct")
	}
	sidText, e := other.String()
	if e != nil {
		t.Fatal("cannot establish secondary SID")
	}
	// Resolve trusted system executable through the OS API, not SystemRoot env.
	var system [32768]uint16
	getSystem := kernel.NewProc("GetSystemDirectoryW")
	n, _, _ := getSystem.Call(uintptr(unsafe.Pointer(&system[0])), uintptr(len(system)))
	if n == 0 || n >= uintptr(len(system)) {
		t.Fatal("cannot locate system directory")
	}
	icacls := filepath.Join(syscall.UTF16ToString(system[:]), "icacls.exe")
	if e = exec.Command(icacls, d, "/grant", "*"+sidText+":(OI)(CI)(M)", "*S-1-3-4:(OI)(CI)(F)").Run(); e != nil {
		t.Fatal("cannot grant fixture account access")
	}
	control := filepath.Join(d, "control.bin")
	unsafePath := filepath.Join(d, "unsafe.bin")
	called := false
	if e = writeWith(context.Background(), unsafePath, []byte("public unsafe fixture"), func(w io.Writer, b []byte) (int, error) { called = true; return w.Write(b) }); e == nil || called {
		t.Fatal("shared DELETE_CHILD destination not rejected before writing")
	}
	if _, e = os.Stat(unsafePath); !os.IsNotExist(e) {
		t.Fatal("unsafe publication residue")
	}
	safe := filepath.Join(d, "secure")
	if e = os.Mkdir(safe, 0700); e != nil {
		t.Fatal(e)
	}
	own, e := owner.String()
	if e != nil {
		t.Fatal(e)
	}
	if e = exec.Command(icacls, safe, "/inheritance:r", "/grant:r", "*"+own+":(OI)(CI)(F)", "*"+sidText+":(OI)(CI)(RX)", "*S-1-3-4:(OI)(CI)(F)").Run(); e != nil {
		t.Fatal("cannot establish disposable safe directory")
	}
	private := filepath.Join(safe, "private.bin")
	privateDeleteTarget := filepath.Join(safe, "private-delete.bin")
	if e = os.WriteFile(control, []byte("public control"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = writeWith(context.Background(), private, []byte("public private fixture"), func(w io.Writer, b []byte) (int, error) { return w.Write(b) }); e != nil {
		t.Fatal(e)
	}
	if e = writeWith(context.Background(), privateDeleteTarget, []byte("public delete fixture"), func(w io.Writer, b []byte) (int, error) { return w.Write(b) }); e != nil {
		t.Fatal(e)
	}
	// Probe parent FILE_DELETE_CHILD separately; do not change the inherited ACL.
	// Each destructive operation has its own fixture to avoid cascading failures.
	impersonate := adv.NewProc("ImpersonateLoggedOnUser")
	revert := adv.NewProc("RevertToSelf")
	r, _, err = impersonate.Call(uintptr(tok))
	if r == 0 {
		t.Fatalf("cannot impersonate secondary token: %v", err)
	}
	open := func(p string, access uint32) error {
		v, e := syscall.UTF16PtrFromString(p)
		if e != nil {
			return e
		}
		h, e := syscall.CreateFile(v, access, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, winOpenReparse, 0)
		if e == nil {
			e = syscall.CloseHandle(h)
		}
		return e
	}
	var controlRead, controlWrite, privateRead, privateWrite, parentDeleteChild error
	var controlDelete, controlRename, privateDelete, privateRename, privateDAC, privateOwner error
	func() {
		defer func() {
			if r, _, _ := revert.Call(); r == 0 {
				os.Exit(97)
			}
		}()
		controlRead = open(control, syscall.GENERIC_READ)
		controlWrite = open(control, syscall.GENERIC_WRITE)
		privateRead = open(private, syscall.GENERIC_READ)
		privateWrite = open(private, syscall.GENERIC_WRITE)
		parentName, e := syscall.UTF16PtrFromString(safe)
		if e != nil {
			t.Fatal(e)
		}
		ph, e := syscall.CreateFile(parentName, 0x40, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE|syscall.FILE_SHARE_DELETE, nil, syscall.OPEN_EXISTING, 0x02200000, 0)
		parentDeleteChild = e
		if e == nil {
			if e = syscall.CloseHandle(ph); e != nil {
				t.Fatal(e)
			}
		}
		privateDAC = open(private, 0x40000)
		privateOwner = open(private, 0x80000)
		controlRename = os.Rename(control, control+".renamed")
		controlDelete = os.Remove(control + ".renamed")
		privateRename = os.Rename(private, private+".renamed")
		privateDelete = os.Remove(privateDeleteTarget)
	}()
	t.Logf("ACL operation results: control-read=%v control-write=%v control-rename=%v control-delete=%v private-read=%v private-write=%v private-rename=%v private-delete=%v private-WRITE_DAC=%v private-WRITE_OWNER=%v parent-DELETE_CHILD=%v", controlRead, controlWrite, controlRename, controlDelete, privateRead, privateWrite, privateRename, privateDelete, privateDAC, privateOwner, parentDeleteChild)
	runtime.KeepAlive(tokenUser)
	runtime.KeepAlive(owner)
	if controlRead != nil || controlWrite != nil {
		t.Fatal("secondary positive control did not have read and write access")
	}
	if privateRead != syscall.ERROR_ACCESS_DENIED || privateWrite != syscall.ERROR_ACCESS_DENIED {
		t.Fatal("expected actual access-denied result for both private opens")
	}
	if controlRename != nil || controlDelete != nil {
		t.Fatal("rename/delete positive controls failed")
	}
	if !os.IsPermission(privateRename) || !os.IsPermission(privateDelete) || privateDAC != syscall.ERROR_ACCESS_DENIED || privateOwner != syscall.ERROR_ACCESS_DENIED || parentDeleteChild != syscall.ERROR_ACCESS_DENIED {
		t.Fatal("private rename/delete/DAC/owner not denied")
	}
	if b, e := os.ReadFile(private); e != nil || !bytes.Equal(b, []byte("public private fixture")) {
		t.Fatal("private data altered")
	}
	if b, e := os.ReadFile(privateDeleteTarget); e != nil || !bytes.Equal(b, []byte("public delete fixture")) {
		t.Fatal("delete target altered")
	}
	t.Log("distinct account: read/write/rename/delete controls allowed; private read/write/rename/delete/DAC/owner denied")
}
