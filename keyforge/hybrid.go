package keyforge

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"time"
)

// HybridSupplemental uses the OS CSPRNG as the sole credited randomness source.
// It is a live experimental combiner, not a physically qualified extractor.
const HybridSupplemental = "hybrid-supplemental"

// HardwareSource reports supported adapter syntax, not device presence or qualification.
func HardwareSource() string { return "" } // External devices deferred to 1.2.

type hardwareReader func(context.Context, []byte) error

// GenerateSupplementalFile acquires two live external batches, checks them,
// and combines the second batch with an OS batch using separate Toeplitz seeds.
// A fresh OS mask is applied after extraction. No external entropy is credited.
// The original physically-qualified hybrid mode remains fail closed.
func GenerateSupplementalFile(ctx context.Context, source string, bits int, path string) error {
	if _, err := KeyBytes(bits); err != nil {
		return err
	}
	if _, err := safeDestination(path); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	c, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if source != "cpu-rdseed" && source != "cpu-rdrand" {
		return errors.New("external hardware sources are not enabled in 1.0")
	}
	read, closeSource, err := openCPU(source)
	if err != nil {
		return err
	}
	defer closeSource()
	b, err := supplemental(c, bits, read, rand.Read)
	if err != nil {
		return err
	}
	defer clear(b)
	return writeNew(c, path, b)
}

func supplemental(ctx context.Context, k int, external hardwareReader, osRead func([]byte) (int, error)) ([]byte, error) {
	n, err := KeyBytes(k)
	if err != nil {
		return nil, err
	}
	if err = ctx.Err(); err != nil {
		return nil, err
	}
	first, second, osBatch := make([]byte, SampleBytes), make([]byte, SampleBytes), make([]byte, SampleBytes)
	defer clear(first)
	defer clear(second)
	defer clear(osBatch)
	for _, b := range [][]byte{first, second} {
		if err = external(ctx, b); err != nil {
			return nil, errors.New("external source unavailable or incomplete")
		}
		if err = ctx.Err(); err != nil {
			return nil, err
		}
		if len(Diagnose(b).Failures) != 0 {
			return nil, errors.New("external source health check failed")
		}
	}
	if PairFault(first, second) != "" || shiftedFault(first, second) {
		return nil, errors.New("external batches repeated or correlated")
	}
	fill := func(b []byte) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		got, e := osRead(b)
		if e != nil || got != len(b) {
			return errors.New("OS randomness unavailable")
		}
		return ctx.Err()
	}
	if err = fill(osBatch); err != nil {
		return nil, err
	}
	if len(Diagnose(osBatch).Failures) != 0 || PairFault(osBatch, first) != "" || PairFault(osBatch, second) != "" || shiftedFault(osBatch, first) || shiftedFault(osBatch, second) {
		return nil, errors.New("joint source health check failed")
	}
	seedBits := SampleBytes*8 + k - 1
	a, b := make([]byte, (seedBits+7)/8), make([]byte, (seedBits+7)/8)
	defer clear(a)
	defer clear(b)
	for _, s := range [][]byte{a, b} {
		if err = fill(s); err != nil {
			return nil, err
		}
		s[len(s)-1] &= 0xfe
	}
	if bytes.Equal(a, b) {
		return nil, ErrSeedReuse
	}
	out, err := JointChecked(ctx, []Bits{{osBatch, SampleBytes * 8}, {second, SampleBytes * 8}}, []Bits{{a, seedBits}, {b, seedBits}}, k)
	if err != nil {
		return nil, err
	}
	mask := make([]byte, n)
	defer clear(mask)
	if err = fill(mask); err != nil {
		clear(out)
		return nil, err
	}
	for i := range out {
		out[i] ^= mask[i]
	}
	if err = ctx.Err(); err != nil {
		clear(out)
		return nil, err
	}
	return out, nil
}
