//go:build linux

package keyforge

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"unsafe"
)

// Anchor traversal to directory descriptors. No symlink component is followed.
func openDirectory(path string) (*os.File, error) {
	fd, e := syscall.Open("/", syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_CLOEXEC, 0)
	if e != nil {
		return nil, e
	}
	for _, part := range strings.Split(strings.TrimPrefix(path, "/"), "/") {
		if part == "" {
			continue
		}
		next, err := syscall.Openat(fd, part, syscall.O_RDONLY|syscall.O_DIRECTORY|syscall.O_NOFOLLOW|syscall.O_CLOEXEC, 0)
		syscall.Close(fd)
		if err != nil {
			return nil, err
		}
		fd = next
	}
	return os.NewFile(uintptr(fd), "keyforge-output-directory"), nil
}

// /proc/self/fd is a Linux dependency; fail closed if absent. The final parent
// must belong to this user and cannot be writable by group/other users.
func writeWith(ctx context.Context, path string, b []byte, write func(io.Writer, []byte) (int, error)) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	dest, e := safeDestination(path)
	if e != nil {
		return e
	}
	dir, e := openDirectory(filepath.Dir(dest))
	if e != nil {
		return errors.New("cannot anchor output directory")
	}
	defer dir.Close()
	st, e := dir.Stat()
	if e != nil {
		return errors.New("cannot inspect output directory")
	}
	raw, ok := st.Sys().(*syscall.Stat_t)
	if !ok || raw.Uid != uint32(os.Geteuid()) || st.Mode().Perm()&0022 != 0 {
		return errors.New("output directory must be owned by current user and not group/other writable")
	}
	// Linux O_TMPFILE (020000000 | O_DIRECTORY) creates an unnamed inode.
	// No named fallback: unsupported filesystems reject generation.
	const oTmpfile = 0x410000
	fd, e := syscall.Openat(int(dir.Fd()), ".", syscall.O_RDWR|syscall.O_CLOEXEC|oTmpfile, 0600)
	if e != nil {
		return errors.New("anonymous staging unavailable; no output published")
	}
	f := os.NewFile(uintptr(fd), "keyforge-anonymous-staging")
	defer f.Close()
	if e = f.Chmod(0600); e != nil {
		return errors.New("cannot restrict staging permissions")
	}
	n, e := write(f, b)
	if e != nil || n != len(b) {
		return errors.New("output write failed")
	}
	if e = f.Sync(); e != nil {
		return errors.New("output sync failed")
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	current, e := openDirectory(filepath.Dir(dest))
	if e != nil {
		return errors.New("output directory changed")
	}
	now, e := current.Stat()
	current.Close()
	anchored, e2 := dir.Stat()
	if e != nil || e2 != nil || !os.SameFile(st, now) || anchored.Mode().Perm()&0022 != 0 || anchored.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		return errors.New("output directory changed")
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	// linkat follows only the procfs descriptor symlink; destination is anchored.
	// An unprivileged user can publish O_TMPFILE via procfs without CAP_DAC_READ_SEARCH.
	src := fmt.Sprintf("/proc/self/fd/%d", f.Fd())
	if e = publishAnonymous(src, int(dir.Fd()), filepath.Base(dest)); e != nil {
		return errors.New("exclusive publication failed")
	}
	if e = dir.Sync(); e != nil {
		return errors.New("output published; directory durability uncertain")
	}
	return nil
}

// linkat(AT_FDCWD, procfd, directoryFD, basename, AT_SYMLINK_FOLLOW).
func publishAnonymous(src string, dirfd int, name string) error {
	a, e := syscall.BytePtrFromString(src)
	if e != nil {
		return e
	}
	b, e := syscall.BytePtrFromString(name)
	if e != nil {
		return e
	}
	atFDCWD := -100
	_, _, errno := syscall.Syscall6(syscall.SYS_LINKAT, uintptr(atFDCWD), uintptr(unsafe.Pointer(a)), uintptr(dirfd), uintptr(unsafe.Pointer(b)), 0x400, 0)
	if errno != 0 {
		return errno
	}
	return nil
}
