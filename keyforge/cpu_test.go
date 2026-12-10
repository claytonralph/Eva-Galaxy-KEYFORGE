package keyforge

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestCPUReaderRetry(t *testing.T) {
	calls := 0
	read := cpuReader(func() (uint64, bool) { calls++; return 0x0807060504030201, calls%2 == 0 })
	b := make([]byte, 11)
	if err := read(context.Background(), b); err != nil || calls != 4 || !bytes.Equal(b, []byte{1, 2, 3, 4, 5, 6, 7, 8, 1, 2, 3}) {
		t.Fatal("retry or encoding")
	}
}
func TestCPUReaderExhaustionClears(t *testing.T) {
	calls := 0
	b := bytes.Repeat([]byte{99}, 16)
	err := cpuReader(func() (uint64, bool) { calls++; return 123, calls == 1 })(context.Background(), b)
	if err == nil || calls != cpuRetryLimit+1 || !bytes.Equal(b, make([]byte, 16)) {
		t.Fatal("retry exhaustion did not fail closed")
	}
}
func TestCPUReaderCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	b := bytes.Repeat([]byte{99}, 16)
	err := cpuReader(func() (uint64, bool) { cancel(); return 123, true })(ctx, b)
	if err == nil || !bytes.Equal(b, make([]byte, 16)) {
		t.Fatal("cancellation did not clear output")
	}
}
func TestCPUHardwareGeneration(t *testing.T) {
	for name, available := range CPUCapabilities() {
		t.Run(name, func(t *testing.T) {
			for _, bits := range []int{256, 512, 1024} {
				p := filepath.Join(t.TempDir(), "key.bin")
				e := GenerateSupplementalFile(context.Background(), "cpu-"+name, bits, p)
				if !available {
					if e == nil {
						t.Fatal("unsupported instruction accepted")
					}
					if _, err := os.Stat(p); !os.IsNotExist(err) {
						t.Fatal("unexpected file")
					}
					continue
				}
				if e != nil {
					t.Fatal(e)
				}
				b, e := os.ReadFile(p)
				if e != nil || len(b) != bits/8 {
					t.Fatal("invalid output")
				}
				clear(b)
				if e = GenerateSupplementalFile(context.Background(), "cpu-"+name, bits, p); e == nil {
					t.Fatal("overwriting output accepted")
				}
			}
		})
	}
}
