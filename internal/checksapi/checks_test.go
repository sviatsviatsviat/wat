package checksapi

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// limit is the settings of the checks of these tests.
type limit struct{ KiB int64 }

func (l *limit) Bind(b *setting.Binder) { b.Int("kib", &l.KiB, 5, "The limit.") }

func TestNew_runsWithTheSettingsOfItsInstance(t *testing.T) {
	var got []int64
	c := New("size", "Sizes", func(_ context.Context, _ *Repo, l *limit) error {
		got = append(got, l.KiB)
		return nil
	})
	if c.Name != "size" || c.Summary != "Sizes" || c.Run != nil {
		t.Fatalf("check = %+v, want the name and summary, and no Run", c)
	}

	s, run := c.Instance()
	l, ok := s.(*limit)
	if !ok || l.KiB != 5 || run == nil {
		t.Fatalf("Instance = %#v, run nil = %t, want *limit at its default and a run function", s, run == nil)
	}
	if errs := setting.Read(s, "checks.size", setting.Table{"kib": int64(9)}); len(errs) != 0 {
		t.Fatal(errs)
	}
	if err := run(context.Background(), NewRepo(t.TempDir(), "m", "size")); err != nil {
		t.Fatal(err)
	}

	other, otherRun := c.Instance()
	if other == s {
		t.Fatal("two instances share their settings")
	}
	if err := otherRun(context.Background(), NewRepo(t.TempDir(), "m", "size")); err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0] != 9 || got[1] != 5 {
		t.Fatalf("run saw limits %v, want [9 5]: each instance runs with its own settings", got)
	}
}

func TestNew_runError(t *testing.T) {
	boom := errors.New("boom")
	_, run := New("size", "", func(context.Context, *Repo, *limit) error { return boom }).Instance()
	if err := run(context.Background(), NewRepo(t.TempDir(), "m", "size")); !errors.Is(err, boom) {
		t.Fatalf("run error = %v, want %v", err, boom)
	}
}

func TestCheck_Instance_withoutSettings(t *testing.T) {
	ran := false
	c := Check{Name: "plain", Run: func(context.Context, *Repo) error { ran = true; return nil }}
	s, run := c.Instance()
	if s != nil || run == nil {
		t.Fatalf("Instance = %v, run nil = %t, want no settings and its Run", s, run == nil)
	}
	if err := run(context.Background(), NewRepo(t.TempDir(), "m", "plain")); err != nil || !ran {
		t.Fatalf("run = %v, ran = %t", err, ran)
	}
	if s, run := (Check{Name: "empty"}).Instance(); s != nil || run != nil {
		t.Fatalf("Instance of a check with neither = %v, run nil = %t, want nil and nil", s, run == nil)
	}
}
