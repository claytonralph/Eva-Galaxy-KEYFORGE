package keyforge

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
)

func TestQuantumCampaign(t *testing.T) {
	for _, n := range []int{2, 8, 64} {
		p, e := QuantumFixture(n, "normal")
		if e != nil {
			t.Fatal(e)
		}
		a, b, e := DecodeQuantumFrame(p, n)
		if e != nil {
			t.Fatal(e)
		}
		r, e := DiagnosePublicPair(context.Background(), a, b, n, "synthetic-fixture")
		if e != nil || r.Accepted != n || r.GenerationAuthorised || r.Credit != 0 || len(r.Missing) != 6 {
			t.Fatalf("campaign: %v", e)
		}
		j, _ := json.Marshal(r)
		if strings.Contains(string(j), "test_vector") || strings.Contains(string(j), "commitment") {
			t.Fatal("unexpected data field")
		}
	}
	for _, fault := range []string{"dead", "copied", "replay", "cross-replay", "shifted"} {
		t.Run(fault, func(t *testing.T) {
			p, _ := QuantumFixture(4, fault)
			a, b, e := DecodeQuantumFrame(p, 4)
			if e != nil {
				t.Fatal(e)
			}
			r, e := DiagnosePublicPair(context.Background(), a, b, 4, "public-dataset")
			if e == nil || r.Accepted != 1 || r.Status != "rejected" || r.Credit != 0 || r.GenerationAuthorised {
				t.Fatal("fault accepted")
			}
		})
	}
}
func TestQuantumFrameReject(t *testing.T) {
	for _, fault := range []string{"short", "oversize", "bad-frame", "trailing"} {
		t.Run(fault, func(t *testing.T) {
			p, e := QuantumFixture(2, fault)
			if e != nil {
				t.Fatal(e)
			}
			if _, _, e = DecodeQuantumFrame(p, 2); e == nil {
				t.Fatal("malformed accepted")
			}
		})
	}
	p, _ := QuantumFixture(2, "normal")
	for _, n := range []int{-1, 0, 1, 3, 65, 1 << 30} {
		if _, _, e := DecodeQuantumFrame(p, n); e == nil {
			t.Fatal("wrong length accepted")
		}
	}
	for i := 0; i < 8; i++ {
		q := append([]byte(nil), p...)
		q[i] ^= 0xff
		if _, _, e := DecodeQuantumFrame(q, 2); e == nil {
			t.Fatal("bad header accepted")
		}
	}
}
func TestQuantumCancellationAndDimensions(t *testing.T) {
	p, _ := QuantumFixture(2, "normal")
	a, b, _ := DecodeQuantumFrame(p, 2)
	c, cancel := context.WithCancel(context.Background())
	cancel()
	r, e := DiagnosePublicPair(c, a, b, 2, "injected value")
	if e == nil || r.Accepted != 0 || r.Provenance != "untrusted" {
		t.Fatal("cancellation/provenance")
	}
	for _, n := range []int{-1, 0, 1, 3, 65, 1 << 30} {
		if _, e := DiagnosePublicPair(context.Background(), a, b, n, "public-dataset"); e == nil {
			t.Fatal("invalid dimensions")
		}
	}
	if _, e := DiagnosePublicPair(context.Background(), a[:len(a)-1], b, 2, "public-dataset"); e == nil {
		t.Fatal("short accepted")
	}
}
func FuzzQuantumFrame(f *testing.F) {
	p, _ := QuantumFixture(2, "normal")
	f.Add(p, 2)
	f.Add([]byte{}, 0)
	f.Fuzz(func(t *testing.T, p []byte, n int) {
		a, b, e := DecodeQuantumFrame(p, n)
		if e == nil && (n < 2 || n > 64 || len(a) != n*SampleBytes || len(b) != len(a)) {
			t.Fatal("invalid decoded dimensions")
		}
	})
}
