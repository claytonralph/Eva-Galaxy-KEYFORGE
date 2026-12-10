//go:build linux

package keyforge

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// ReadPublic reads only bounded, explicitly public regular files. O_PATH opens
// the inode without device/FIFO read side effects; the data open is via procfs.
// This is not a snapshot of a concurrently writable file.
func ReadPublic(path string) ([]byte, error) {
	if path == "" {
		return nil, errors.New("invalid public file")
	}
	abs, e := filepath.Abs(path)
	if e != nil {
		return nil, errors.New("invalid public file")
	}
	dir, e := openDirectory(filepath.Dir(abs))
	if e != nil {
		return nil, errors.New("cannot anchor public directory")
	}
	defer dir.Close()
	const oPath = 0x200000
	fd, e := syscall.Openat(int(dir.Fd()), filepath.Base(abs), oPath|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, errors.New("cannot open public file")
	}
	anchor := os.NewFile(uintptr(fd), "public-inode")
	defer anchor.Close()
	before, e := anchor.Stat()
	if e != nil || !before.Mode().IsRegular() || before.Size() > MaxPublicFile {
		return nil, errors.New("invalid public file")
	}
	f, e := os.Open(fmt.Sprintf("/proc/self/fd/%d", fd))
	if e != nil {
		return nil, errors.New("cannot read public file")
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !os.SameFile(before, opened) {
		return nil, errors.New("public file changed")
	}
	b, e := io.ReadAll(io.LimitReader(f, MaxPublicFile+1))
	if e != nil || len(b) > MaxPublicFile {
		return nil, errors.New("public file too large or unreadable")
	}
	after, e := f.Stat()
	if e != nil || !os.SameFile(before, after) || int64(len(b)) != before.Size() || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) || before.Sys().(*syscall.Stat_t).Ctim != after.Sys().(*syscall.Stat_t).Ctim {
		return nil, errors.New("public file changed during read")
	}
	return b, nil
}
