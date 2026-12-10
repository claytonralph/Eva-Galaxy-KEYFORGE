package keyforge

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"math/bits"
	"time"
)

const SampleBytes = 512

// LabSource must honour context deadlines; no arbitrary physical adapter is trusted.
type LabSource interface {
	ID() string
	Read(context.Context, int) ([]byte, error)
}
type Health struct {
	Label    string   `json:"label"`
	Policy   string   `json:"policy"`
	Bytes    int      `json:"bytes"`
	Failures []string `json:"failures"`
	Credit   int      `json:"secret_entropy_credit_bits"`
}

func Diagnose(b []byte) Health {
	h := Health{Label: LabLabel, Policy: "sentinel-v1: 512 bytes, byte run <= 8, bit run <= 32, global ones 35-65%, 128-bit windows 24-104 ones, unique aligned 16-byte blocks", Bytes: len(b), Failures: []string{}}
	add := func(s string) {
		for _, x := range h.Failures {
			if x == s {
				return
			}
		}
		h.Failures = append(h.Failures, s)
	}
	if len(b) != SampleBytes {
		add("wrong sample length")
		return h
	}
	ones, br, rr := 0, 0, 0
	var last byte
	seen := map[[16]byte]bool{}
	for i, v := range b {
		ones += bits.OnesCount8(v)
		if i > 0 && v == b[i-1] {
			br++
		} else {
			br = 1
		}
		if br > 8 {
			add("repeated bytes")
		}
		for j := 0; j < 8; j++ {
			t := bit(b, i*8+j)
			if i == 0 && j == 0 || t != last {
				rr = 1
			} else {
				rr++
			}
			last = t
			if rr > 32 {
				add("bit repetition")
			}
		}
	}
	if ones*100 < 35*len(b)*8 || ones*100 > 65*len(b)*8 {
		add("bias")
	}
	for i := 0; i < len(b); i += 16 {
		var a [16]byte
		copy(a[:], b[i:i+16])
		if seen[a] {
			add("repeated block")
		}
		seen[a] = true
		s := 0
		for _, v := range a {
			s += bits.OnesCount8(v)
		}
		if s < 24 || s > 104 {
			add("adaptive proportion")
		}
	}
	return h
}
func PairFault(a, b []byte) string {
	if len(a) != SampleBytes || len(b) != SampleBytes {
		return "wrong sample length"
	}
	if bytes.Equal(a, b) {
		return "copied stream"
	}
	d := 0
	for i := range a {
		d += bits.OnesCount8(a[i] ^ b[i])
	}
	if d*100 < 30*len(a)*8 || d*100 > 70*len(a)*8 {
		return "correlated streams"
	}
	return ""
}

// PublicFixture uses SHA-256 counter blocks, never a secret entropy source.
func PublicFixture(label string, n int) []byte {
	if n < 0 || n > 2048 {
		return nil
	}
	out := make([]byte, 0, n+32)
	for i := uint32(0); len(out) < n; i++ {
		var c [4]byte
		binary.BigEndian.PutUint32(c[:], i)
		d := sha256.Sum256(append([]byte("KEYFORGE PUBLIC v1:"+label+":"), c[:]...))
		out = append(out, d[:]...)
	}
	return out[:n]
}

type FixtureSource struct {
	Name  string
	Fault string
}

func (s FixtureSource) ID() string { return s.Name }
func (s FixtureSource) Read(ctx context.Context, n int) ([]byte, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	if n != SampleBytes {
		return nil, errors.New("invalid sample size")
	}
	b := PublicFixture(s.Name, n)
	switch s.Fault {
	case "normal":
	case "dead":
		clear(b)
	case "biased":
		for i := range b {
			b[i] &= 3
		}
	case "repeat":
		for i := 16; i < len(b); i++ {
			b[i] = b[i%16]
		}
	case "short":
		b = b[:n-1]
	case "copied":
		b = PublicFixture("a", n)
	case "inverted":
		b = PublicFixture("a", n)
		for i := range b {
			b[i] = ^b[i]
		}
	case "failure":
		return nil, errors.New("simulated fault")
	case "timeout":
		<-ctx.Done()
		return nil, ctx.Err()
	default:
		return nil, errors.New("unknown fault")
	}
	return b, nil
}

type Batch struct {
	Label       string   `json:"label"`
	IDs         []string `json:"source_ids"`
	Freshness   string   `json:"acquired_utc"`
	Provenance  string   `json:"provenance"`
	Health      []Health `json:"health"`
	PairFault   string   `json:"pair_fault"`
	commitment  [32]byte
	data        [][]byte
	fixtureOnly bool
}

func AcquireLab(ctx context.Context, a, b LabSource) (Batch, error) {
	return acquireLab(ctx, a, b, nil)
}

func acquireLab(ctx context.Context, a, b LabSource, expected *[2]string) (Batch, error) {
	q := Batch{Label: LabLabel, Provenance: "public/untrusted; adapter identity is not authenticated", Freshness: time.Now().UTC().Format(time.RFC3339Nano)}
	if a == nil || b == nil {
		return q, errors.New("distinct source IDs required")
	}
	ids := [2]string{a.ID(), b.ID()}
	if !validSourceID(ids[0]) || !validSourceID(ids[1]) || ids[0] == ids[1] || (expected != nil && ids != *expected) {
		return q, errors.New("distinct source IDs required")
	}
	q.IDs = []string{ids[0], ids[1]}
	h := sha256.New()
	fixtureOnly := true
	for i, s := range []LabSource{a, b} {
		c, cancel := context.WithTimeout(ctx, 250*time.Millisecond)
		p, e := s.Read(c, SampleBytes)
		ce := c.Err()
		cancel()
		if e != nil || ce != nil || len(p) != SampleBytes {
			for _, old := range q.data {
				clear(old)
			}
			q.data = nil
			return q, errors.New("source failed, timed out or returned short batch")
		}
		p = append([]byte(nil), p...)
		// Exact built-in fixtures only: external adapters may be diagnosed, not
		// passed through the deterministic public-vector extractor.
		_, builtin := s.(FixtureSource)
		if _, ok := s.(*FixtureSource); ok {
			builtin = true
		}
		fixtureOnly = fixtureOnly && builtin && bytes.Equal(p, PublicFixture(ids[i], SampleBytes))
		q.data = append(q.data, p)
		q.Health = append(q.Health, Diagnose(p))
		h.Write(p)
	}
	copy(q.commitment[:], h.Sum(nil))
	q.fixtureOnly = fixtureOnly
	q.PairFault = PairFault(q.data[0], q.data[1])
	if q.PairFault == "" && shiftedFault(q.data[0], q.data[1]) {
		q.PairFault = "shifted or inverted correlated streams"
	}
	return q, nil
}

// ExtractPublic is a deterministic public test-vector operation, not a seeded
// randomness extractor for external data. A health pass provides no entropy credit.
func (b Batch) ExtractPublic(ctx context.Context, k int) ([]byte, error) {
	if !b.fixtureOnly {
		return nil, errors.New("deterministic extraction restricted to built-in public fixtures")
	}
	if len(b.data) != 2 || PairFault(b.data[0], b.data[1]) != "" || shiftedFault(b.data[0], b.data[1]) || len(Diagnose(b.data[0]).Failures)+len(Diagnose(b.data[1]).Failures) > 0 {
		return nil, errors.New("diagnostics failed")
	}
	if _, e := KeyBytes(k); e != nil {
		return nil, e
	}
	h := sha256.New()
	for _, p := range b.data {
		h.Write(p)
	}
	if !bytes.Equal(h.Sum(nil), b.commitment[:]) {
		return nil, errors.New("batch changed after acquisition")
	}
	var x, s []Bits
	for i, p := range b.data {
		n := len(p)*8 + k - 1
		z := PublicFixture(string(rune('A'+i))+":seed", (n+7)/8)
		z[len(z)-1] &= byte(0xff << uint((8-n%8)%8))
		x = append(x, Bits{p, len(p) * 8})
		s = append(s, Bits{z, n})
	}
	return JointChecked(ctx, x, s, k)
}
