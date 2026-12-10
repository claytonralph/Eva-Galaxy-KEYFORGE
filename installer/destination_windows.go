//go:build windows

package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var aclAPI = syscall.NewLazyDLL("advapi32.dll")
var dirAPI = syscall.NewLazyDLL("kernel32.dll")
var getSecurity = aclAPI.NewProc("GetSecurityInfo")
var getACE = aclAPI.NewProc("GetAce")
var equalSID = aclAPI.NewProc("EqualSid")
var isValidSID = aclAPI.NewProc("IsValidSid")
var convertSD = aclAPI.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")

type installGuard struct {
	handles []syscall.Handle
	paths   []string
	strict  []bool
	sid     *syscall.SID
}

func currentSID() (*syscall.SID, error) {
	// Reject impersonation. Caller holds its OS thread for the entire install.
	th, _, _ := dirAPI.NewProc("GetCurrentThread").Call()
	var impersonation syscall.Token
	r, _, e := aclAPI.NewProc("OpenThreadToken").Call(th, 8, 1, uintptr(unsafe.Pointer(&impersonation)))
	if r != 0 {
		impersonation.Close()
		return nil, errors.New("impersonation unsupported")
	}
	if e != syscall.Errno(1008) {
		return nil, errors.New("cannot establish effective token")
	}
	tok, e2 := syscall.OpenCurrentProcessToken()
	if e2 != nil {
		return nil, e2
	}
	defer tok.Close()
	u, e2 := tok.GetTokenUser()
	if e2 != nil {
		return nil, e2
	}
	return u.User.Sid.Copy()
}
func openDir(p string) (syscall.Handle, error) {
	if e := plain(p, true); e != nil {
		return 0, e
	}
	u, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return 0, e
	}
	// Keep read/write sharing, but not delete sharing: prevents renaming a pinned ancestor.
	h, e := syscall.CreateFile(u, 0x20080, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil, syscall.OPEN_EXISTING, 0x02200000, 0)
	if e != nil {
		return 0, e
	}
	var info syscall.ByHandleFileInformation
	if e = syscall.GetFileInformationByHandle(h, &info); e != nil || info.FileAttributes&0x400 != 0 || info.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY == 0 {
		syscall.CloseHandle(h)
		return 0, errors.New("unsafe install directory handle")
	}
	kind, e := syscall.GetFileType(h)
	if e != nil || kind != syscall.FILE_TYPE_DISK {
		syscall.CloseHandle(h)
		return 0, errors.New("non-disk install directory")
	}
	var flags uint32
	var fs [32]uint16
	r, _, _ := dirAPI.NewProc("GetVolumeInformationByHandleW").Call(uintptr(h), 0, 0, 0, 0, uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&fs[0])), uintptr(len(fs)))
	if r == 0 || flags&8 == 0 || syscall.UTF16ToString(fs[:]) != "NTFS" {
		syscall.CloseHandle(h)
		return 0, errors.New("fixed local NTFS with persistent ACLs required")
	}
	return h, nil
}
func (g *installGuard) inspect(h syscall.Handle, p string, strict bool) error {
	var owner, dacl, sd unsafe.Pointer
	r, _, _ := getSecurity.Call(uintptr(h), 1, 5, uintptr(unsafe.Pointer(&owner)), 0, uintptr(unsafe.Pointer(&dacl)), 0, uintptr(unsafe.Pointer(&sd)))
	if sd != nil {
		defer syscall.LocalFree(syscall.Handle(uintptr(sd)))
	}
	if r != 0 || owner == nil || dacl == nil || sd == nil {
		return fmt.Errorf("cannot establish destination ACL: %s", p)
	}
	trustedSIDs := []*syscall.SID{g.sid}
	for _, s := range []string{"S-1-5-18", "S-1-5-32-544"} {
		v, e := syscall.StringToSid(s)
		if e != nil {
			return e
		}
		trustedSIDs = append(trustedSIDs, v)
	}
	// OS-managed ancestors may be owned by the trusted Windows servicing identity.
	if !strict {
		v, e := syscall.StringToSid("S-1-5-80-956008885-3418522649-1831038044-1853292631-2271478464")
		if e != nil {
			return e
		}
		trustedSIDs = append(trustedSIDs, v)
	}
	same := func(p unsafe.Pointer, v *syscall.SID) bool {
		r, _, _ := equalSID.Call(uintptr(p), uintptr(unsafe.Pointer(v)))
		runtime.KeepAlive(v)
		return r != 0
	}
	trusted := func(p unsafe.Pointer) bool {
		for _, v := range trustedSIDs {
			if same(p, v) {
				return true
			}
		}
		return false
	}
	if !trusted(owner) {
		return fmt.Errorf("unsafe install directory owner: %s", p)
	}
	or, e := syscall.StringToSid("S-1-3-4")
	if e != nil {
		return e
	}
	type aclHeader struct {
		Rev, Reserved          byte
		Size, Count, Reserved2 uint16
	}
	a := (*aclHeader)(dacl)
	if a.Size < 8 || a.Count == 0 {
		return errors.New("invalid destination ACL")
	}
	type aceHeader struct {
		Type, Flags byte
		Size        uint16
		Mask        uint32
	}
	// All installation roots and bases forbid other-principal data/attribute writes,
	// creation, deletion and changes to ownership/ACL. Ancestors need only deny
	// replacement/deletion/ACL changes; they may permit creating unrelated children.
	mask := uint32(0x500d0040)
	if strict {
		mask |= 0x116
	}
	for i := uint16(0); i < a.Count; i++ {
		var ace unsafe.Pointer
		r, _, _ := getACE.Call(uintptr(dacl), uintptr(i), uintptr(unsafe.Pointer(&ace)))
		if r == 0 || ace == nil {
			return errors.New("cannot read destination ACE")
		}
		v := (*aceHeader)(ace)
		if v.Size < 8 {
			return errors.New("invalid destination ACE")
		}
		if v.Flags&8 != 0 || v.Type == 1 {
			continue
		}
		if v.Type != 0 || v.Size < 16 {
			return errors.New("unsupported destination ACE")
		}
		ap := unsafe.Add(ace, 8)
		r, _, _ = isValidSID.Call(uintptr(ap))
		if r == 0 {
			return errors.New("invalid destination SID")
		}
		if !trusted(ap) && !same(ap, or) && v.Mask&mask != 0 {
			return fmt.Errorf("unsafe install directory ACL: %s (ACE %d mask 0x%08x)", p, i, v.Mask)
		}
	}
	return nil
}
func guardInstallRoot(path string) (*installGuard, error) {
	if e := plainChain(path); e != nil {
		return nil, e
	}
	sid, e := currentSID()
	if e != nil {
		return nil, e
	}
	g := &installGuard{sid: sid}
	var chain []string
	for p := filepath.Clean(path); ; p = filepath.Dir(p) {
		chain = append(chain, p)
		if filepath.Dir(p) == p {
			break
		}
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if e = g.pin(chain[i], i == 0); e != nil {
			g.close()
			return nil, e
		}
	}
	return g, nil
}
func (g *installGuard) pin(p string, strict bool) error {
	h, e := openDir(p)
	if e != nil {
		return e
	}
	if e = g.inspect(h, p, strict); e != nil {
		syscall.CloseHandle(h)
		return e
	}
	g.handles = append(g.handles, h)
	g.paths = append(g.paths, p)
	g.strict = append(g.strict, strict)
	return nil
}
func (g *installGuard) check(p string, strict bool) error {
	h, e := openDir(p)
	if e != nil {
		return e
	}
	defer syscall.CloseHandle(h)
	return g.inspect(h, p, strict)
}
func (g *installGuard) recheck() error {
	for i, h := range g.handles {
		if e := g.inspect(h, g.paths[i], g.strict[i]); e != nil {
			return e
		}
	}
	return nil
}
func (g *installGuard) close() {
	for i := len(g.handles) - 1; i >= 0; i-- {
		syscall.CloseHandle(g.handles[i])
	}
}
func mkdirPrivate(p string) error {
	sid, e := currentSID()
	if e != nil {
		return e
	}
	s, e := sid.String()
	if e != nil {
		return e
	}
	u, e := syscall.UTF16PtrFromString("O:" + s + "D:P(A;OICI;FA;;;" + s + ")")
	if e != nil {
		return e
	}
	var sd uintptr
	r, _, err := convertSD.Call(uintptr(unsafe.Pointer(u)), 1, uintptr(unsafe.Pointer(&sd)), 0)
	if r == 0 || sd == 0 {
		return fmt.Errorf("private directory descriptor: %v", err)
	}
	defer syscall.LocalFree(syscall.Handle(sd))
	name, e := syscall.UTF16PtrFromString(p)
	if e != nil {
		return e
	}
	sa := syscall.SecurityAttributes{Length: uint32(unsafe.Sizeof(syscall.SecurityAttributes{})), SecurityDescriptor: sd}
	return syscall.CreateDirectory(name, &sa)
}
