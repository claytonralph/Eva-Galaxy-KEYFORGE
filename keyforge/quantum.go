package keyforge

import (
	"context"
	"errors"
	"fmt"
)

// QuantumReport is diagnostic evidence only. No raw samples, commitments, or
// caller-supplied entropy estimates are published. It cannot authorise generation.
type QuantumReport struct {
	Schema               string   `json:"schema"`
	Label                string   `json:"label"`
	Provenance           string   `json:"provenance"`
	Requested            int      `json:"requested_batches"`
	Accepted             int      `json:"diagnostic_batches"`
	Status               string   `json:"status"`
	Failure              string   `json:"failure,omitempty"`
	Credit               int      `json:"secret_entropy_credit_bits"`
	GenerationAuthorised bool     `json:"generation_authorised"`
	Missing              []string `json:"missing_evidence"`
}

func NewQuantumReport(provenance string, rounds int) QuantumReport {
	// Do not echo arbitrary labels, paths, or adapter metadata.
	if provenance != "synthetic-fixture" && provenance != "public-dataset" {
		provenance = "untrusted"
	}
	return QuantumReport{Schema: "keyforge-quantum-diagnostics-v1", Label: LabLabel, Provenance: provenance, Requested: rounds, Status: "rejected", Missing: []string{"authenticated physical source and capture provenance", "calibrated source-specific health policy", "joint conditional collision/min-entropy bounds with side information", "independent uniform seed assurance", "common-mode failure probability model", "independent scientific and implementation review"}}
}

// DiagnosePublicPair processes complete, aligned public batches only. It never
// extracts or exports any keys. The caller must not provide secret samples.
func DiagnosePublicPair(ctx context.Context, a, b []byte, rounds int, provenance string) (QuantumReport, error) {
	r := NewQuantumReport(provenance, rounds)
	fail := func(s string) (QuantumReport, error) { r.Failure = s; return r, errors.New(s) }
	if rounds < 2 || rounds > MaxMonitorBatches || len(a) != rounds*SampleBytes || len(b) != rounds*SampleBytes {
		return fail("invalid complete batch dimensions")
	}
	m, _ := NewMonitor("source-a", "source-b")
	for i := 0; i < rounds; i++ {
		if ctx.Err() != nil {
			return fail("campaign cancelled")
		}
		lo, hi := i*SampleBytes, (i+1)*SampleBytes
		if _, e := m.Observe(ctx, monitorSample{"source-a", a[lo:hi]}, monitorSample{"source-b", b[lo:hi]}); e != nil {
			return fail("batch diagnostics failed")
		}
		r.Accepted++
	}
	if ctx.Err() != nil {
		return fail("campaign cancelled")
	}
	r.Status = "diagnostic pass only"
	return r, nil
}

// QuantumFixture emits deterministic PUBLIC test input for a fixed laboratory
// worker. It is not a hardware interface or a source of secret entropy.
func QuantumFixture(rounds int, fault string) ([]byte, error) {
	if rounds < 2 || rounds > MaxMonitorBatches {
		return nil, errors.New("invalid rounds")
	}
	switch fault {
	case "normal", "dead", "copied", "replay", "cross-replay", "shifted", "short", "oversize", "bad-frame", "trailing":
	default:
		return nil, errors.New("unknown fixture")
	}
	n := rounds * SampleBytes
	frame := make([]byte, 8+2*n)
	copy(frame, []byte("EGQ1"))
	frame[4] = byte(rounds)
	a, b := frame[8:8+n], frame[8+n:]
	for i := 0; i < rounds; i++ {
		lo, hi := i*SampleBytes, (i+1)*SampleBytes
		copy(a[lo:hi], PublicFixture(fmt.Sprintf("quantum-a-%d", i), SampleBytes))
		copy(b[lo:hi], PublicFixture(fmt.Sprintf("quantum-b-%d", i), SampleBytes))
	}
	switch fault {
	case "dead":
		clear(b[SampleBytes : 2*SampleBytes])
	case "copied":
		copy(b[SampleBytes:2*SampleBytes], a[SampleBytes:2*SampleBytes])
	case "replay":
		copy(a[SampleBytes:2*SampleBytes], a[:SampleBytes])
	case "cross-replay":
		copy(b[SampleBytes:2*SampleBytes], a[:SampleBytes])
	case "shifted":
		copy(b[SampleBytes+1:2*SampleBytes], a[SampleBytes:2*SampleBytes-1])
	case "short":
		return frame[:len(frame)-1], nil
	case "oversize":
		return make([]byte, MaxQuantumFrame+1), nil
	case "bad-frame":
		frame[5] = 1
	case "trailing":
		return append(frame, 0), nil
	}
	return frame, nil
}

const MaxQuantumFrame = 8 + 2*MaxMonitorBatches*SampleBytes

// DecodeQuantumFrame accepts an exact, versioned, fixed-length public frame.
func DecodeQuantumFrame(frame []byte, rounds int) (a, b []byte, err error) {
	if rounds < 2 || rounds > MaxMonitorBatches || len(frame) != 8+2*rounds*SampleBytes || string(frame[:4]) != "EGQ1" || int(frame[4]) != rounds || frame[5] != 0 || frame[6] != 0 || frame[7] != 0 {
		return nil, nil, errors.New("invalid public fixture frame")
	}
	n := rounds * SampleBytes
	return frame[8 : 8+n], frame[8+n:], nil
}
