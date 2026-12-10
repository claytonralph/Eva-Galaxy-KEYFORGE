package keyforge

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/bits"
	"sync"
)

const MonitorHistory = 8
const MaxMonitorBatches = 64

// Monitor is a bounded, fail-latched laboratory session. It cannot issue keys.
// Adapters must cooperate with cancellation and return immutable samples until
// copied. A new monitor is an explicit new session, not an automatic recovery.
type Monitor struct {
	mu      sync.Mutex
	ids     [2]string
	history [MonitorHistory][2][32]byte
	count   int
	failed  bool
}

type MonitorReport struct {
	Label    string `json:"label"`
	Policy   string `json:"policy"`
	Sequence int    `json:"sequence"`
	Status   string `json:"status"`
	Fault    string `json:"fault,omitempty"`
	Credit   int    `json:"secret_entropy_credit_bits"`
}

func validSourceID(s string) bool {
	if len(s) < 1 || len(s) > 64 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}

func NewMonitor(a, b string) (*Monitor, error) {
	if !validSourceID(a) || !validSourceID(b) || a == b {
		return nil, errors.New("invalid distinct laboratory source IDs")
	}
	return &Monitor{ids: [2]string{a, b}}, nil
}

// Detect simple offset copies/inversions at byte lags 1..16. Not an
// independence test; thresholds are diagnostic and uncalibrated.
func shiftedFault(a, b []byte) bool {
	if len(a) != SampleBytes || len(b) != SampleBytes {
		return true
	}
	for lag := -16; lag <= 16; lag++ {
		if lag == 0 {
			continue
		}
		d, n := 0, 0
		for i, v := range a {
			j := i + lag
			if j < 0 || j >= len(b) {
				continue
			}
			d += bits.OnesCount8(v ^ b[j])
			n += 8
		}
		if d*100 < 30*n || d*100 > 70*n {
			return true
		}
	}
	return false
}

func (m *Monitor) Observe(ctx context.Context, a, b LabSource) (MonitorReport, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	r := MonitorReport{Label: LabLabel, Policy: "sentinel-v2-lab: bounded 8-batch replay window, lag +/-16 bytes, fail latch", Sequence: m.count, Status: "rejected"}
	fail := func(s string) (MonitorReport, error) { m.failed = true; r.Fault = s; return r, errors.New(s) }
	if m.failed {
		return fail("session latched")
	}
	if m.count >= MaxMonitorBatches {
		return fail("session batch limit")
	}
	q, e := acquireLab(ctx, a, b, &m.ids)
	if e != nil {
		return fail("source acquisition failed")
	}
	defer func() {
		for _, p := range q.data {
			clear(p)
		}
	}()
	if q.PairFault != "" || len(q.Health[0].Failures)+len(q.Health[1].Failures) > 0 {
		return fail("batch diagnostics failed")
	}
	if shiftedFault(q.data[0], q.data[1]) {
		return fail("shifted or inverted correlated streams")
	}
	var h [2][32]byte
	for i, p := range q.data {
		h[i] = sha256.Sum256(p)
		for j := 0; j < min(m.count, MonitorHistory); j++ {
			for _, old := range m.history[j] {
				if old == h[i] {
					return fail("replayed or cross-source reused batch")
				}
			}
		}
	}
	if e = ctx.Err(); e != nil {
		return fail("session cancelled")
	}
	m.history[m.count%MonitorHistory] = h
	m.count++
	r.Sequence = m.count
	r.Status = "diagnostic pass"
	return r, nil
}

// MonitorFixture runs public fault campaigns; no simulated data is credited.
func MonitorFixture(ctx context.Context, rounds int, fault string) ([]MonitorReport, error) {
	if rounds < 2 || rounds > MaxMonitorBatches {
		return nil, errors.New("rounds must be 2..64")
	}
	switch fault {
	case "normal", "replay", "cross-replay", "shifted", "shifted-inverted", "dead", "timeout":
	default:
		return nil, errors.New("unknown monitor fault")
	}
	m, _ := NewMonitor("a", "b")
	reports := make([]MonitorReport, 0, rounds)
	for i := 0; i < rounds; i++ {
		a := PublicFixture(fmt.Sprintf("monitor-a-%d", i), SampleBytes)
		b := PublicFixture(fmt.Sprintf("monitor-b-%d", i), SampleBytes)
		if i == 1 {
			switch fault {
			case "replay":
				a = PublicFixture("monitor-a-0", SampleBytes)
			case "cross-replay":
				b = PublicFixture("monitor-a-0", SampleBytes)
			case "shifted", "shifted-inverted":
				copy(b[1:], a[:len(a)-1])
				if fault == "shifted-inverted" {
					for j := range b {
						b[j] = ^b[j]
					}
				}
			case "dead":
				clear(b)
			}
		}
		var bs LabSource = monitorSample{"b", b}
		if fault == "timeout" && i == 1 {
			bs = FixtureSource{"b", "timeout"}
		}
		r, e := m.Observe(ctx, monitorSample{"a", a}, bs)
		reports = append(reports, r)
		if e != nil {
			return reports, e
		}
	}
	return reports, nil
}

type monitorSample struct {
	id   string
	data []byte
}

func (s monitorSample) ID() string { return s.id }
func (s monitorSample) Read(ctx context.Context, n int) ([]byte, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	return s.data, nil
}
