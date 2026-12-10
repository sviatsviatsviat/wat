package checksapi

import (
	"context"
	"errors"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

func TestNew_bindsItsSettingsThroughTheSource(t *testing.T) {
	tests := []struct {
		name  string
		table setting.Table
		want  int64
	}{
		{name: "defaults", want: 5},
		{name: "configured", table: setting.Table{kibKey: int64(9)}, want: 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := &settingtest.Source{Tables: map[string]setting.Table{"checks.size": tt.table}}
			var got int64
			c := New(src, "size", "Sizes", func(_ context.Context, _ *Repo, l *limit) error {
				got = l.KiB
				return nil
			})
			if c.Name != "size" || c.Summary != "Sizes" || len(src.Errs) != 0 {
				t.Fatalf("check = %+v with errors %v, want the name and summary", c, src.Errs)
			}
			if err := c.Run(context.Background(), NewRepo(t.TempDir(), "m", "size")); err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Fatalf("run saw limit %d, want %d", got, tt.want)
			}
		})
	}
}

func TestNew_unknownKey(t *testing.T) {
	src := &settingtest.Source{Tables: map[string]setting.Table{"checks.size": {"nope": true}}}
	New(src, "size", "", func(context.Context, *Repo, *limit) error { return nil })
	if len(src.Errs) != 1 || src.Errs[0].Error() != "unknown key checks.size.nope" {
		t.Fatalf("errors = %v, want one unknown key", src.Errs)
	}
}

func TestCheck_Run(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		check   Check
		wantErr error
	}{
		{name: "New", check: New(&settingtest.Source{}, "size", "", func(context.Context, *Repo, *limit) error { return nil })},
		{name: "New error", check: New(&settingtest.Source{}, "size", "", func(context.Context, *Repo, *limit) error { return boom }), wantErr: boom},
		{name: "Plain", check: Plain("plain", "", func(context.Context, *Repo) error { return nil })},
		{name: "Plain error", check: Plain("plain", "", func(context.Context, *Repo) error { return boom }), wantErr: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.check.Run(context.Background(), NewRepo(t.TempDir(), "m", tt.check.Name)); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPlain_runs(t *testing.T) {
	ran := false
	c := Plain("plain", "Plain", func(context.Context, *Repo) error { ran = true; return nil })
	if err := c.Run(context.Background(), NewRepo(t.TempDir(), "m", "plain")); err != nil || !ran {
		t.Fatalf("Run = %v, ran = %t", err, ran)
	}
}

func TestCheck_Valid(t *testing.T) {
	tests := []struct {
		name  string
		check Check
		want  bool
	}{
		{name: "zero", check: Check{}},
		{name: "literal with a name", check: Check{Name: "empty", Summary: "s"}},
		{name: "New", check: New(&settingtest.Source{}, "size", "", func(context.Context, *Repo, *limit) error { return nil }), want: true},
		{name: "Plain", check: Plain("plain", "", func(context.Context, *Repo) error { return nil }), want: true},
		{name: "Plain without run", check: Plain("plain", "", nil)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.check.Valid(); got != tt.want {
				t.Fatalf("Valid = %t, want %t", got, tt.want)
			}
		})
	}
}
