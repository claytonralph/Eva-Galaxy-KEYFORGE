// Verified-copy installer for the exact KEYFORGE 1.0 Windows portable payload.
// Only trusted local destination directories; same-user/admin mutation is outside the threat model.
package main

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const pinnedManifest = "ed1656b85be36a483958c131419a1647717627dc184620bca1c1b81984683d9e"
const destination = "1.0-cpu-hybrid"

var linePattern = regexp.MustCompile(`^([a-f0-9]{64})  ([A-Za-z0-9_.+@ -]+(?:/[A-Za-z0-9_.+@ -]+)*)$`)

func plain(path string, dir bool) error {
	st, e := os.Lstat(path)
	if e != nil {
		return e
	}
	if st.IsDir() != dir || (!dir && !st.Mode().IsRegular()) || isReparse(st) {
		return errors.New("link, reparse point or wrong type")
	}
	return nil
}
func plainChain(path string) error {
	if !filepath.IsAbs(path) {
		return errors.New("absolute directory required")
	}
	p := filepath.Clean(path)
	if e := localPath(p); e != nil {
		return e
	}
	for {
		if e := plain(p, true); e != nil {
			return e
		}
		q := filepath.Dir(p)
		if q == p {
			break
		}
		p = q
	}
	return nil
}
func loadManifest(path, pin string) (map[string]string, error) {
	if e := plain(path, false); e != nil {
		return nil, e
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 1<<20))
	if e != nil {
		return nil, e
	}
	if fmt.Sprintf("%x", sha256.Sum256(b)) != pin {
		return nil, errors.New("manifest identity mismatch")
	}
	m := map[string]string{}
	fold := map[string]bool{}
	s := bufio.NewScanner(strings.NewReader(string(b)))
	for s.Scan() {
		a := linePattern.FindStringSubmatch(s.Text())
		if a == nil {
			return nil, errors.New("invalid manifest line")
		}
		name := a[2]
		if !fs.ValidPath(name) || name == "." || !filepath.IsLocal(filepath.FromSlash(name)) {
			return nil, errors.New("unsafe manifest path")
		}
		for _, p := range strings.Split(name, "/") {
			base := strings.ToUpper(strings.TrimRight(strings.SplitN(p, ".", 2)[0], " "))
			if strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") || base == "CON" || base == "PRN" || base == "AUX" || base == "NUL" || regexp.MustCompile(`^(COM|LPT)[1-9]$`).MatchString(base) {
				return nil, errors.New("unsafe Windows component")
			}
		}
		key := strings.ToLower(name)
		if fold[key] {
			return nil, errors.New("duplicate path")
		}
		fold[key] = true
		m[name] = a[1]
	}
	if e = s.Err(); e != nil {
		return nil, e
	}
	if len(m) == 0 {
		return nil, errors.New("empty manifest")
	}
	return m, nil
}
func hashFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func verify(root string, m map[string]string) error {
	if e := plainChain(root); e != nil {
		return e
	}
	seen := map[string]bool{}
	e := filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if e = plain(p, d.IsDir()); e != nil {
			return e
		}
		if d.IsDir() {
			return nil
		}
		rel, e := filepath.Rel(root, p)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		want, ok := m[rel]
		if !ok {
			return fmt.Errorf("unlisted payload: %s", rel)
		}
		got, e := hashFile(p)
		if e != nil {
			return e
		}
		if got != want {
			return fmt.Errorf("payload hash mismatch: %s", rel)
		}
		seen[rel] = true
		return nil
	})
	if e != nil {
		return e
	}
	if len(seen) != len(m) {
		return errors.New("manifest coverage mismatch")
	}
	return nil
}
func copyPayload(src, stage string, m map[string]string) error {
	for rel := range m {
		p := filepath.Join(src, filepath.FromSlash(rel))
		q := filepath.Join(stage, filepath.FromSlash(rel))
		if e := plain(p, false); e != nil {
			return e
		}
		if e := os.MkdirAll(filepath.Dir(q), 0700); e != nil {
			return e
		}
		if e := copyOne(p, q); e != nil {
			return e
		}
	}
	return nil
}
func copyOne(p, q string) error {
	in, e := os.Open(p)
	if e != nil {
		return e
	}
	defer in.Close()
	out, e := os.OpenFile(q, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	_, e = io.Copy(out, in)
	if e == nil {
		e = out.Sync()
	}
	return errors.Join(e, out.Close())
}
func install(src, root string, m map[string]string) (string, error) {
	if e := verify(src, m); e != nil {
		return "", e
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	guard, e := guardInstallRoot(root)
	if e != nil {
		return "", e
	}
	defer guard.close()
	base := root
	for _, p := range []string{"VTM Labs", "KEYFORGE"} {
		base = filepath.Join(base, p)
		if e := mkdirPrivate(base); e != nil && !os.IsExist(e) {
			return "", e
		}
		if e := guard.pin(base, true); e != nil {
			return "", e
		}
	}
	dest := filepath.Join(base, destination)
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return "", errors.New("installation already exists or inaccessible; no overwrite")
	}
	var nonce [16]byte
	if _, e = rand.Read(nonce[:]); e != nil {
		return "", e
	}
	stage := filepath.Join(base, ".keyforge-stage-"+hex.EncodeToString(nonce[:]))
	if e = mkdirPrivate(stage); e != nil {
		return "", e
	}
	// Stage is owner-only; it is not held open without delete sharing because publication renames it.
	defer os.RemoveAll(stage)
	if e = guard.check(stage, true); e != nil {
		return "", e
	}
	if e = copyPayload(src, stage, m); e != nil {
		return "", e
	}
	if e = verify(stage, m); e != nil {
		return "", e
	}
	if e = guard.recheck(); e != nil {
		return "", e
	}
	if e = publish(stage, dest); e != nil {
		return "", e
	}
	// Recheck actual destination ownership and bytes before reporting success.
	if e = guard.pin(dest, true); e != nil {
		return "", e
	}
	if e = guard.recheck(); e != nil {
		return "", e
	}
	if e = verify(dest, m); e != nil {
		return "", e
	}
	return dest, nil
}
func run() error {
	executable, e := os.Executable()
	if e != nil {
		return e
	}
	bundle := flag.String("bundle", filepath.Dir(executable), "extracted portable bundle")
	root := flag.String("install-root", "", "existing private local directory (required for install)")
	verifyOnly := flag.Bool("verify-only", false, "verify only")
	flag.Parse()
	if flag.NArg() != 0 || (*verifyOnly && *root != "") || (!*verifyOnly && *root == "") {
		return errors.New("specify --verify-only OR --install-root EXISTING_DIRECTORY")
	}
	b, e := filepath.Abs(*bundle)
	if e != nil {
		return e
	}
	if e = plainChain(b); e != nil {
		return e
	}
	m, e := loadManifest(filepath.Join(b, "PAYLOAD-SHA256SUMS.txt"), pinnedManifest)
	if e != nil {
		return e
	}
	if len(m) != 1051 || m["keyforge-nexus.exe"] == "" || m["_internal/bin/windows-amd64/keyforge.exe"] == "" {
		return errors.New("unexpected inventory")
	}
	src := filepath.Join(b, "keyforge-nexus")
	if *verifyOnly {
		if e = verify(src, m); e != nil {
			return e
		}
		fmt.Printf("PASS: %d payload hashes\n", len(m))
		return nil
	}
	d, e := install(src, *root, m)
	if e != nil {
		return e
	}
	fmt.Printf("PASS: installed %d payload files at %s\n", len(m), d)
	return nil
}
func main() {
	if len(os.Args) == 1 && interactiveSupported() {
		os.Exit(interactiveInstall())
	}
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, "FAIL:", e)
		os.Exit(1)
	}
}
