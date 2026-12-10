package keyforge

import (
	"encoding/json"
	"math/big"
	"strings"
	"testing"
)

func modelFixture() ExactInput {
	claims := map[string]string{}
	for _, id := range claimIDs {
		claims[id] = "hypothetical"
	}
	return ExactInput{Schema: AxiomSchema, K: 256, H2: "512", HMin: "512", LogIdealAttacker: "-80", LogIdealDoubleRun: "-80", LogIdealIntegrity: "-80", ReferenceScope: "distinct-hypothetical", ExtractionReference: "extraction-example", IntegrityReference: "integrity-example", LogBad: "-300", Delta2: "20", DeltaMin: "25", Claims: claims}
}
func TestExactRoots(t *testing.T) {
	scale := new(big.Int).Lsh(big.NewInt(1), precision)
	prevLo := new(big.Int).Lsh(big.NewInt(2), precision)
	prevHi := new(big.Int).Set(prevLo)
	for i, r := range roots {
		if new(big.Int).Mul(r[0], r[0]).Cmp(new(big.Int).Mul(prevLo, scale)) > 0 || new(big.Int).Mul(r[1], r[1]).Cmp(new(big.Int).Mul(prevHi, scale)) < 0 {
			t.Fatal(i)
		}
		prevLo = r[0]
		prevHi = r[1]
		if i >= 8 {
			continue
		}
		n := 1 << (i + 1)
		target := new(big.Int).Lsh(big.NewInt(2), uint(precision*n))
		lo := new(big.Int).Exp(r[0], big.NewInt(int64(n)), nil)
		hi := new(big.Int).Exp(r[1], big.NewInt(int64(n)), nil)
		if lo.Cmp(target) > 0 || hi.Cmp(target) < 0 {
			t.Fatal(i)
		}
	}
	for i := -256; i <= 256; i++ {
		l, h := gridExp(i, false), gridExp(i, true)
		if l.Cmp(h) > 0 || l.Cmp(gridExp(i-1, true)) <= 0 {
			t.Fatal(i)
		}
	}
}
func TestExactSquareRoot(t *testing.T) {
	for _, s := range []string{"1", "2", "0.000001", "4096"} {
		r, _ := parseDecimal(s)
		for _, n := range []int{-8192, -1, 0, 1, 8192} {
			q := mul(r, pow2(n))
			v := sqrtUp(q)
			if mul(v, v).Cmp(q) < 0 || mul(v, v).Cmp(mul(q, new(big.Rat).SetFrac64(1000001, 1000000))) > 0 {
				t.Fatal(s, n)
			}
		}
	}
	if sqrtUp(rat(0)).Sign() != 0 {
		t.Fatal("zero")
	}
}
func TestExactBounds(t *testing.T) {
	i := modelFixture()
	r, e := CalculateExact(i)
	if e != nil {
		t.Fatal(e)
	}
	if r.GenerationAuthorised || r.SecretEntropyCredit != 0 || len(r.ResearchSources) != 4 || len(r.Bounds) != 7 {
		t.Fatal("authority")
	}
	if r.Bounds["collision_defect"].Ticks != -256*grid || r.Bounds["leftover_distance"].Ticks != -129*grid {
		t.Fatal(r.Bounds)
	}
	if r.Bounds["integrity_best_standard"].Ticks > r.Bounds["integrity_min"].Ticks {
		t.Fatal("minimum")
	}
	i.Claims["bad_event"] = "verified"
	if r.Input.Claims["bad_event"] != "hypothetical" {
		t.Fatal("alias")
	}
	if _, e = CalculateExact(i); e == nil {
		t.Fatal("claim accepted")
	}
}
func TestExactZeroAndExtremes(t *testing.T) {
	i := modelFixture()
	i.LogIdealAttacker = "-inf"
	i.LogIdealDoubleRun = "-inf"
	i.LogIdealIntegrity = "-inf"
	i.LogBad = "-inf"
	r, e := CalculateExact(i)
	if e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"confidentiality", "integrity_loose", "integrity_centred_candidate", "integrity_min", "integrity_best_standard"} {
		if !r.Bounds[name].ExactZero {
			t.Fatal(name)
		}
	}
	if r.Bounds["collision_defect"].ExactZero {
		t.Fatal("collision zero")
	}
	i.LogBad = "-4096"
	r, e = CalculateExact(i)
	if e != nil || r.Bounds["confidentiality"].Ticks != -4095*grid {
		t.Fatal(r, e)
	}
	i.H2 = "4096"
	i.HMin = "4096"
	i.LogIdealAttacker = "-4096"
	i.LogIdealDoubleRun = "-4096"
	i.LogIdealIntegrity = "-4096"
	i.Delta2 = "4096"
	i.DeltaMin = "4096"
	r, e = CalculateExact(i)
	if e != nil || r.Bounds["integrity_min"].Ticks != 0 || r.Bounds["collision_defect"].Ticks != -3840*grid {
		t.Fatal(r, e)
	}
}
func TestExactValidation(t *testing.T) {
	cases := []func(*ExactInput){func(i *ExactInput) { i.Schema = "unknown" }, func(i *ExactInput) { i.K = 128 }, func(i *ExactInput) { i.H2 = "4096.000001" }, func(i *ExactInput) { i.H2 = "NaN" }, func(i *ExactInput) { i.HMin = "513" }, func(i *ExactInput) { i.DeltaMin = "19" }, func(i *ExactInput) { i.LogBad = "1" }, func(i *ExactInput) { i.LogIdealDoubleRun = "-1e-5" }, func(i *ExactInput) { delete(i.Claims, "joint_entropy") }, func(i *ExactInput) { i.Claims["joint_entropy"] = "qualified" }, func(i *ExactInput) { i.H2 = "1.0000001" }}
	for n, f := range cases {
		i := modelFixture()
		f(&i)
		if _, e := CalculateExact(i); e == nil {
			t.Fatal(n)
		}
	}
}
func TestExactJSON(t *testing.T) {
	raw, _ := json.Marshal(modelFixture())
	if _, e := ParseExactInput(raw); e != nil {
		t.Fatal(e)
	}
	s := string(raw)
	cases := []string{s + "{}", strings.Replace(s, `"bits":256`, `"bits":256,"bits":512`, 1), strings.Replace(s, `"bits"`, `"BITS"`, 1), strings.Replace(s, `"h2":"512"`, `"h2":512`, 1), strings.Replace(s, `"bad_event":"hypothetical"`, `"bad_event":"hypothetical","bad_event":"hypothetical"`, 1), strings.Replace(s, `"bits":256`, `"bits":256,"authorise":true`, 1), strings.Replace(s, `"bits":256`, `"bits":null`, 1), strings.Repeat(" ", 8193), `[]`, `null`, strings.Replace(s, `"bits":256`, `"bits":{}`, 1)}
	for n, x := range cases {
		if _, e := ParseExactInput([]byte(x)); e == nil {
			t.Fatal(n)
		}
	}
}
func FuzzExactModelJSON(f *testing.F) {
	b, _ := json.Marshal(modelFixture())
	f.Add(b)
	f.Add([]byte(`{"claims":null}`))
	f.Fuzz(func(t *testing.T, b []byte) {
		i, e := ParseExactInput(b)
		if e == nil {
			out, e := json.Marshal(i)
			if e != nil {
				t.Fatal(e)
			}
			if _, e = ParseExactInput(out); e != nil {
				t.Fatal(e)
			}
		}
	})
}
func BenchmarkExactAssessment(b *testing.B) {
	i := modelFixture()
	for n := 0; n < b.N; n++ {
		if _, e := CalculateExact(i); e != nil {
			b.Fatal(e)
		}
	}
}

func TestNemesisSeparatedGames(t *testing.T) {
	i := modelFixture()
	i.H2 = "255"
	i.HMin = "255"
	i.Delta2 = "1"
	i.DeltaMin = "1"
	i.LogIdealAttacker = "-inf"
	i.LogIdealDoubleRun = "-2"
	i.LogIdealIntegrity = "-128"
	i.LogBad = "-inf"
	i.ReferenceScope = "same-classical-exact"
	i.IntegrityReference = i.ExtractionReference
	r, e := CalculateExact(i)
	if e != nil {
		t.Fatal(e)
	}
	c := r.Bounds["confidentiality"]
	if c.ExactZero || c.Ticks < -grid {
		t.Fatal(c)
	}
	if r.Bounds["integrity_min"].Ticks != -127*grid {
		t.Fatal(r.Bounds)
	}
	if len(r.ZeroHypotheses) != 2 {
		t.Fatal(r.ZeroHypotheses)
	}
	if r.Metrics["confidentiality"].Metric == r.Metrics["leftover_distance"].Metric {
		t.Fatal("metric conflation")
	}
	i.LogIdealDoubleRun = "-inf"
	r, e = CalculateExact(i)
	if e != nil || !r.Bounds["confidentiality"].ExactZero || r.Bounds["integrity_min"].ExactZero {
		t.Fatal(r, e)
	}
	i.LogIdealAttacker = "-5"
	r, e = CalculateExact(i)
	if e != nil || r.Bounds["confidentiality"].Ticks != -5*grid {
		t.Fatal(r, e)
	}
}
func TestNemesisReferenceConsistency(t *testing.T) {
	i := modelFixture()
	i.H2 = "0"
	i.HMin = "0"
	i.Delta2 = "0"
	i.DeltaMin = "0"
	i.ReferenceScope = "same-classical-exact"
	i.IntegrityReference = i.ExtractionReference
	if _, e := CalculateExact(i); e == nil {
		t.Fatal("inconsistent same reference accepted")
	}
	i.Delta2 = "256"
	i.DeltaMin = "256"
	if _, e := CalculateExact(i); e != nil {
		t.Fatal(e)
	}
	i.ReferenceScope = "distinct-hypothetical"
	if _, e := CalculateExact(i); e == nil {
		t.Fatal("identical reference names")
	}
	i.IntegrityReference = "other"
	i.Delta2 = "0"
	i.DeltaMin = "0"
	if _, e := CalculateExact(i); e != nil {
		t.Fatal(e)
	}
	i.ReferenceScope = "unknown"
	if _, e := CalculateExact(i); e == nil {
		t.Fatal("unknown model")
	}
}
func TestNemesisLegacyAndMissingFields(t *testing.T) {
	raw, _ := json.Marshal(modelFixture())
	s := string(raw)
	for _, bad := range []string{strings.Replace(s, AxiomSchema, "keyforge-axiom-model-v1", 1), strings.Replace(s, `"log_ideal_double_run":"-80",`, "", 1), strings.Replace(s, `"log_ideal_integrity"`, `"log_epsilon"`, 1)} {
		i, e := ParseExactInput([]byte(bad))
		if e == nil {
			if _, e = CalculateExact(i); e == nil {
				t.Fatal("old or incomplete model accepted")
			}
		}
	}
}
