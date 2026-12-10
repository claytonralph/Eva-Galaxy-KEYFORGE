package keyforge

import (
	"context"
	"errors"
	"testing"
)

func TestNemesisPatchRejectsSharedSeed(t *testing.T) {
	ctx := context.Background()
	n := 4096 + 256 - 1
	z := PublicFixture("s", (n+7)/8)
	z[len(z)-1] &= byte(0xff << uint((8-n%8)%8))
	x1 := Bits{PublicFixture("x1", 512), 4096}
	x2 := Bits{PublicFixture("x2", 512), 4096}
	if _, e := JointChecked(ctx, []Bits{x1, x2}, []Bits{{z, n}, {z, n}}, 256); !errors.Is(e, ErrSeedReuse) {
		t.Fatal("shared seed accepted")
	}
	z2 := PublicFixture("s2", (n+7)/8)
	z2[len(z2)-1] &= byte(0xff << uint((8-n%8)%8))
	if _, e := JointChecked(ctx, []Bits{x1, x1}, []Bits{{z, n}, {z2, n}}, 256); !errors.Is(e, ErrSeedReuse) {
		t.Fatal("duplicate input accepted")
	}
	if _, e := JointChecked(ctx, []Bits{x1, x2}, []Bits{{z, n}, {z2, n}}, 256); e != nil {
		t.Fatal(e)
	}
}
