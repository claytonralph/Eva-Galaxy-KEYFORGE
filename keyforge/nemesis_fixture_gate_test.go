package keyforge

import (
	"context"
	"testing"
)

// Even an external adapter returning byte-identical public fixture data is not
// authorised to access the deterministic extraction path.
type externalPublicFixture struct{ id string }

func (s externalPublicFixture) ID() string { return s.id }
func (s externalPublicFixture) Read(_ context.Context, n int) ([]byte, error) {
	return PublicFixture(s.id, n), nil
}
func TestNemesisExternalFixtureGate(t *testing.T) {
	ctx := context.Background()
	q, e := AcquireLab(ctx, externalPublicFixture{"a"}, externalPublicFixture{"b"})
	if e != nil {
		t.Fatal(e)
	}
	if q.PairFault != "" || len(q.Health[0].Failures)+len(q.Health[1].Failures) != 0 {
		t.Fatal("fixture did not pass diagnostics")
	}
	if v, e := q.ExtractPublic(ctx, 256); e == nil || v != nil {
		t.Fatal("external adapter entered fixed-seed path")
	}
	q, e = AcquireLab(ctx, FixtureSource{"a", "normal"}, FixtureSource{"b", "normal"})
	if e != nil {
		t.Fatal(e)
	}
	if v, e := q.ExtractPublic(ctx, 256); e != nil || len(v) != 32 {
		t.Fatal("built-in fixture broken", e)
	}
}
