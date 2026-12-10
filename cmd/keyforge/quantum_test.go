package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	k "vtmlabs.local/eva-genesis/keyforge/keyforge"
)

func TestQuantumCaptureLimit(t *testing.T) {
	w := &limitedFrame{limit: 4}
	if n, e := w.Write([]byte("1234")); n != 4 || e != nil {
		t.Fatal("exact rejected")
	}
	if n, e := w.Write([]byte("5")); n != 0 || e == nil || !w.overflow || w.b.Len() != 4 {
		t.Fatal("overflow accepted")
	}
}
func TestQuantumPublicCLI(t *testing.T) {
	p, _ := k.QuantumFixture(2, "normal")
	a, b, _ := k.DecodeQuantumFrame(p, 2)
	d := t.TempDir()
	pa, pb := filepath.Join(d, "a"), filepath.Join(d, "b")
	if e := os.WriteFile(pa, a, 0600); e != nil {
		t.Fatal(e)
	}
	if e := os.WriteFile(pb, b, 0600); e != nil {
		t.Fatal(e)
	}
	args := []string{"quantum-test", "--rounds", "2", "--public-a", pa, "--public-b", pb}
	var w bytes.Buffer
	if e := run(context.Background(), args, &w); e != nil {
		t.Fatal(e)
	}
	var r k.QuantumReport
	if json.Unmarshal(w.Bytes(), &r) != nil || r.Accepted != 2 || r.GenerationAuthorised || r.Credit != 0 {
		t.Fatal("invalid report")
	}
	if bytes.Contains(w.Bytes(), []byte(d)) {
		t.Fatal("path leaked")
	}
	w.Reset()
	args[6] = pa
	if e := run(context.Background(), args, &w); e == nil {
		t.Fatal("copy accepted")
	}
}
