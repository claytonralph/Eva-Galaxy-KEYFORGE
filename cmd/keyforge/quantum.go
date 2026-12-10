package main

import (
	"bytes"
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"
	k "vtmlabs.local/eva-genesis/keyforge/keyforge"
)

// Capture only a fixed-size public frame. No arbitrary adapter execution.
type limitedFrame struct {
	b        bytes.Buffer
	limit    int
	overflow bool
}

func (w *limitedFrame) Write(p []byte) (int, error) {
	if len(p) > w.limit-w.b.Len() {
		w.overflow = true
		return 0, errors.New("public worker output exceeded limit")
	}
	return w.b.Write(p)
}

func fixtureProcess(ctx context.Context, rounds int, fault string) ([]byte, error) {
	if rounds < 2 || rounds > k.MaxMonitorBatches {
		return nil, errors.New("invalid rounds")
	}
	switch fault {
	case "normal", "dead", "copied", "replay", "cross-replay", "shifted", "short", "oversize", "bad-frame", "trailing", "hang", "failure":
	default:
		return nil, errors.New("unknown fixture fault")
	}
	exe, e := os.Executable()
	if e != nil {
		return nil, errors.New("worker unavailable")
	}
	c, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	cmd := exec.CommandContext(c, exe, "quantum-fixture-worker", "--rounds", strconv.Itoa(rounds), "--fault", fault)
	cmd.WaitDelay = 250 * time.Millisecond
	out := &limitedFrame{limit: 8 + 2*rounds*k.SampleBytes}
	cmd.Stdout = out
	cmd.Stderr = io.Discard
	e = cmd.Run()
	if e != nil || c.Err() != nil || out.overflow {
		return nil, errors.New("public fixture worker failed or timed out")
	}
	return out.b.Bytes(), nil
}

func quantumWorker(ctx context.Context, args []string, w io.Writer) error {
	f := flag.NewFlagSet("worker", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	rounds := f.Int("rounds", 0, "")
	fault := f.String("fault", "", "")
	if f.Parse(args) != nil || f.NArg() != 0 || *rounds < 2 || *rounds > k.MaxMonitorBatches {
		return errors.New("invalid worker arguments")
	}
	switch *fault {
	case "hang": // Direct child deliberately ignores cancellation; parent kills it.
		time.Sleep(30 * time.Second)
		return errors.New("fixture hang")
	case "failure":
		return errors.New("fixture failure")
	}
	p, e := k.QuantumFixture(*rounds, *fault)
	if e != nil {
		return e
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	n, e := w.Write(p)
	if e != nil || n != len(p) {
		return errors.New("fixture write failed")
	}
	return nil
}

func quantumRun(ctx context.Context, args []string, w io.Writer) error {
	f := flag.NewFlagSet("quantum-test", flag.ContinueOnError)
	f.SetOutput(io.Discard)
	rounds := f.Int("rounds", 8, "")
	fault := f.String("fault", "normal", "")
	pa := f.String("public-a", "", "")
	pb := f.String("public-b", "", "")
	if f.Parse(args) != nil || f.NArg() != 0 || *rounds < 2 || *rounds > k.MaxMonitorBatches {
		return errors.New("invalid quantum-test arguments")
	}
	provenance := "synthetic-fixture"
	if *pa != "" || *pb != "" {
		provenance = "public-dataset"
	}
	r := k.NewQuantumReport(provenance, *rounds)
	reject := func(s string) error {
		r.Failure = s
		if e := emit(w, r); e != nil {
			return e
		}
		return errors.New(s)
	}
	var a, b []byte
	if provenance == "public-dataset" {
		if *pa == "" || *pb == "" || *fault != "normal" {
			return reject("two public files required; fixture faults unavailable")
		}
		var e error
		a, e = k.ReadPublic(*pa)
		if e != nil {
			return reject("public input rejected")
		}
		defer clear(a)
		b, e = k.ReadPublic(*pb)
		if e != nil {
			return reject("public input rejected")
		}
		defer clear(b)
	} else {
		frame, e := fixtureProcess(ctx, *rounds, *fault)
		if e != nil {
			return reject("fixture acquisition rejected")
		}
		defer clear(frame)
		a, b, e = k.DecodeQuantumFrame(frame, *rounds)
		if e != nil {
			return reject("fixture frame rejected")
		}
	}
	r, e := k.DiagnosePublicPair(ctx, a, b, *rounds, provenance)
	if x := emit(w, r); x != nil {
		return x
	}
	return e
}
