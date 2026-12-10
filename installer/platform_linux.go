//go:build linux && amd64

package main

import (
	"errors"
	"os"
	"syscall"
	"unsafe"
)

func isReparse(s os.FileInfo) bool { return s.Mode()&os.ModeSymlink != 0 }
func localPath(p string) error     { return nil } // local qualification only
func publish(src, dest string) error {
	a, e := syscall.BytePtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.BytePtrFromString(dest)
	if e != nil {
		return e
	}
	if _, e = os.Lstat(dest); !os.IsNotExist(e) {
		return errors.New("destination exists")
	}
	const renameat2 = 316
	at := -100
	_, _, errno := syscall.Syscall6(renameat2, uintptr(at), uintptr(unsafe.Pointer(a)), uintptr(at), uintptr(unsafe.Pointer(b)), 1, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
