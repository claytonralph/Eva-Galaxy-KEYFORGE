package keyforge

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSupplementalPipeline(t *testing.T) {
	for _, k := range []int{256, 512, 1024} {
		t.Run(string(rune(k)), func(t *testing.T) {
			reads, osCalls := 0, 0
			external := func(_ context.Context, p []byte) error {
				reads++
				copy(p, PublicFixture(string(rune('A'+reads)), len(p)))
				return nil
			}
			rng := func(p []byte) (int, error) {
				osCalls++
				return copy(p, PublicFixture(string(rune('K'+osCalls)), len(p))), nil
			}
			out, e := supplemental(context.Background(), k, external, rng)
			if e != nil || len(out) != k/8 || reads != 2 || osCalls != 4 {
				t.Fatalf("pipeline: %v %d %d", e, reads, osCalls)
			}
			first := PublicFixture("L", 512)
			second := PublicFixture("C", 512)
			n := 4096 + k - 1
			a, b := PublicFixture("M", (n+7)/8), PublicFixture("N", (n+7)/8)
			a[len(a)-1] &= 0xfe
			b[len(b)-1] &= 0xfe
			want, e := JointChecked(context.Background(), []Bits{{first, 4096}, {second, 4096}}, []Bits{{a, n}, {b, n}}, k)
			if e != nil {
				t.Fatal(e)
			}
			mask := PublicFixture("O", k/8)
			for i := range want {
				want[i] ^= mask[i]
			}
			if !bytes.Equal(want, out) {
				t.Fatal("combination mismatch")
			}
		})
	}
}
func TestSupplementalRejectsFaults(t *testing.T) {
	for _, fault := range []string{"dead", "repeat", "error", "cancel", "os-error", "os-short", "os-copy", "seed-reuse", "mask-error"} {
		t.Run(fault, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			reads, calls := 0, 0
			ext := func(_ context.Context, p []byte) error {
				reads++
				switch fault {
				case "dead":
					return nil
				case "error":
					return errors.New("device error")
				case "cancel":
					cancel()
				case "repeat":
					copy(p, PublicFixture("B", len(p)))
					return nil
				}
				copy(p, PublicFixture(string(rune('A'+reads)), len(p)))
				return nil
			}
			rng := func(p []byte) (int, error) {
				calls++
				switch fault {
				case "os-error":
					return 0, errors.New("fail")
				case "os-short":
					return len(p) - 1, nil
				case "os-copy":
					return copy(p, PublicFixture("B", len(p))), nil
				case "seed-reuse":
					if calls == 2 || calls == 3 {
						return copy(p, PublicFixture("same", len(p))), nil
					}
				case "mask-error":
					if calls == 4 {
						return 0, errors.New("fail")
					}
				}
				return copy(p, PublicFixture(string(rune('K'+calls)), len(p))), nil
			}
			out, e := supplemental(ctx, 256, ext, rng)
			if e == nil || out != nil {
				t.Fatal("fault accepted")
			}
		})
	}
}
func TestSupplementalInvalidSourceNoFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "new.bin")
	if e := GenerateSupplementalFile(context.Background(), "invalid", 256, p); e == nil {
		t.Fatal("invalid adapter accepted")
	}
	if _, e := os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("unexpected output")
	}
}

func TestReleaseExternalDeferred(t *testing.T) {
	if HardwareSource() != "" {
		t.Fatal("external adapter exposed")
	}
	for _, source := range []string{"linux-hwrng", "serial:COM3"} {
		dest := filepath.Join(t.TempDir(), "new.bin")
		if err := GenerateSupplementalFile(context.Background(), source, 256, dest); err == nil || err.Error() != "external hardware sources are not enabled in 1.0" {
			t.Fatalf("deferred adapter: %v", err)
		}
		if _, err := os.Stat(dest); !os.IsNotExist(err) {
			t.Fatal("output exists")
		}
	}
}
