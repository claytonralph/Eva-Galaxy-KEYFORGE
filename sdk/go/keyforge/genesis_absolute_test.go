//go:build linux || windows

package keyforge

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

// Public fixtures only: exercise the exact production publication primitive.
func TestGenesisAbsoluteConcurrentPublication(t *testing.T) {
	for round := 0; round < 12; round++ {
		d := t.TempDir()
		dest := filepath.Join(d, "out.bin")
		const workers = 16
		type result struct {
			data []byte
			err  error
		}
		results := make(chan result, workers)
		start := make(chan struct{})
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				<-start
				b := bytes.Repeat([]byte{byte(i + 1)}, 32)
				e := writeWith(context.Background(), dest, b, func(w io.Writer, p []byte) (int, error) { return w.Write(p) })
				results <- result{b, e}
			}(i)
		}
		close(start)
		wg.Wait()
		close(results)
		var winner []byte
		wins := 0
		for r := range results {
			if r.err == nil {
				wins++
				winner = r.data
			}
		}
		if wins != 1 {
			t.Fatalf("round %d: %d successful publications", round, wins)
		}
		b, e := os.ReadFile(dest)
		if e != nil || !bytes.Equal(b, winner) {
			t.Fatal("wrong or partial winner")
		}
		ls, e := os.ReadDir(d)
		if e != nil || len(ls) != 1 || ls[0].Name() != "out.bin" {
			t.Fatal("unexpected staging residue")
		}
	}
	t.Log(fmt.Sprintf("12 rounds x 16 writers; exactly one intact output each round"))
}
