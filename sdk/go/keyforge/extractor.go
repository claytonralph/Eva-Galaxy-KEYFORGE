package keyforge

import (
	"bytes"
	"context"
	"errors"
)

const MaxInputBits = 8192
const MaxOutputBits = 1024
const MaxSources = 8

// Bits uses MSB-first bytes and zero low-order padding.
type Bits struct {
	Data []byte
	N    int
}

func (b Bits) valid(max int) bool {
	return b.N > 0 && b.N <= max && len(b.Data) == (b.N+7)/8 && (b.N%8 == 0 || b.Data[len(b.Data)-1]&byte((1<<(8-b.N%8))-1) == 0)
}
func bit(b []byte, i int) byte { return (b[i/8] >> uint(7-i%8)) & 1 }
func Toeplitz(ctx context.Context, x, seed Bits, k int) ([]byte, error) {
	return toeplitzBounded(ctx, x, seed, k, MaxInputBits)
}

func toeplitzBounded(ctx context.Context, x, seed Bits, k, maxInput int) ([]byte, error) {
	if !x.valid(maxInput) || k < 1 || k > MaxOutputBits || !seed.valid(maxInput+MaxOutputBits-1) || seed.N != x.N+k-1 {
		return nil, errors.New("invalid bit lengths or padding")
	}
	out := make([]byte, (k+7)/8)
	for r := 0; r < k; r++ {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		var v byte
		for c := 0; c < x.N; c++ {
			v ^= bit(x.Data, c) & bit(seed.Data, r-c+x.N-1)
		}
		out[r/8] |= v << uint(7-r%8)
	}
	return out, nil
}

// JointTest is strictly public research material. Seed independence is not certified.
func JointTest(ctx context.Context, x, seeds []Bits, k int) ([]byte, error) {
	if len(x) < 2 || len(x) > MaxSources || len(x) != len(seeds) || k < 1 || k > MaxOutputBits {
		return nil, errors.New("invalid joint input")
	}
	out := make([]byte, (k+7)/8)
	for i := range x {
		y, e := Toeplitz(ctx, x[i], seeds[i], k)
		if e != nil {
			return nil, e
		}
		for j := range y {
			out[j] ^= y[j]
		}
	}
	return out, nil
}

// ErrSeedReuse: Theorem 20 two-universality requires mutually independent uniform
// seeds. Equal seeds make XOR_i T x_i = T(x_1 XOR x_2), so any pair whose
// difference is publicly known yields a constant output (NEMESIS-I F-02).
var ErrSeedReuse = errors.New("joint extraction requires distinct per-source seeds and inputs")

// JointChecked is the only joint path for pipelines. Rejecting equality is a conservative lab policy, not an independence test.
// It cannot show seeds are fresh, uniform or independent.
func JointChecked(ctx context.Context, x, seeds []Bits, k int) ([]byte, error) {
	if len(x) < 2 || len(x) > MaxSources || len(x) != len(seeds) || k < 1 || k > MaxOutputBits {
		return nil, errors.New("invalid joint input")
	}
	for i := range x {
		if !x[i].valid(MaxInputBits) || !seeds[i].valid(MaxInputBits+MaxOutputBits-1) || seeds[i].N != x[i].N+k-1 {
			return nil, errors.New("invalid bit lengths or padding")
		}
	}
	for i := range seeds {
		for j := i + 1; j < len(seeds); j++ {
			if seeds[i].N == seeds[j].N && bytes.Equal(seeds[i].Data, seeds[j].Data) {
				return nil, ErrSeedReuse
			}
			if x[i].N == x[j].N && bytes.Equal(x[i].Data, x[j].Data) {
				return nil, ErrSeedReuse
			}
		}
	}
	return JointTest(ctx, x, seeds, k)
}
