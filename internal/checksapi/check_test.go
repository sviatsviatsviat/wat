package checksapi

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestCheck_Run_namesItsOwnFindings(t *testing.T) {
	boom := errors.New("boom")
	repo := NewRepo("/r")
	first := New("m", "first", "", func(_ context.Context, repo *Repo) error {
		repo.Fail("a.md:1", "bad")
		return nil
	})
	second := New("m", "second", "", func(_ context.Context, repo *Repo) error {
		repo.Fail("", "worse")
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
}
