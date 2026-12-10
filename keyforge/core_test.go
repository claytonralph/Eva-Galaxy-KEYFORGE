package keyforge

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

var ctx = context.Background()

func TestOS(t *testing.T) {
	for _, n := range []int{256, 512, 1024} {
		t.Run(fmt.Sprint(n), func(t *testing.T) {
			b, e := GenerateOS(ctx, n)
			if e != nil || len(b) != n/8 {
				t.Fatal("length/failure")
			}
			defer clear(b)
		})
	}
	if _, e := GenerateOS(ctx, 128); e == nil {
		t.Fatal("invalid accepted")
	}
}
func TestRNGFault(t *testing.T) {
	for _, n := range []int{0, 31, 32} {
		b, e := generate(ctx, 256, func(p []byte) (int, error) {
			if n == 32 {
				return n, io.ErrUnexpectedEOF
			}
			return n, nil
		})
		if b != nil || e == nil {
			t.Fatal("fault accepted")
		}
	}
}
func TestCancel(t *testing.T) {
	c, stop := context.WithCancel(ctx)
	stop()
	if _, e := GenerateOS(c, 256); e == nil {
		t.Fatal("cancel")
	}
	if _, e := Toeplitz(c, small(1, 1), small(1, 1), 1); e == nil {
		t.Fatal("cancel")
	}
}
func TestFiles(t *testing.T) {
	d := t.TempDir()
	p := filepath.Join(d, "key")
	if e := GenerateFile(ctx, "os", 512, p); e != nil {
		t.Fatal(e)
	}
	s, e := os.Stat(p)
	if e != nil || s.Size() != 64 {
		t.Fatal("size")
	}
	if e = GenerateFile(ctx, "os", 512, p); e == nil {
		t.Fatal("overwrite")
	}
	if e = GenerateFile(ctx, "hybrid-experimental", 512, filepath.Join(d, "h")); !errors.Is(e, ErrHybrid) {
		t.Fatal("hybrid")
	}
	if e = GenerateFile(ctx, "lab", 512, filepath.Join(d, "l")); e == nil {
		t.Fatal("lab")
	}
	if e = writeWith(ctx, filepath.Join(d, "failed"), []byte{1, 2}, func(w io.Writer, b []byte) (int, error) { w.Write(b[:1]); return 1, io.ErrShortWrite }); e == nil {
		t.Fatal("write failure")
	}
	if _, e = os.Stat(filepath.Join(d, "failed")); !os.IsNotExist(e) {
		t.Fatal("partial")
	}
	files, _ := os.ReadDir(d)
	if len(files) != 1 {
		t.Fatal("staging remains")
	}
}
func TestConcurrent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "key")
	var wg sync.WaitGroup
	ch := make(chan error, 24)
	for i := 0; i < 24; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); ch <- GenerateFile(ctx, "os", 256, p) }()
	}
	wg.Wait()
	close(ch)
	n := 0
	for e := range ch {
		if e == nil {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("published %d", n)
	}
}
func TestPaths(t *testing.T) {
	d := t.TempDir()
	if _, e := safeDestination(d + "/../x"); e == nil {
		t.Fatal("traversal")
	}
	p := filepath.Join(d, "link")
	if e := os.Symlink(d, p); e != nil {
		t.Skip("symlinks unavailable")
	}
	if _, e := safeDestination(filepath.Join(p, "key")); e == nil {
		t.Fatal("symlink parent")
	}
	if _, e := safeDestination(p); e == nil {
		t.Fatal("symlink target")
	}
}
func small(v, n int) Bits { return Bits{[]byte{byte(v << uint(8-n))}, n} }
func TestUniversality(t *testing.T) {
	for _, m := range []int{2, 3} {
		t.Run(fmt.Sprint(m), func(t *testing.T) {
			n, k := 3, 2
			seedN := n + k - 1
			for diff := 1; diff < 1<<(n*m); diff++ {
				x := make([]Bits, m)
				s := make([]Bits, m)
				for j := range x {
					x[j] = small((diff>>(n*j))&7, n)
				}
				count := 0
				for seed := 0; seed < 1<<(seedN*m); seed++ {
					for j := range s {
						s[j] = small((seed>>(seedN*j))&15, seedN)
					}
					out, e := JointTest(ctx, x, s, k)
					if e != nil {
						t.Fatal(e)
					}
					if out[0] == 0 {
						count++
					}
				}
				if count != 1<<(seedN*m-k) {
					t.Fatalf("difference %d collisions %d", diff, count)
				}
			}
		})
	}
}
func TestSharedSeed(t *testing.T) {
	for s := 0; s < 16; s++ {
		v := small(5, 3)
		z := small(s, 4)
		o, e := JointTest(ctx, []Bits{v, v}, []Bits{z, z}, 2)
		if e != nil || o[0] != 0 {
			t.Fatal("counterexample")
		}
	}
}
func TestReferenceVectors(t *testing.T) {
	type item struct {
		N   int
		Hex string
	}
	var cases []struct {
		K        int
		X, Seeds []item
		Expected string
	}
	p, e := os.ReadFile("../fixtures/vectors.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(p, &cases); e != nil {
		t.Fatal(e)
	}
	convert := func(v []item) []Bits {
		var out []Bits
		for _, z := range v {
			b, e := hex.DecodeString(z.Hex)
			if e != nil {
				t.Fatal(e)
			}
			out = append(out, Bits{b, z.N})
		}
		return out
	}
	for _, c := range cases {
		t.Run(fmt.Sprint(c.K), func(t *testing.T) {
			o, e := JointTest(ctx, convert(c.X), convert(c.Seeds), c.K)
			if e != nil || hex.EncodeToString(o) != c.Expected {
				t.Fatal("reference mismatch")
			}
		})
	}
}
func TestMalformed(t *testing.T) {
	for _, b := range []Bits{{[]byte{255}, 3}, {nil, 3}, {[]byte{0}, 0}, {[]byte{0}, 1 << 30}} {
		if _, e := Toeplitz(ctx, b, small(0, 3), 2); e == nil {
			t.Fatal("malformed")
		}
	}
}
func TestSentinel(t *testing.T) {
	for _, fault := range []string{"normal", "dead", "biased", "repeat", "short", "copied", "inverted", "failure", "timeout"} {
		t.Run(fault, func(t *testing.T) {
			q, e := AcquireLab(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", fault})
			if e != nil {
				if fault == "normal" {
					t.Fatal(e)
				}
				return
			}
			b, e := q.ExtractPublic(ctx, 256)
			if fault == "normal" {
				if e != nil || len(b) != 32 {
					t.Fatal("normal")
				}
			} else if e == nil {
				t.Fatal("fault accepted")
			}
			if q.Label != LabLabel {
				t.Fatal("label")
			}
		})
	}
}
func TestBounds(t *testing.T) {
	i := BoundInput{K: 256, H2: 512, HMin: 512, LogEpsilon: -80, LogBadEvent: -300, Delta2: 20, DeltaMin: 25, Assumptions: Assumptions{true, true, true, true, true, true}}
	if _, e := Calculate(i); e == nil {
		t.Fatal("legacy model accepted")
	}
}
func TestClicks(t *testing.T) {
	var s strings.Builder
	s.WriteString("# SIMULATED\n")
	for i := 0; i < 100; i++ {
		fmt.Fprintf(&s, "%08X\n", i*3000)
	}
	p := []byte(s.String())
	if r, e := AnalyseClicks(p); e != nil || r.Events != 100 || r.Credit != 0 {
		t.Fatal(r, e)
	}
	for _, bad := range [][]byte{p[:len(p)-1], append(bytes.Clone(p), []byte("# LOST\n")...), append(bytes.Clone(p), []byte("00000000\n")...), append(bytes.Clone(p), []byte("# GENESIS-QRNG 1\n")...), make([]byte, MaxPublicFile+1), []byte("# SIMULATED\n00000000\n")} {
		if _, e := AnalyseClicks(bad); e == nil {
			t.Fatal("malformed clicks")
		}
	}
}
func FuzzClicks(f *testing.F) {
	f.Add([]byte("# SIMULATED\n00000000\n"))
	f.Fuzz(func(t *testing.T, b []byte) {
		r, e := AnalyseClicks(b)
		if e == nil && (r.Credit != 0 || r.Events < 97) {
			t.Fatal("invalid result")
		}
	})
}
func FuzzToeplitz(f *testing.F) {
	f.Add([]byte{0}, []byte{0}, 1, 1, 1)
	f.Fuzz(func(t *testing.T, x, s []byte, n, sn, k int) {
		b, e := Toeplitz(ctx, Bits{x, n}, Bits{s, sn}, k)
		if e == nil && (len(b) != (k+7)/8 || k < 1 || k > MaxOutputBits) {
			t.Fatal("length")
		}
	})
}
func BenchmarkJoint(b *testing.B) {
	q, e := AcquireLab(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", "normal"})
	if e != nil {
		b.Fatal(e)
	}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if _, e = q.ExtractPublic(ctx, 1024); e != nil {
			b.Fatal(e)
		}
	}
}

func TestBatchReportCannotBypass(t *testing.T) {
	q, e := AcquireLab(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", "copied"})
	if e != nil {
		t.Fatal(e)
	}
	q.PairFault = ""
	q.Health = nil
	if _, e = q.ExtractPublic(ctx, 256); e == nil {
		t.Fatal("mutable report bypass")
	}
	q, e = AcquireLab(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", "normal"})
	if e != nil {
		t.Fatal(e)
	}
	q.data[0][0] ^= 1
	if _, e = q.ExtractPublic(ctx, 256); e == nil {
		t.Fatal("commitment mismatch")
	}
}
func TestRepeatedDisposableGeneration(t *testing.T) {
	for j := 0; j < 1000; j++ {
		b, e := GenerateOS(ctx, 1024)
		if e != nil || len(b) != 128 {
			t.Fatal("generation")
		}
		clear(b)
	}
}
func TestCancelAfterRead(t *testing.T) {
	c, stop := context.WithCancel(ctx)
	b, e := generate(c, 256, func(p []byte) (int, error) { stop(); return len(p), nil })
	if e == nil || b != nil {
		t.Fatal("cancellation ignored")
	}
}
func FuzzReportJSON(f *testing.F) {
	f.Add([]byte{0})
	f.Fuzz(func(t *testing.T, b []byte) {
		h := Diagnose(b)
		j, e := json.Marshal(h)
		if e != nil || !json.Valid(j) || h.Credit != 0 {
			t.Fatal("report invalid")
		}
	})
}
