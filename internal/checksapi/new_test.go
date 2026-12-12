package checksapi

import (
	"context"
	"errors"
	"testing"
)

func TestNew_nameSummaryAndRun(t *testing.T) {
	boom := errors.New("boom")
	for _, want := range []error{nil, boom} {
		c := New("m", "size", "Sizes", func(context.Context, *Repo) error { return want })
		if c.Name != "m.size" || c.Summary != "Sizes" {
			t.Fatalf("check = %+v, want the qualified name and the summary", c)
		}
		if err := c.Run(context.Background(), NewRepo(t.TempDir(), c.Name)); !errors.Is(err, want) {
			t.Fatalf("Run = %v, want %v", err, want)
		}
	}
}
