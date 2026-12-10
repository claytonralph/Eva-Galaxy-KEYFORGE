package keyforge

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"testing"
)

func TestMonitorCampaigns(t *testing.T) {
	for _, fault := range []string{"normal", "replay", "cross-replay", "shifted", "shifted-inverted", "dead", "timeout"} {
		t.Run(fault, func(t *testing.T) {
			r, e := MonitorFixture(ctx, 16, fault)
			if fault == "normal" {
				if e != nil || len(r) != 16 {
					t.Fatal("normal campaign", e)
				}
			} else if e == nil || len(r) != 2 || r[1].Status != "rejected" {
				t.Fatal("fault not rejected", r, e)
			}
			for _, v := range r {
				if v.Credit != 0 || v.Label != LabLabel {
					t.Fatal("credit")
				}
				b, e := json.Marshal(v)
				if e != nil || strings.Contains(string(b), "digest") || strings.Contains(string(b), "raw") {
					t.Fatal("report leak")
				}
			}
		})
	}
}
func TestMonitorLatchAndIDs(t *testing.T) {
	for _, id := range []string{"", "a b", "a\n", "a/", strings.Repeat("a", 65), "a"} {
		if _, e := NewMonitor("a", id); e == nil {
			t.Fatal("bad id")
		}
	}
	m, _ := NewMonitor("a", "b")
	a := FixtureSource{"a", "normal"}
	b := FixtureSource{"b", "normal"}
	if _, e := m.Observe(ctx, a, b); e != nil {
		t.Fatal(e)
	}
	if _, e := m.Observe(ctx, a, b); e == nil {
		t.Fatal("replay")
	}
	if r, e := m.Observe(ctx, monitorSample{"a", PublicFixture("fresh-a", 512)}, monitorSample{"b", PublicFixture("fresh-b", 512)}); e == nil || r.Fault != "session latched" {
		t.Fatal("latch bypass")
	}
	m, _ = NewMonitor("a", "b")
	if _, e := m.Observe(ctx, b, a); e == nil {
		t.Fatal("source swap")
	}
	m, _ = NewMonitor("a", "b")
	c, cancel := context.WithCancel(ctx)
	cancel()
	if _, e := m.Observe(c, a, b); e == nil {
		t.Fatal("cancel")
	}
	if _, e := m.Observe(ctx, a, b); e == nil {
		t.Fatal("cancel latch")
	}
}
func TestMonitorBounds(t *testing.T) {
	for _, n := range []int{-1, 0, 1, 65, 1000000000} {
		if _, e := MonitorFixture(ctx, n, "normal"); e == nil {
			t.Fatal("bad limit")
		}
	}
	if _, e := MonitorFixture(ctx, 2, "nonsense"); e == nil {
		t.Fatal("bad fault")
	}
	m, _ := NewMonitor("a", "b")
	for i := 0; i < MaxMonitorBatches; i++ {
		if _, e := m.Observe(ctx, monitorSample{"a", PublicFixture(fmt.Sprintf("long-a-%d", i), 512)}, monitorSample{"b", PublicFixture(fmt.Sprintf("long-b-%d", i), 512)}); e != nil {
			t.Fatal(i, e)
		}
	}
	if _, e := m.Observe(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", "normal"}); e == nil {
		t.Fatal("limit")
	}
}
func TestMonitorConcurrency(t *testing.T) {
	m, _ := NewMonitor("a", "b")
	var wg sync.WaitGroup
	results := make(chan error, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, e := m.Observe(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", "normal"})
			results <- e
		}()
	}
	wg.Wait()
	close(results)
	pass := 0
	for e := range results {
		if e == nil {
			pass++
		}
	}
	if pass != 1 {
		t.Fatal(pass)
	}
}
func TestAcquirePartialDiscard(t *testing.T) {
	q, e := AcquireLab(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", "short"})
	if e == nil || len(q.data) != 0 {
		t.Fatal("partial data retained")
	}
	if b, e := q.ExtractPublic(ctx, 256); e == nil || b != nil {
		t.Fatal("partial extraction")
	}
}
func FuzzMonitorIDs(f *testing.F) {
	f.Add("a", "b")
	f.Add("a\n", "b")
	f.Fuzz(func(t *testing.T, a, b string) {
		m, e := NewMonitor(a, b)
		if e == nil && (!validSourceID(a) || !validSourceID(b) || a == b || m == nil) {
			t.Fatal("bad accepted")
		}
	})
}

// Identity is sampled once per acquisition; an unstable callback cannot pass
// one identity check and then silently switch the recorded identity.
type changingIDSource struct {
	calls int
	ids   []string
	data  []byte
}

func (s *changingIDSource) ID() string {
	i := s.calls
	s.calls++
	if i >= len(s.ids) {
		i = len(s.ids) - 1
	}
	return s.ids[i]
}
func (s *changingIDSource) Read(ctx context.Context, n int) ([]byte, error) { return s.data, nil }
func TestAcquireIdentitySnapshot(t *testing.T) {
	a := &changingIDSource{ids: []string{"a", "substitute"}, data: PublicFixture("a", SampleBytes)}
	b := &changingIDSource{ids: []string{"b", "substitute"}, data: PublicFixture("b", SampleBytes)}
	q, e := AcquireLab(context.Background(), a, b)
	if e != nil || q.IDs[0] != "a" || q.IDs[1] != "b" || a.calls != 1 || b.calls != 1 {
		t.Fatal("identity not captured once", e)
	}
	m, _ := NewMonitor("a", "b")
	if _, e = m.Observe(context.Background(), a, b); e == nil {
		t.Fatal("substituted ID accepted")
	}
}
