package checks

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestNew_nameSummaryAndRun(t *testing.T) {
	boom := errors.New("boom")
	for _, want := range []error{nil, boom} {
		c := New("m", "size", "Sizes", func(context.Context, *Repo) error { return want })
		if c.Name != "m.size" || c.Summary != "Sizes" {
			t.Fatalf("check = %+v, want the qualified name and the summary", c)
		}
		if err := c.Run(context.Background(), NewRepo(t.TempDir())); !errors.Is(err, want) {
			t.Fatalf("Run = %v, want %v", err, want)
		}
	}
}

func TestCheck_Run_namesItsOwnFindings(t *testing.T) {
	boom := errors.New("boom")
	repo := NewRepo("/r")
	first := New("m", "first", "", func(_ context.Context, repo *Repo) error {
		repo.Fail("a.md:1", "bad")
		repo.Warn("a.md", 2, "odd")
		return nil
	})
	second := New("m", "second", "", func(_ context.Context, repo *Repo) error {
		repo.Fail("", "worse")
		repo.Warn("b.md", 0, "odder")
		return boom
	})

	if err := first.Run(context.Background(), repo); err != nil {
		t.Fatalf("Run = %v", err)
	}
	if err := second.Run(context.Background(), repo); !errors.Is(err, boom) {
		t.Fatalf("Run = %v, want %v", err, boom)
	}

	want := []string{"m.first: a.md:1: bad", "m.second: worse"}
	if got := repo.Findings(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Findings = %q, want %q", got, want)
	}
	wantWarnings := []Warning{{Check: "m.first", File: "a.md", Line: 2, Message: "odd"}, {Check: "m.second", File: "b.md", Message: "odder"}}
	if got := repo.Warnings(); !reflect.DeepEqual(got, wantWarnings) {
		t.Fatalf("Warnings = %v, want %v", got, wantWarnings)
	}
}
