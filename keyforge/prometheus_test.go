package keyforge

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func smallBits(v, n int) Bits {
	b := make([]byte, (n+7)/8)
	for j := 0; j < n; j++ {
		if v&(1<<(n-j-1)) != 0 {
			b[j/8] |= 1 << uint(7-j%8)
		}
	}
	return Bits{b, n}
}
func TestConcatenatedExhaustive(t *testing.T) {
	// Enumerate all nonzero joint differences and all seeds. Independently
	// compute the matrix multiplication using integer-indexed bits.
	ctx := context.Background()
	total := 0
	for _, sizes := range [][]int{{2, 3}, {1, 2, 3}} {
		n := 0
		for _, l := range sizes {
			n += l
		}
		k := 2
		sn := n + k - 1
		for d := 1; d < 1<<n; d++ {
			x := []Bits{}
			off := n
			for _, l := range sizes {
				off -= l
				x = append(x, smallBits((d>>off)&((1<<l)-1), l))
			}
			zeros := 0
			for s := 0; s < 1<<sn; s++ {
				v, e := ConcatenatedPublicTest(ctx, x, smallBits(s, sn), k)
				if e != nil {
					t.Fatal(e)
				}
				want := 0
				for r := 0; r < k; r++ {
					p := 0
					for c := 0; c < n; c++ {
						p ^= ((d >> (n - 1 - c)) & 1) * ((s >> (sn - 1 - (r - c + n - 1))) & 1)
					}
					want = (want << 1) | p
				}
				if !bytes.Equal(v, smallBits(want, k).Data) {
					t.Fatal("matrix mismatch", d, s)
				}
				if v[0] == 0 {
					zeros++
				}
				total++
			}
			if zeros != (1<<sn)/(1<<k) {
				t.Fatal("collision count", sizes, d, zeros)
			}
		}
	}
	t.Logf("exhaustive concatenated cases: %d", total)
}
func TestConcatenatedFixture(t *testing.T) {
	ctx := context.Background()
	for _, k := range []int{256, 512, 1024} {
		t.Run(string(rune('A'+k/256)), func(t *testing.T) {
			r, e := ConcatenatedFixture(ctx, k)
			if e != nil {
				t.Fatal(e)
			}
			if r.GenerationAuthorised || r.SecretEntropyCredit != 0 || r.Label != LabLabel || r.SourceBits != 8192 || r.SeedBits != 8192+k-1 || r.SavedSeedBits != k-1 || len(r.Vector) != k/8 {
				t.Fatal("report")
			}
			x := []Bits{{PublicFixture("a", SampleBytes), 4096}, {PublicFixture("b", SampleBytes), 4096}}
			v, e := ConcatenatedPublicTest(ctx, x, Bits{r.Seed, r.SeedBits}, k)
			if e != nil || !bytes.Equal(v, r.Vector) {
				t.Fatal("replay")
			}
		})
	}
	for _, reader := range []func([]byte) (int, error){func(p []byte) (int, error) { return len(p) - 1, nil }, func(p []byte) (int, error) { return 0, errors.New("failure") }} {
		r, e := concatenatedFixture(ctx, 256, reader)
		if e == nil || len(r.Vector) != 0 || len(r.Seed) != 0 {
			t.Fatal("failed acquisition exposed output")
		}
	}
	c, cancel := context.WithCancel(ctx)
	cancel()
	if r, e := ConcatenatedFixture(c, 256); e == nil || len(r.Vector) != 0 {
		t.Fatal("cancel")
	}
	if _, e := ConcatenatedPublicTest(ctx, []Bits{smallBits(1, 1), {Data: []byte{1}, N: 1}}, smallBits(1, 3), 2); e == nil {
		t.Fatal("padding")
	}
	if _, e := ConcatenatedPublicTest(ctx, []Bits{smallBits(1, 1)}, smallBits(1, 2), 2); e == nil {
		t.Fatal("source count")
	}
	if _, e := ConcatenatedPublicTest(ctx, []Bits{smallBits(1, 1), smallBits(0, 1)}, smallBits(1, 2), 2); e == nil {
		t.Fatal("seed length")
	}
}
func resourceFixture() ResourceInput {
	m := modelFixture()
	return ResourceInput{Schema: AxiomResourceSchema, Model: m, Resources: ResourceHypotheses{ExtractionReference: m.ExtractionReference, IntegrityReference: m.IntegrityReference, SideInformationQubits: 8, OrdinaryAdviceQubits: 8, DoubleRunAdviceQubits: 16, OrdinaryQueries: 100, DoubleRunQueries: 201, OrdinaryGateBudget: 100, DoubleRunGateBudget: 200, IntegrityGateBudget: 100, AdviceClass: "key-independent-nonuniform-quantum", Conjugation: "available-hypothetical", OracleCoins: "stateless-fresh-independent-hypothetical", IdealBoundKind: "upper-bounds", ResourceStatus: "hypothetical-unverified"}}
}
func TestResourceModel(t *testing.T) {
	i := resourceFixture()
	raw, _ := json.Marshal(i)
	j, e := ParseResourceInput(raw)
	if e != nil {
		t.Fatal(e)
	}
	r, e := CalculateResourceModel(j)
	if e != nil {
		t.Fatal(e)
	}
	old, e := CalculateExact(i.Model)
	if e != nil || !reflect.DeepEqual(old, r.Assessment) || r.GenerationAuthorised || r.SecretEntropyCredit != 0 || r.MinimumPurificationQubits != 16 || r.MinimumDoubleRunQueries != 201 {
		t.Fatal("resource semantics")
	}
	for name, edit := range map[string]func(*ResourceHypotheses){"advice": func(r *ResourceHypotheses) { r.DoubleRunAdviceQubits = 15 }, "ordinary-advice": func(r *ResourceHypotheses) { r.OrdinaryAdviceQubits = 7 }, "queries": func(r *ResourceHypotheses) { r.DoubleRunQueries = 200 }, "gates": func(r *ResourceHypotheses) { r.DoubleRunGateBudget = 199 }, "reference": func(r *ResourceHypotheses) { r.IntegrityReference = "other" }, "status": func(r *ResourceHypotheses) { r.ResourceStatus = "qualified" }, "coins": func(r *ResourceHypotheses) { r.OracleCoins = "reused" }, "advice-class": func(r *ResourceHypotheses) { r.AdviceClass = "classical" }, "conjugation": func(r *ResourceHypotheses) { r.Conjugation = "unavailable" }, "kind": func(r *ResourceHypotheses) { r.IdealBoundKind = "exact" }, "overflow": func(r *ResourceHypotheses) { r.OrdinaryQueries = 1 << 62 }, "negative": func(r *ResourceHypotheses) { r.IntegrityQueryBudget = -1 }} {
		t.Run(name, func(t *testing.T) {
			x := resourceFixture()
			edit(&x.Resources)
			if _, e := CalculateResourceModel(x); e == nil {
				t.Fatal("invalid resource accepted")
			}
		})
	}
	for _, s := range []string{strings.Replace(string(raw), `"schema":`, `"Schema":`, 1), strings.Replace(string(raw), `"side_information_qubits":8`, `"side_information_qubits":8,"side_information_qubits":8`, 1), strings.Replace(string(raw), `"side_information_qubits":8`, `"side_information_qubits":null`, 1), strings.Replace(string(raw), `"side_information_qubits":8,`, "", 1), strings.Replace(string(raw), `"side_information_qubits":8`, `"side_information_qubits":8.0`, 1), string(raw) + ` {}`, strings.Replace(string(raw), `"bits":256`, `"bits":256,"bits":256`, 1)} {
		if _, e := ParseResourceInput([]byte(s)); e == nil {
			t.Fatal("malformed accepted")
		}
	}
}
func FuzzResourceModel(f *testing.F) {
	raw, _ := json.Marshal(resourceFixture())
	f.Add(raw)
	f.Add([]byte(`{"schema":null}`))
	f.Fuzz(func(t *testing.T, p []byte) {
		i, e := ParseResourceInput(p)
		if e == nil {
			r, e := CalculateResourceModel(i)
			if e == nil && (r.GenerationAuthorised || r.SecretEntropyCredit != 0 || r.Assessment.GenerationAuthorised || r.Assessment.SecretEntropyCredit != 0) {
				t.Fatal("authority")
			}
		}
	})
}
