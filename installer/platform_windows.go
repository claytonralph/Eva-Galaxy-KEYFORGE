package main

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

func isReparse(s os.FileInfo) bool {
	a, ok := s.Sys().(*syscall.Win32FileAttributeData)
	return !ok || a.FileAttributes&0x400 != 0
}
func localPath(p string) error {
	v := filepath.VolumeName(p)
	if len(v) != 2 || v[1] != ':' {
		return errors.New("local drive required")
	}
	u, e := syscall.UTF16PtrFromString(v + `\`)
	if e != nil {
		return e
	}
	k := syscall.NewLazyDLL("kernel32.dll")
	r, _, _ := k.NewProc("GetDriveTypeW").Call(uintptr(unsafe.Pointer(u)))
	if r != 3 {
		return errors.New("fixed local drive required")
	}
	return nil
}
func publish(src, dest string) error {
	a, e := syscall.UTF16PtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.UTF16PtrFromString(dest)
	if e != nil {
		return e
	}
	return syscall.MoveFile(a, b)
}
