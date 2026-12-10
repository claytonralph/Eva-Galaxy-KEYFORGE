//go:build linux && amd64

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
)

type installGuard struct {
	paths  []string
	strict []bool
}

func checkDir(path string, strict bool) error {
	if err := plain(path, true); err != nil {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	raw, ok := st.Sys().(*syscall.Stat_t)
	if !ok {
		return errors.New("cannot verify directory ownership")
	}
	uid := uint32(os.Geteuid())
	if (strict && raw.Uid != uid) || (!strict && raw.Uid != uid && raw.Uid != 0) {
		return fmt.Errorf("unsafe install directory owner: %s", path)
	}
	// A root-owned sticky ancestor such as /tmp protects an existing trusted child
	// from deletion by other users. Never accept a shared install root itself.
	if st.Mode().Perm()&0022 != 0 && (strict || raw.Uid != 0 || st.Mode()&os.ModeSticky == 0) {
		return fmt.Errorf("unsafe install directory permissions: %s", path)
	}
	return nil
}
func guardInstallRoot(path string) (*installGuard, error) {
	if err := plainChain(path); err != nil {
		return nil, err
	}
	path = filepath.Clean(path)
	g := &installGuard{}
	var chain []string
	for p := path; ; p = filepath.Dir(p) {
		chain = append(chain, p)
		if filepath.Dir(p) == p {
			break
		}
	}
	for i := len(chain) - 1; i >= 0; i-- {
		if err := g.pin(chain[i], i == 0); err != nil {
			return nil, err
		}
	}
	return g, nil
}
func (g *installGuard) check(p string, strict bool) error { return checkDir(p, strict) }
func (g *installGuard) pin(p string, strict bool) error {
	if e := g.check(p, strict); e != nil {
		return e
	}
	g.paths = append(g.paths, p)
	g.strict = append(g.strict, strict)
	return nil
}
func (g *installGuard) recheck() error {
	for i, p := range g.paths {
		if e := g.check(p, g.strict[i]); e != nil {
			return e
		}
	}
	return nil
}
func (g *installGuard) close()    {}
func mkdirPrivate(p string) error { return os.Mkdir(p, 0700) }
