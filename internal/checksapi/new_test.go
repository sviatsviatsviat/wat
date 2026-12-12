package checksapi

import (
	"context"
	"errors"
	"testing"
)

func TestNew_nameSummaryAndRun(t *testing.T) {
	boom := errors.New("boom")
	for _, want := range []error{nil, boom} {
		c := New("m", "size", "Sizes", true, func(context.Context, *Repo) error { return want })
		if c.Name != "m.size" || c.Summary != "Sizes" || !c.Enabled() {
			t.Fatalf("check = %+v, want the qualified name, the summary and enabled", c)
		}
		if err := c.Run(context.Background(), NewRepo(t.TempDir(), c.Name)); !errors.Is(err, want) {
			t.Fatalf("Run = %v, want %v", err, want)
		}
	}
}

func TestNew_aDisabledCheckDoesNothing(t *testing.T) {
	ran := false
	c := New("m", "off", "", false, func(context.Context, *Repo) error { ran = true; return nil })
	if err := c.Run(context.Background(), NewRepo(t.TempDir(), c.Name)); err != nil || ran || c.Enabled() {
		t.Fatalf("Run = %v, ran = %t, Enabled = %t; want a check that is off and does not run", err, ran, c.Enabled())
	}
}

func TestCheck_literalIsEnabled(t *testing.T) {
	if !(Check{}).Enabled() {
		t.Fatal("a Check literal must be enabled")
	}
}
