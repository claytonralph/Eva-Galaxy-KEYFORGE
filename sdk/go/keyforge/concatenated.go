package keyforge

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
)

// MaxJointBits bounds the public research operation; no secret generation path uses it.
const MaxJointBits = MaxSources * MaxInputBits

// concatPublic constructs an MSB-first snapshot, including non-byte-aligned boundaries.
// Callers must not mutate supplied slices concurrently.
func concatPublic(x []Bits) (Bits, error) {
	if len(x) < 2 || len(x) > MaxSources {
		return Bits{}, errors.New("invalid source count")
	}
	n := 0
	for _, b := range x {
		if !b.valid(MaxInputBits) {
			return Bits{}, errors.New("invalid source bits")
		}
		n += b.N
	}
	p := make([]byte, (n+7)/8)
	offset := 0
	for _, b := range x {
		for j := 0; j < b.N; j++ {
			p[(offset+j)/8] |= bit(b.Data, j) << uint(7-(offset+j)%8)
		}
		offset += b.N
	}
	return Bits{p, n}, nil
}

// ConcatenatedPublicTest is a raw mathematical test operation. It neither tests
// seed independence nor qualifies inputs. Never supply secret material.
func ConcatenatedPublicTest(ctx context.Context, x []Bits, seed Bits, k int) ([]byte, error) {
	p, e := concatPublic(x)
	if e != nil {
		return nil, e
	}
	return toeplitzBounded(ctx, p, seed, k, MaxJointBits)
}

type ConcatenatedReport struct {
	Label                string   `json:"label"`
	SourceBits           int      `json:"source_bits"`
	OutputBits           int      `json:"output_bits"`
	SeedBits             int      `json:"seed_bits"`
	SeparateSeedBits     int      `json:"separate_seed_bits"`
	SavedSeedBits        int      `json:"saved_seed_bits"`
	CommitmentSHA256     [32]byte `json:"public_commitment_sha256"`
	Seed                 []byte   `json:"public_seed_base64"`
	Vector               []byte   `json:"public_vector_base64"`
	SecretEntropyCredit  int      `json:"secret_entropy_credit_bits"`
	GenerationAuthorised bool     `json:"generation_authorised"`
	SeedAssurance        string   `json:"seed_assurance"`
}

// ConcatenatedFixture obtains built-in public fixtures, snapshots them, then
// requests OS random seed bytes. The seed and vector are PUBLIC. No external
// adapter or actual physical source enters this operation.
func ConcatenatedFixture(ctx context.Context, k int) (ConcatenatedReport, error) {
	return concatenatedFixture(ctx, k, rand.Read)
}
func concatenatedFixture(ctx context.Context, k int, read func([]byte) (int, error)) (ConcatenatedReport, error) {
	var r ConcatenatedReport
	if _, e := KeyBytes(k); e != nil {
		return r, e
	}
	if e := ctx.Err(); e != nil {
		return r, e
	}
	q, e := AcquireLab(ctx, FixtureSource{Name: "a", Fault: "normal"}, FixtureSource{Name: "b", Fault: "normal"})
	if e != nil {
		return r, e
	}
	if !q.fixtureOnly || q.PairFault != "" || len(q.Health) != 2 || len(q.Health[0].Failures)+len(q.Health[1].Failures) > 0 {
		return r, errors.New("fixture diagnostics failed")
	}
	x := []Bits{{q.data[0], len(q.data[0]) * 8}, {q.data[1], len(q.data[1]) * 8}}
	p, e := concatPublic(x)
	if e != nil {
		return r, e
	}
	commitment := sha256.Sum256(p.Data)
	if !bytes.Equal(commitment[:], q.commitment[:]) {
		return r, errors.New("fixture commitment mismatch")
	}
	n := p.N + k - 1
	s := make([]byte, (n+7)/8)
	if e := ctx.Err(); e != nil {
		return r, e
	}
	got, e := read(s)
	if e != nil || got != len(s) {
		clear(s)
		return r, errors.New("public seed acquisition failed")
	}
	s[len(s)-1] &= byte(0xff << uint((8-n%8)%8))
	v, e := toeplitzBounded(ctx, p, Bits{s, n}, k, MaxJointBits)
	if e != nil {
		return r, e
	}
	return ConcatenatedReport{Label: LabLabel, SourceBits: p.N, OutputBits: k, SeedBits: n, SeparateSeedBits: p.N + 2*(k-1), SavedSeedBits: k - 1, CommitmentSHA256: commitment, Seed: s, Vector: v, SeedAssurance: "OS seed requested after private snapshot of built-in public fixtures; no physical entropy or information-theoretic independence assurance"}, nil
}
