//go:build !windows

package keyforge

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUnixPermissions(t *testing.T) {
	p := filepath.Join(t.TempDir(), "key")
	if e := GenerateFile(ctx, "os", 256, p); e != nil {
		t.Fatal(e)
	}
	s, e := os.Stat(p)
	if e != nil || s.Mode().Perm() != 0600 {
		t.Fatal("permissions")
	}
}
