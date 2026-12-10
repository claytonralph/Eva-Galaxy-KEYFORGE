// Package keyforge provides EVA-GALAXY KEYFORGE key generation, CPU Hybrid randomness, entropy diagnostics and mathematical extraction. See the module SECURITY.md for usage scope.
package keyforge

import (
	"context"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const Version = "0.12.0-experimental"
const LabLabel = "TEST ONLY - PUBLIC/UNTRUSTED - ZERO SECRET ENTROPY CREDIT"

var ErrHybrid = errors.New("hybrid disabled: qualified hardware, independent seeds and joint entropy policy absent")

func KeyBytes(bits int) (int, error) {
	switch bits {
	case 256, 512, 1024:
		return bits / 8, nil
	}
	return 0, errors.New("bits must be 256, 512 or 1024")
}

// GenerateOS returns random bytes from the operating system generator. Caller must clear after use.
func GenerateOS(ctx context.Context, bits int) ([]byte, error) { return generate(ctx, bits, rand.Read) }
func generate(ctx context.Context, bits int, read func([]byte) (int, error)) ([]byte, error) {
	n, e := KeyBytes(bits)
	if e != nil {
		return nil, e
	}
	if e = ctx.Err(); e != nil {
		return nil, e
	}
	b := make([]byte, n)
	got, e := read(b)
	if e != nil || got != n {
		clear(b)
		return nil, errors.New("OS randomness failed or incomplete")
	}
	if e = ctx.Err(); e != nil {
		clear(b)
		return nil, e
	}
	return b, nil
}

// GenerateFile is the OS-only file generation operation; it never accepts external data.
func GenerateFile(ctx context.Context, mode string, bits int, path string) error {
	if mode == "hybrid-experimental" {
		return ErrHybrid
	}
	if mode != "os" {
		return errors.New("explicit os mode required")
	}
	b, e := GenerateOS(ctx, bits)
	if e != nil {
		return e
	}
	defer clear(b)
	return writeNew(ctx, path, b)
}

// Reject symlinks in existing parent components; trusted, non-racing directory required.
func safeDestination(path string) (string, error) {
	if path == "" || strings.ContainsRune(path, 0) || strings.HasSuffix(path, string(os.PathSeparator)) {
		return "", errors.New("invalid output path")
	}
	if strings.Contains(path, ":") && (filepath.VolumeName(path) == "" || strings.Contains(strings.TrimPrefix(path, filepath.VolumeName(path)), ":")) {
		return "", errors.New("invalid output path")
	}
	for _, part := range strings.Split(filepath.ToSlash(path), "/") {
		if part == ".." {
			return "", errors.New("parent traversal rejected")
		}
	}
	abs, e := filepath.Abs(path)
	if e != nil {
		return "", e
	}
	parent := filepath.Dir(abs)
	resolved, e := filepath.EvalSymlinks(parent)
	if e != nil {
		return "", errors.New("output parent unavailable")
	}
	if resolved != parent {
		return "", errors.New("symlink output parent rejected")
	}
	st, e := os.Stat(parent)
	if e != nil || !st.IsDir() {
		return "", errors.New("output parent invalid")
	}
	if _, e = os.Lstat(abs); !os.IsNotExist(e) {
		return "", errors.New("output must be a new file")
	}
	return abs, nil
}

// Stage privately then publish via an exclusive hard link; no unsafe fallback.
func writeNew(ctx context.Context, path string, b []byte) error {
	return writeWith(ctx, path, b, func(w io.Writer, p []byte) (int, error) { return w.Write(p) })
}
func writePortable(ctx context.Context, path string, b []byte, write func(io.Writer, []byte) (int, error)) error {
	if e := ctx.Err(); e != nil {
		return e
	}
	dest, e := safeDestination(path)
	if e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(dest), ".keyforge-staging-*")
	if e != nil {
		return errors.New("cannot stage output")
	}
	tmp := f.Name()
	defer os.Remove(tmp)
	defer f.Close()
	n, e := write(f, b)
	if e != nil || n != len(b) {
		return errors.New("output write failed")
	}
	if e = f.Sync(); e != nil {
		return errors.New("output sync failed")
	}
	if e = f.Close(); e != nil {
		return errors.New("output close failed")
	}
	if e = ctx.Err(); e != nil {
		return e
	}
	if _, e = safeDestination(path); e != nil {
		return e
	}
	if e = os.Link(tmp, dest); e != nil {
		return errors.New("exclusive publication failed")
	}
	return nil
}
