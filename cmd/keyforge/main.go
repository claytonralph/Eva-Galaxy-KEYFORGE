package main

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"time"
	k "vtmlabs.local/eva-genesis/keyforge/keyforge"
)

func emit(w io.Writer, v any) error { return json.NewEncoder(w).Encode(v) }
func run(ctx context.Context, args []string, w io.Writer) error {
	if len(args) == 1 && (args[0] == "help" || args[0] == "--help" || args[0] == "-h") {
		_, e := fmt.Fprintln(w, "KEYFORGE v0.12 Experimental | generate --mode os --bits 256 --out NEWFILE | simulate --fault normal | extract-test --bits 512 | analyse --public-file FILE --format bytes|clicks | monitor --rounds 8 --fault normal | assess --model FILE (see README) | quantum-test --rounds 8 --fault normal | extract-concat-test --bits 512 | assess-resources --model FILE | cpu-capabilities | generate --mode hybrid-supplemental --source cpu-rdseed --bits 256 --out NEWFILE | version")
		return e
	}
	if len(args) == 0 {
		return errors.New("commands: generate, simulate, analyse, extract-test, monitor, bound, assess, quantum-test, version")
	}
	if args[0] == "version" && len(args) == 1 {
		return emit(w, map[string]string{"version": k.Version, "status": "EXPERIMENTAL ONLY"})
	}
	f := flag.NewFlagSet(args[0], flag.ContinueOnError)
	f.SetOutput(io.Discard)
	parse := func() error {
		if e := f.Parse(args[1:]); e != nil || f.NArg() != 0 {
			return errors.New("invalid arguments")
		}
		return nil
	}
	switch args[0] {
	case "extract-concat-test":
		bits := f.Int("bits", 256, "")
		if e := parse(); e != nil {
			return e
		}
		r, e := k.ConcatenatedFixture(ctx, *bits)
		if e != nil {
			return e
		}
		return emit(w, r)
	case "assess-resources":
		path := f.String("model", "", "")
		if e := parse(); e != nil {
			return e
		}
		raw, e := k.ReadPublic(*path)
		if e != nil {
			return e
		}
		i, e := k.ParseResourceInput(raw)
		if e != nil {
			return e
		}
		r, e := k.CalculateResourceModel(i)
		if e != nil {
			return e
		}
		return emit(w, r)
	case "quantum-test":
		return quantumRun(ctx, args[1:], w)
	case "quantum-fixture-worker":
		return quantumWorker(ctx, args[1:], w)
	case "cpu-capabilities":
		if e := parse(); e != nil {
			return e
		}
		return emit(w, k.CPUCapabilities())
	case "generate":
		mode := f.String("mode", "", "")
		bits := f.Int("bits", 0, "")
		out := f.String("out", "", "")
		source := f.String("source", "", "")
		if e := parse(); e != nil {
			return e
		}
		if *mode == k.HybridSupplemental {
			if e := k.GenerateSupplementalFile(ctx, *source, *bits, *out); e != nil {
				return e
			}
			return emit(w, map[string]any{"mode": k.HybridSupplemental, "bytes": *bits / 8, "external_entropy_credit_bits": 0, "quantum_claim": false})
		}
		if *source != "" {
			return errors.New("source requires explicit hybrid-supplemental mode")
		}
		if e := k.GenerateFile(ctx, *mode, *bits, *out); e != nil {
			return e
		}
		return emit(w, map[string]any{"mode": "os", "status": "experimental local OS-generated material", "bytes": *bits / 8, "quantum_claim": false})
	case "simulate", "extract-test":
		fault := f.String("fault", "normal", "")
		bits := f.Int("bits", 256, "")
		if e := parse(); e != nil {
			return e
		}
		q, e := k.AcquireLab(ctx, k.FixtureSource{Name: "a", Fault: "normal"}, k.FixtureSource{Name: "b", Fault: *fault})
		if e != nil {
			return e
		}
		if args[0] == "simulate" {
			if e = emit(w, q); e != nil {
				return e
			}
			if q.PairFault != "" || len(q.Health[0].Failures)+len(q.Health[1].Failures) > 0 {
				return errors.New("laboratory diagnostic failure")
			}
			return nil
		}
		b, e := q.ExtractPublic(ctx, *bits)
		if e != nil {
			return e
		}
		return emit(w, map[string]any{"label": k.LabLabel, "seed_assurance": "deterministic public fixtures; no security bound applies", "test_vector_hex": hex.EncodeToString(b), "diagnostics": q})
	case "analyse":
		p := f.String("public-file", "", "")
		format := f.String("format", "bytes", "")
		if e := parse(); e != nil {
			return e
		}
		b, e := k.ReadPublic(*p)
		if e != nil {
			return e
		}
		switch *format {
		case "bytes":
			h := k.Diagnose(b)
			if e = emit(w, h); e != nil {
				return e
			}
			if len(h.Failures) > 0 {
				return errors.New("laboratory diagnostic failure")
			}
			return nil
		case "clicks":
			r, e := k.AnalyseClicks(b)
			if e != nil {
				return e
			}
			return emit(w, r)
		default:
			return errors.New("unknown format")
		}
	case "monitor":
		rounds := f.Int("rounds", 8, "")
		fault := f.String("fault", "normal", "")
		if e := parse(); e != nil {
			return e
		}
		reports, e := k.MonitorFixture(ctx, *rounds, *fault)
		if err := emit(w, reports); err != nil {
			return err
		}
		return e
	case "assess":
		path := f.String("model", "", "")
		if e := parse(); e != nil {
			return e
		}
		raw, e := k.ReadPublic(*path)
		if e != nil {
			return e
		}
		input, e := k.ParseExactInput(raw)
		if e != nil {
			return e
		}
		report, e := k.CalculateExact(input)
		if e != nil {
			return e
		}
		return emit(w, report)
	case "bound":
		return errors.New("legacy AXIOM v1 disabled; use assess with keyforge-axiom-model-v2")
	default:
		return errors.New("unknown command")
	}
}
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt)
	defer cancel()
	ctx, stop := context.WithTimeout(ctx, 10*time.Second)
	defer stop()
	if e := run(ctx, os.Args[1:], os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, "KEYFORGE:", e)
		os.Exit(1)
	}
}
