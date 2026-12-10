package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIModes(t *testing.T) {
	ctx := context.Background()
	var w bytes.Buffer
	p := filepath.Join(t.TempDir(), "key")
	if e := run(ctx, []string{"generate", "--mode", "os", "--bits", "256", "--out", p}, &w); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(p)
	if e != nil || len(b) != 32 || bytes.Contains(w.Bytes(), b) || strings.Contains(w.String(), "hex") {
		t.Fatal("output leak")
	}
	clear(b)
	for _, a := range [][]string{{"generate", "--mode", "hybrid-experimental", "--bits", "256", "--out", p}, {"generate", "--bits", "256", "--out", p}, {"extract-test", "--out", p}, {"bound"}, {"analyse", "--public-file", p + "missing"}} {
		w.Reset()
		if e := run(ctx, a, &w); e == nil {
			t.Fatal("invalid mode accepted")
		}
	}
	w.Reset()
	if e := run(ctx, []string{"extract-test", "--bits", "512"}, &w); e != nil || !json.Valid(w.Bytes()) || !strings.Contains(w.String(), "TEST ONLY") {
		t.Fatal("lab report")
	}
}
