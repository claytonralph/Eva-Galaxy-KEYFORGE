//go:build windows

package keyforge

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	nt            = syscall.NewLazyDLL("ntdll.dll")
	ntCreate      = nt.NewProc("NtCreateFile")
	ntSet         = nt.NewProc("NtSetInformationFile")
	kernel        = syscall.NewLazyDLL("kernel32.dll")
	driveType     = kernel.NewProc("GetDriveTypeW")
	volumeInfo    = kernel.NewProc("GetVolumeInformationByHandleW")
	currentThread = kernel.NewProc("GetCurrentThread")
	adv           = syscall.NewLazyDLL("advapi32.dll")
	convertSD     = adv.NewProc("ConvertStringSecurityDescriptorToSecurityDescriptorW")
	securityInfo  = adv.NewProc("GetSecurityInfo")
	sdControl     = adv.NewProc("GetSecurityDescriptorControl")
	getAce        = adv.NewProc("GetAce")
	equalSid      = adv.NewProc("EqualSid")
	threadToken   = adv.NewProc("OpenThreadToken")
)

const (
	winSync         = 0x100000
	winReadAttrs    = 0x80
	winReadControl  = 0x20000
	winDelete       = 0x10000
	winAll          = 0x1f01ff
	winDirectory    = 0x1
	winNonDirectory = 0x40
	winSyncIO       = 0x20
	winOpenReparse  = 0x200000
	winFileOpen     = 1
	winFileCreate   = 2
	winReparseAttr  = 0x400
)

type ntName struct {
	Length, Capacity uint16
	Buffer           *uint16
}
type ntObject struct {
	Size     uint32
	Root     syscall.Handle
	Name     *ntName
	Flags    uint32
	Security uintptr
	QoS      uintptr
}
type ntIO struct{ Status, Information uintptr }

func ntError(op string, status uintptr) error {
	return fmt.Errorf("%s: NTSTATUS 0x%08x", op, uint32(status))
}

// Exactly one validated component, never an absolute NT path. No fallback on
// old systems lacking OBJ_DONT_REPARSE. Synchronous handles only.
func relativeOpen(parent syscall.Handle, leaf string, access, share, disposition, options uint32, sd uintptr) (syscall.Handle, error) {
	drive, parts, e := windowsPathParts(leaf)
	if e != nil || drive != "" || len(parts) != 1 {
		return 0, errors.New("invalid relative component")
	}
	u, e := syscall.UTF16FromString(leaf)
	if e != nil {
		return 0, e
	}
	name := ntName{uint16((len(u) - 1) * 2), uint16(len(u) * 2), &u[0]}
	obj := ntObject{Root: parent, Name: &name, Flags: 0x1040, Security: sd}
	obj.Size = uint32(unsafe.Sizeof(obj))
	var h syscall.Handle
	var ios ntIO
	r, _, _ := ntCreate.Call(uintptr(unsafe.Pointer(&h)), uintptr(access|winSync), uintptr(unsafe.Pointer(&obj)), uintptr(unsafe.Pointer(&ios)), 0, 0x80, uintptr(share), uintptr(disposition), uintptr(options|winSyncIO|winOpenReparse), 0, 0)
	runtime.KeepAlive(u)
	runtime.KeepAlive(name)
	runtime.KeepAlive(obj)
	if uint32(r) != 0 {
		return 0, ntError("relative open", r)
	}
	return h, nil
}
func inspectHandle(h syscall.Handle, dir bool) error {
	var i syscall.ByHandleFileInformation
	if e := syscall.GetFileInformationByHandle(h, &i); e != nil {
		return e
	}
	kind, e := syscall.GetFileType(h)
	if e != nil || kind != syscall.FILE_TYPE_DISK || i.FileAttributes&winReparseAttr != 0 || (i.FileAttributes&syscall.FILE_ATTRIBUTE_DIRECTORY != 0) != dir {
		return errors.New("nonlocal, reparse or wrong file type")
	}
	return nil
}

type pinnedDirectory struct {
	handles []syscall.Handle
	leaf    string
}

func (d *pinnedDirectory) close() {
	for i := len(d.handles) - 1; i >= 0; i-- {
		syscall.CloseHandle(d.handles[i])
	}
}
func (d *pinnedDirectory) handle() syscall.Handle { return d.handles[len(d.handles)-1] }
func pinWindowsParent(path string, output bool) (*pinnedDirectory, error) {
	if _, _, e := windowsPathParts(path); e != nil {
		return nil, e
	}
	abs, e := filepath.Abs(path)
	if e != nil {
		return nil, e
	}
	drive, parts, e := windowsPathParts(abs)
	if e != nil || drive == "" {
		return nil, errors.New("local absolute drive required")
	}
	root, _ := syscall.UTF16PtrFromString(drive + `\`)
	t, _, _ := driveType.Call(uintptr(unsafe.Pointer(root)))
	if t != 3 {
		return nil, errors.New("fixed local NTFS drive required")
	}
	share := uint32(syscall.FILE_SHARE_READ | syscall.FILE_SHARE_WRITE)
	access := uint32(winReadAttrs | 0x20 | winSync)
	if output && len(parts) == 1 {
		access |= 2 | winReadControl
	}
	h, e := syscall.CreateFile(root, access, share, nil, syscall.OPEN_EXISTING, 0x02200000, 0)
	if e != nil {
		return nil, e
	}
	d := &pinnedDirectory{handles: []syscall.Handle{h}, leaf: parts[len(parts)-1]}
	ok := false
	defer func() {
		if !ok {
			d.close()
		}
	}()
	if e = inspectHandle(h, true); e != nil {
		return nil, e
	}
	var flags uint32
	var fs [32]uint16
	r, _, _ := volumeInfo.Call(uintptr(h), 0, 0, 0, 0, uintptr(unsafe.Pointer(&flags)), uintptr(unsafe.Pointer(&fs[0])), uintptr(len(fs)))
	if r == 0 || flags&8 == 0 || syscall.UTF16ToString(fs[:]) != "NTFS" {
		return nil, errors.New("NTFS persistent ACLs required")
	}
	for i, p := range parts[:len(parts)-1] {
		access = winReadAttrs | 0x20
		if output && i == len(parts)-2 {
			access |= 2 | winReadControl
		}
		h, e = relativeOpen(d.handle(), p, access, share, winFileOpen, winDirectory, 0)
		if e != nil {
			return nil, e
		}
		d.handles = append(d.handles, h)
		if e = inspectHandle(h, true); e != nil {
			return nil, e
		}
	}
	ok = true
	return d, nil
}

// Caller locks the OS thread. Refuse impersonation rather than silently using
// a process SID that differs from the effective token.
func processSID() (*syscall.SID, error) {
	th, _, _ := currentThread.Call()
	var tok syscall.Token
	r, _, e := threadToken.Call(th, 8, 1, uintptr(unsafe.Pointer(&tok)))
	if r != 0 {
		tok.Close()
		return nil, errors.New("impersonation unsupported")
	}
	if e != syscall.Errno(1008) {
		return nil, errors.New("cannot establish effective token")
	}
	token, e2 := syscall.OpenCurrentProcessToken()
	if e2 != nil {
		return nil, e2
	}
	defer token.Close()
	u, e2 := token.GetTokenUser()
	if e2 != nil {
		return nil, e2
	}
	return u.User.Sid.Copy()
}
func privateSD(sid *syscall.SID) (uintptr, error) {
	s, e := sid.String()
	if e != nil {
		return 0, e
	}
	p, e := syscall.UTF16PtrFromString("O:" + s + "D:P(A;;FA;;;" + s + ")")
	if e != nil {
		return 0, e
	}
	var sd uintptr
	r, _, err := convertSD.Call(uintptr(unsafe.Pointer(p)), 1, uintptr(unsafe.Pointer(&sd)), 0)
	if r == 0 || sd == 0 {
		return 0, fmt.Errorf("private security descriptor: %v", err)
	}
	return sd, nil
}

// Verify the actual handle's owner, protected DACL and sole full-control ACE
// before writing any secret bytes. Reject inherited or unexpected ACLs.
func verifyPrivate(h syscall.Handle, sid *syscall.SID) error {
	var owner, dacl, sd unsafe.Pointer
	r, _, _ := securityInfo.Call(uintptr(h), 1, 5, uintptr(unsafe.Pointer(&owner)), 0, uintptr(unsafe.Pointer(&dacl)), 0, uintptr(unsafe.Pointer(&sd)))
	if sd != nil {
		defer syscall.LocalFree(syscall.Handle(uintptr(sd)))
	}
	if r != 0 || owner == nil || dacl == nil || sd == nil {
		return errors.New("cannot read output ACL")
	}
	var control uint16
	var revision uint32
	r, _, _ = sdControl.Call(uintptr(sd), uintptr(unsafe.Pointer(&control)), uintptr(unsafe.Pointer(&revision)))
	if r == 0 || control&0x1004 != 0x1004 {
		return errors.New("output DACL not protected and present")
	}
	same, _, _ := equalSid.Call(uintptr(owner), uintptr(unsafe.Pointer(sid)))
	if same == 0 {
		return errors.New("unexpected output owner")
	}
	type aclHeader struct {
		Rev, Reserved          byte
		Size, Count, Reserved2 uint16
	}
	a := (*aclHeader)(dacl)
	if a.Count != 1 || a.Size < 20 {
		return errors.New("unexpected ACL count")
	}
	var ace unsafe.Pointer
	r, _, _ = getAce.Call(uintptr(dacl), 0, uintptr(unsafe.Pointer(&ace)))
	if r == 0 || ace == nil {
		return errors.New("cannot read output ACE")
	}
	type aceHeader struct {
		Type, Flags byte
		Size        uint16
		Mask        uint32
	}
	v := (*aceHeader)(ace)
	if v.Type != 0 || v.Flags != 0 || v.Mask != winAll || int(v.Size) != 8+sid.Len() {
		return errors.New("unexpected output ACE")
	}
	same, _, _ = equalSid.Call(uintptr(unsafe.Add(ace, 8)), uintptr(unsafe.Pointer(sid)))
	runtime.KeepAlive(sid)
	if same == 0 {
		return errors.New("unexpected ACL principal")
	}
	return nil
}

// Reject a parent that grants another principal deletion or ACL-changing
// rights. SYSTEM and local Administrators are within the trusted OS boundary.
// This does not change the directory or promise its pathname survives moves
// after publication; it protects the file against untrusted parent delete-child.
func verifyOutputParent(h syscall.Handle, sid *syscall.SID) error {
	var owner, dacl, sd unsafe.Pointer
	r, _, _ := securityInfo.Call(uintptr(h), 1, 5, uintptr(unsafe.Pointer(&owner)), 0, uintptr(unsafe.Pointer(&dacl)), 0, uintptr(unsafe.Pointer(&sd)))
	if sd != nil {
		defer syscall.LocalFree(syscall.Handle(uintptr(sd)))
	}
	if r != 0 || owner == nil || dacl == nil || sd == nil {
		return errors.New("cannot establish safe output directory ACL")
	}
	system, e := syscall.StringToSid("S-1-5-18")
	if e != nil {
		return e
	}
	admins, e := syscall.StringToSid("S-1-5-32-544")
	if e != nil {
		return e
	}
	trusted := func(p unsafe.Pointer) bool {
		for _, v := range []*syscall.SID{sid, system, admins} {
			same, _, _ := equalSid.Call(uintptr(p), uintptr(unsafe.Pointer(v)))
			runtime.KeepAlive(v)
			if same != 0 {
				return true
			}
		}
		return false
	}
	if !trusted(owner) {
		return errors.New("unsafe output directory owner")
	}
	// OWNER RIGHTS denotes the actual owner, already checked above. Never
	// add this placeholder to the trusted actual-owner set.
	ownerRights, e := syscall.StringToSid("S-1-3-4")
	if e != nil {
		return e
	}
	type aclHeader struct {
		Rev, Reserved          byte
		Size, Count, Reserved2 uint16
	}
	a := (*aclHeader)(dacl)
	if a.Size < 8 || a.Count == 0 {
		return errors.New("invalid output directory ACL")
	}
	type aceHeader struct {
		Type, Flags byte
		Size        uint16
		Mask        uint32
	}
	validSid := adv.NewProc("IsValidSid")
	for i := uint16(0); i < a.Count; i++ {
		var ace unsafe.Pointer
		r, _, _ := getAce.Call(uintptr(dacl), uintptr(i), uintptr(unsafe.Pointer(&ace)))
		if r == 0 || ace == nil {
			return errors.New("cannot read output directory ACE")
		}
		v := (*aceHeader)(ace)
		if v.Size < 8 {
			return errors.New("invalid output directory ACE")
		}
		if v.Flags&8 != 0 {
			continue
		}
		if v.Type == 1 {
			continue
		}
		if v.Type != 0 || v.Size < 16 {
			return errors.New("unsupported output directory ACE")
		}
		ap := unsafe.Add(ace, 8)
		r, _, _ = validSid.Call(uintptr(ap))
		if r == 0 {
			return errors.New("invalid output directory SID")
		}
		// Reject DELETE_CHILD, WRITE_DAC, WRITE_OWNER and generic all/write.
		sameOwnerRights, _, _ := equalSid.Call(uintptr(ap), uintptr(unsafe.Pointer(ownerRights)))
		runtime.KeepAlive(ownerRights)
		if !trusted(ap) && sameOwnerRights == 0 && v.Mask&0x500c0040 != 0 {
			return errors.New("unsafe output directory: use a private directory without shared deletion or ACL rights")
		}
	}
	return nil
}
func setNT(h syscall.Handle, info unsafe.Pointer, size uintptr, class uint32) error {
	var ios ntIO
	r, _, _ := ntSet.Call(uintptr(h), uintptr(unsafe.Pointer(&ios)), uintptr(info), size, uintptr(class))
	if uint32(r) != 0 {
		return ntError("file information", r)
	}
	return nil
}
func discardStage(h syscall.Handle) error {
	yes := byte(1)
	return setNT(h, unsafe.Pointer(&yes), 1, 13)
}
func renameStage(h, parent syscall.Handle, leaf string) error {
	u, e := syscall.UTF16FromString(leaf)
	if e != nil || len(u) > 256 {
		return errors.New("invalid publication filename")
	}
	type renameInfo struct {
		Replace uint32
		Parent  syscall.Handle
		Length  uint32
		Name    [256]uint16
	}
	x := renameInfo{Parent: parent, Length: uint32((len(u) - 1) * 2)}
	copy(x.Name[:], u)
	// FileRenameInformation, ReplaceIfExists=FALSE; same pinned parent.
	return setNT(h, unsafe.Pointer(&x), unsafe.Sizeof(x), 10)
}

// Hooks are private test seams; production always uses the real disposition API.
func writeWith(ctx context.Context, path string, b []byte, write func(io.Writer, []byte) (int, error)) error {
	return writeLifecycle(ctx, path, b, write, nil, clearOnClose)
}
func clearOnClose(h syscall.Handle) error {
	flags := uint32(8) // FileDispositionInformationEx: ON_CLOSE, without DELETE.
	return setNT(h, unsafe.Pointer(&flags), 4, 64)
}
func writeLifecycle(ctx context.Context, path string, b []byte, write func(io.Writer, []byte) (int, error), afterRename func(), retain func(syscall.Handle) error) (err error) {
	if err = ctx.Err(); err != nil {
		return err
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	sid, err := processSID()
	if err != nil {
		return err
	}
	sd, err := privateSD(sid)
	if err != nil {
		return err
	}
	defer syscall.LocalFree(syscall.Handle(sd))
	d, err := pinWindowsParent(path, true)
	if err != nil {
		return err
	}
	defer d.close()
	if err = verifyOutputParent(d.handle(), sid); err != nil {
		return err
	}
	var tag [16]byte
	if _, err = rand.Read(tag[:]); err != nil {
		return err
	}
	h, err := relativeOpen(d.handle(), ".keyforge-staging-"+hex.EncodeToString(tag[:]), winAll, 0, winFileCreate, winNonDirectory|0x1000, sd)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(h), "keyforge-private-stage")
	published := false
	defer func() {
		if !published {
			if e := discardStage(h); e != nil {
				err = errors.Join(err, errors.New("private staging cleanup failed"))
			}
		}
		if e := f.Close(); e != nil {
			err = errors.Join(err, e)
		}
	}()
	if err = inspectHandle(h, false); err != nil {
		return err
	}
	if err = verifyPrivate(h, sid); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	n, e := write(f, b)
	if e != nil || n != len(b) {
		return errors.New("output write failed")
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if err = verifyPrivate(h, sid); err != nil {
		return err
	}
	if err = ctx.Err(); err != nil {
		return err
	}
	if err = renameStage(h, d.handle(), d.leaf); err != nil {
		return err
	}
	if err = verifyPrivate(h, sid); err != nil {
		return err
	}
	// The complete file has its final name but is still delete-on-close.
	if afterRename != nil {
		afterRename()
	}
	if err = verifyOutputParent(d.handle(), sid); err != nil {
		return err
	}
	if err = retain(h); err != nil {
		return err
	}
	published = true
	return nil
}

// Read public regular local NTFS files from a pinned parent. Deny new write
// and delete opens while reading; memory-mapped mutations are not excluded.
func ReadPublic(path string) ([]byte, error) {
	d, e := pinWindowsParent(path, false)
	if e != nil {
		return nil, e
	}
	defer d.close()
	h, e := relativeOpen(d.handle(), d.leaf, 0x120089, syscall.FILE_SHARE_READ, winFileOpen, winNonDirectory, 0)
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(h), "public-file")
	defer f.Close()
	if e = inspectHandle(h, false); e != nil {
		return nil, e
	}
	before, e := f.Stat()
	if e != nil || !before.Mode().IsRegular() || before.Size() > MaxPublicFile {
		return nil, errors.New("invalid public file")
	}
	b, e := io.ReadAll(io.LimitReader(f, MaxPublicFile+1))
	if e != nil || len(b) > MaxPublicFile {
		return nil, errors.New("public file too large or unreadable")
	}
	after, e := f.Stat()
	if e != nil || int64(len(b)) != before.Size() || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return nil, errors.New("public file changed")
	}
	return b, nil
}
