package keyforge

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math/big"
	"regexp"
)

// The exact calculator is a conditional model only. It has no generation authority.
const AxiomSchema = "keyforge-axiom-model-v2"
const grid = 256
const precision = 128
const fineBits = 32
const fineGrid int64 = 1 << fineBits

var decimalPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]{0,3})(\.[0-9]{1,6})?$`)
var referencePattern = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{0,63}$`)
var claimIDs = []string{"joint_entropy", "independent_uniform_seeds", "ideal_attacker_game", "ideal_double_run_game", "bad_event", "min_entropy", "integrity_model", "reference_scope"}

type ExactInput struct {
	Schema              string            `json:"schema"`
	K                   int               `json:"bits"`
	H2                  string            `json:"h2"`
	HMin                string            `json:"hmin"`
	LogIdealAttacker    string            `json:"log_ideal_attacker"`
	LogIdealDoubleRun   string            `json:"log_ideal_double_run"`
	LogIdealIntegrity   string            `json:"log_ideal_integrity"`
	ReferenceScope      string            `json:"reference_scope"`
	ExtractionReference string            `json:"extraction_reference"`
	IntegrityReference  string            `json:"integrity_reference"`
	LogBad              string            `json:"log_bad_event"`
	Delta2              string            `json:"delta2"`
	DeltaMin            string            `json:"delta_min"`
	Claims              map[string]string `json:"claims"`
}

// LogUpper represents a probability or defect upper limit of 2^(Ticks/256).
// ExactZero is reserved for an algebraic zero, not an observed absence of failures.
type LogUpper struct {
	Ticks       int  `json:"log2_upper_ticks"`
	Denominator int  `json:"ticks_per_bit"`
	ExactZero   bool `json:"exact_zero"`
}
type Metric struct {
	Metric    string `json:"metric"`
	Game      string `json:"game"`
	Reference string `json:"reference"`
}
type ExactReport struct {
	Schema               string              `json:"schema"`
	Label                string              `json:"label"`
	Input                ExactInput          `json:"input"`
	SecretEntropyCredit  int                 `json:"secret_entropy_credit_bits"`
	GenerationAuthorised bool                `json:"generation_authorised"`
	ResearchSources      map[string]string   `json:"research_source_sha256"`
	Bounds               map[string]LogUpper `json:"bounds"`
	Metrics              map[string]Metric   `json:"metrics"`
	ZeroHypotheses       []string            `json:"exact_zero_hypotheses"`
}

func rat(n int64) *big.Rat       { return new(big.Rat).SetInt64(n) }
func add(a, b *big.Rat) *big.Rat { return new(big.Rat).Add(a, b) }
func sub(a, b *big.Rat) *big.Rat { return new(big.Rat).Sub(a, b) }
func mul(a, b *big.Rat) *big.Rat { return new(big.Rat).Mul(a, b) }
func pow2(n int) *big.Rat {
	z := new(big.Int).Lsh(big.NewInt(1), uint(abs(n)))
	if n >= 0 {
		return new(big.Rat).SetInt(z)
	}
	return new(big.Rat).SetFrac(big.NewInt(1), z)
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
func parseDecimal(s string) (*big.Rat, error) {
	if !decimalPattern.MatchString(s) {
		return nil, errors.New("invalid exact decimal")
	}
	r, ok := new(big.Rat).SetString(s)
	if !ok || r.Cmp(rat(-4096)) < 0 || r.Cmp(rat(4096)) > 0 {
		return nil, errors.New("decimal outside [-4096,4096]")
	}
	return r, nil
}
func floorRat(r *big.Rat) int64 { q := new(big.Int).Div(r.Num(), r.Denom()); return q.Int64() }
func ceilRat(r *big.Rat) int64  { return -floorRat(new(big.Rat).Neg(r)) }

// sqrtUp encloses sqrt(r) by exact integer square-root and outward dyadic rounding.
// The adaptive scale preserves relative resolution even for extremely small values.
func sqrtUp(r *big.Rat) *big.Rat {
	if r.Sign() == 0 {
		return rat(0)
	}
	shift := precision - (r.Num().BitLen()-r.Denom().BitLen())/2
	q := mul(r, pow2(2*shift))
	n := new(big.Int).Quo(q.Num(), q.Denom())
	z := new(big.Int).Sqrt(n)
	z2 := new(big.Int).Mul(z, z)
	if new(big.Rat).SetInt(z2).Cmp(q) < 0 {
		z.Add(z, big.NewInt(1))
	}
	return mul(new(big.Rat).SetInt(z), pow2(-shift))
}

// Root interval for 2^(1/2), ..., 2^(1/2^32), scaled by 2^128.
// Integer square roots provide lower bounds and integer ceilings upper bounds.
func rootIntervals() [fineBits][2]*big.Int {
	var out [fineBits][2]*big.Int
	scale := new(big.Int).Lsh(big.NewInt(1), precision)
	lo := new(big.Int).Lsh(big.NewInt(2), precision)
	hi := new(big.Int).Set(lo)
	for i := range out {
		lo = new(big.Int).Sqrt(new(big.Int).Mul(lo, scale))
		target := new(big.Int).Mul(hi, scale)
		hi = new(big.Int).Sqrt(target)
		if new(big.Int).Mul(hi, hi).Cmp(target) < 0 {
			hi.Add(hi, big.NewInt(1))
		}
		out[i] = [2]*big.Int{lo, hi}
	}
	return out
}

var roots = rootIntervals()

func fineExp(t int64, upper bool) *big.Rat {
	whole := t / fineGrid
	frac := t % fineGrid
	if frac < 0 {
		whole--
		frac += fineGrid
	}
	out := rat(1)
	which := 0
	if upper {
		which = 1
	}
	scale := new(big.Int).Lsh(big.NewInt(1), precision)
	for i := 0; i < fineBits; i++ {
		if frac&((fineGrid/2)>>i) != 0 {
			out.Mul(out, new(big.Rat).SetFrac(roots[i][which], scale))
		}
	}
	return mul(out, pow2(int(whole)))
}
func gridExp(t int, upper bool) *big.Rat { return fineExp(int64(t)*(fineGrid/grid), upper) }
func expUp(x *big.Rat) *big.Rat          { return fineExp(ceilRat(mul(x, rat(fineGrid))), true) }
func expLog(s string) (*big.Rat, error) {
	if s == "-inf" {
		return rat(0), nil
	}
	x, e := parseDecimal(s)
	if e != nil || x.Sign() > 0 {
		return nil, errors.New("invalid log probability")
	}
	return expUp(x), nil
}
func capOne(r *big.Rat) *big.Rat {
	if r.Cmp(rat(1)) > 0 {
		return rat(1)
	}
	return r
}
func encodeUpper(r *big.Rat) LogUpper {
	if r.Sign() == 0 {
		return LogUpper{Denominator: grid, ExactZero: true}
	}
	// Find the least grid point whose rigorously lower-enclosed power exceeds r.
	// For valid model inputs every nonzero bound is >=2^-4096 and <=2^1024.
	lo, hi := -16384*grid, 16384*grid
	for lo < hi {
		m := lo + (hi-lo)/2
		if gridExp(m, false).Cmp(r) >= 0 {
			hi = m
		} else {
			lo = m + 1
		}
	}
	return LogUpper{Ticks: lo, Denominator: grid}
}
func CalculateExact(i ExactInput) (ExactReport, error) {
	fail := func() (ExactReport, error) {
		return ExactReport{}, errors.New("invalid or incomplete hypothetical model")
	}
	if i.Schema != AxiomSchema || len(i.Claims) != len(claimIDs) {
		return fail()
	}
	if _, e := KeyBytes(i.K); e != nil {
		return fail()
	}
	for _, id := range claimIDs {
		if i.Claims[id] != "hypothetical" {
			return fail()
		}
	}
	h, e := parseDecimal(i.H2)
	if e != nil {
		return fail()
	}
	hm, e := parseDecimal(i.HMin)
	if e != nil {
		return fail()
	}
	d, e := parseDecimal(i.Delta2)
	if e != nil {
		return fail()
	}
	dm, e := parseDecimal(i.DeltaMin)
	if e != nil {
		return fail()
	}
	if h.Sign() < 0 || hm.Sign() < 0 || hm.Cmp(h) > 0 || d.Sign() < 0 || dm.Cmp(d) < 0 {
		return fail()
	}
	// A source entropy lower bound is not an entropy upper bound. Only apply
	// the classical data-processing consistency check when the input expressly
	// declares exact classical entropies for the same deterministic mapping.
	if !referencePattern.MatchString(i.ExtractionReference) || !referencePattern.MatchString(i.IntegrityReference) {
		return fail()
	}
	k := rat(int64(i.K))
	switch i.ReferenceScope {
	case "same-classical-exact":
		if i.ExtractionReference != i.IntegrityReference || d.Cmp(sub(k, h)) < 0 || dm.Cmp(sub(k, hm)) < 0 {
			return fail()
		}
	case "distinct-hypothetical":
		if i.ExtractionReference == i.IntegrityReference {
			return fail()
		}
	default:
		return fail()
	}
	a, e := expLog(i.LogIdealAttacker)
	if e != nil {
		return fail()
	}
	bRun, e := expLog(i.LogIdealDoubleRun)
	if e != nil {
		return fail()
	}
	eps, e := expLog(i.LogIdealIntegrity)
	if e != nil {
		return fail()
	}
	a = capOne(a)
	bRun = capOne(bRun)
	p, e := expLog(i.LogBad)
	if e != nil {
		return fail()
	}
	eps = capOne(eps)
	p = capOne(p)
	collision := expUp(sub(k, h))
	defect := sub(expUp(d), rat(1))
	variance := rat(0)
	// epsilon is an upper bound on the positive contraction's mean, not its exact value.
	// max_{0<=mu<=eps} mu*(1-mu) is eps*(1-eps) up to 1/2, then 1/4.
	half := new(big.Rat).SetFrac64(1, 2)
	if eps.Cmp(half) <= 0 {
		variance = mul(eps, sub(rat(1), eps))
	} else {
		variance = new(big.Rat).SetFrac64(1, 4)
	}
	b := map[string]*big.Rat{
		"collision_defect":            collision,
		"confidentiality":             capOne(add(add(a, sqrtUp(mul(bRun, collision))), mul(rat(2), p))),
		"integrity_loose":             capOne(add(eps, sqrtUp(mul(defect, eps)))),
		"integrity_centred_candidate": capOne(add(eps, sqrtUp(mul(defect, variance)))),
		"integrity_min":               capOne(mul(expUp(dm), eps)),
		"leftover_distance":           capOne(expUp(sub(mul(sub(k, hm), half), rat(1)))),
	}
	best := b["integrity_loose"]
	if b["integrity_min"].Cmp(best) < 0 {
		best = b["integrity_min"]
	}
	b["integrity_best_standard"] = best
	bounds := make(map[string]LogUpper, len(b))
	for name, v := range b {
		bounds[name] = encodeUpper(v)
	}
	claims := make(map[string]string, len(i.Claims))
	for k, v := range i.Claims {
		claims[k] = v
	}
	i.Claims = claims
	metrics := map[string]Metric{
		"collision_defect":  {"conditional_collision_defect_upper", "extraction averaged over independent uniform public seeds", i.ExtractionReference},
		"confidentiality":   {"real_vs_ideal_confidentiality_advantage_upper", "conditional Theorems 10/13; ordinary and double-run games", i.ExtractionReference},
		"leftover_distance": {"trace_distance_to_uniform_upper", "unsmoothed cq leftover hash lemma", i.ExtractionReference},
	}
	for _, name := range []string{"integrity_loose", "integrity_centred_candidate", "integrity_min", "integrity_best_standard"} {
		metrics[name] = Metric{"forgery_success_probability_upper", "conditional integrity model: " + name, i.IntegrityReference}
	}
	zeros := []string{}
	for _, z := range []struct{ name, value string }{{"log_ideal_attacker", i.LogIdealAttacker}, {"log_ideal_double_run", i.LogIdealDoubleRun}, {"log_ideal_integrity", i.LogIdealIntegrity}, {"log_bad_event", i.LogBad}} {
		if z.value == "-inf" {
			zeros = append(zeros, z.name)
		}
	}
	return ExactReport{Schema: AxiomSchema, Metrics: metrics, ZeroHypotheses: zeros, Label: "HYPOTHETICAL UNREVIEWED MODEL ONLY; not entropy evidence or generation approval; exact zero is conditional on declared hypotheses; metrics are not interchangeable", Input: i, ResearchSources: map[string]string{
		"OMEGA-I-05":      "132156fa07149d626a039c1b8e5268c226d8d417241bdce4990c7102e0129b41",
		"OMEGA-I-06":      "24c63a8b325b8102979359a90d02892c94a5bf91bb459caac9d4803037e3d94f",
		"OMEGA-I-18":      "685f834a8048a895a9291316909988abb7e7f3cedd4deebbd45aa6ea3dc4190f",
		"AXIOM-DRAFT-TEX": "abdd21da4f3b10e6f5aefe1d26cb625afd0ab993ed687172ff249e2e78546d33"}, Bounds: bounds}, nil
}

// ParseExactInput rejects unknown, missing, duplicate and case-variant fields.
// Only a flat object with one flat claims object is accepted; no path or evidence loading.
func ParseExactInput(raw []byte) (ExactInput, error) {
	var out ExactInput
	bad := errors.New("invalid exact model JSON")
	if len(raw) == 0 || len(raw) > 8192 {
		return out, bad
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var walk func(int) error
	walk = func(depth int) error {
		if depth > 2 {
			return bad
		}
		t, e := dec.Token()
		if e != nil {
			return bad
		}
		if t != json.Delim('{') {
			return bad
		}
		seen := map[string]bool{}
		for dec.More() {
			t, e := dec.Token()
			s, ok := t.(string)
			if e != nil || !ok || seen[s] {
				return bad
			}
			seen[s] = true
			if depth == 0 && s == "claims" {
				if e := walk(1); e != nil {
					return e
				}
				continue
			}
			if depth == 0 {
				switch s {
				case "schema", "bits", "h2", "hmin", "log_ideal_attacker", "log_ideal_double_run", "log_ideal_integrity", "reference_scope", "extraction_reference", "integrity_reference", "log_bad_event", "delta2", "delta_min":
				default:
					return bad
				}
			} else {
				ok = false
				for _, id := range claimIDs {
					if s == id {
						ok = true
					}
				}
				if !ok {
					return bad
				}
			}
			v, e := dec.Token()
			if e != nil {
				return bad
			}
			if depth == 0 && s == "bits" {
				if _, ok := v.(json.Number); !ok {
					return bad
				}
			} else if _, ok := v.(string); !ok {
				return bad
			}
		}
		t, e = dec.Token()
		if e != nil || t != json.Delim('}') {
			return bad
		}
		if (depth == 0 && len(seen) != 14) || (depth == 1 && len(seen) != len(claimIDs)) {
			return bad
		}
		return nil
	}
	if e := walk(0); e != nil {
		return out, e
	}
	if _, e := dec.Token(); e != io.EOF {
		return out, bad
	}
	if e := json.Unmarshal(raw, &out); e != nil {
		return out, bad
	}
	return out, nil
}
