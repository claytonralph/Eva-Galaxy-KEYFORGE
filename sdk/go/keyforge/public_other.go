//go:build !linux && !windows

package keyforge

import (
	"errors"
	"io"
	"os"
)

// ReadPublic portable research fallback requires a trusted local directory.
// Path substitution and special-file handling are not natively qualified.
func ReadPublic(path string) ([]byte, error) {
	before, e := os.Lstat(path)
	if e != nil || !before.Mode().IsRegular() || before.Size() > MaxPublicFile {
		return nil, errors.New("invalid public file")
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, errors.New("cannot open public file")
	}
	defer f.Close()
	opened, e := f.Stat()
	if e != nil || !opened.Mode().IsRegular() || !os.SameFile(before, opened) {
		return nil, errors.New("public file changed")
	}
	b, e := io.ReadAll(io.LimitReader(f, MaxPublicFile+1))
	if e != nil || len(b) > MaxPublicFile {
		return nil, errors.New("public file too large or unreadable")
	}
	after, e := f.Stat()
	if e != nil || !os.SameFile(before, after) || int64(len(b)) != before.Size() || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) {
		return nil, errors.New("public file changed during read")
	}
	return b, nil
}
