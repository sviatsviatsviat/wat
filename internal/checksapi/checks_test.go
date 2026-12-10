package checksapi

import (
	"context"
	"errors"
	"strings"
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
			src := &settingtest.Source{Module: "m", Tables: map[string]setting.Table{"checks.size": tt.table}}
			var got int64
			c := New(src, "size", "Sizes", func(_ context.Context, _ *Repo, l *limit) error {
				got = l.KiB
				return nil
			})
			if c.Name != "m/size" || c.Summary != "Sizes" || len(src.Errs) != 0 {
				t.Fatalf("check = %+v with errors %v, want the name and summary", c, src.Errs)
			}
			if err := c.Run(context.Background(), NewRepo(t.TempDir(), "m/size")); err != nil {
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
		{name: "Plain", check: Plain(&settingtest.Source{}, "plain", "", func(context.Context, *Repo) error { return nil })},
		{name: "Plain error", check: Plain(&settingtest.Source{}, "plain", "", func(context.Context, *Repo) error { return boom }), wantErr: boom},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.check.Run(context.Background(), NewRepo(t.TempDir(), tt.check.Name)); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Run = %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestPlain_runs(t *testing.T) {
	ran := false
	c := Plain(&settingtest.Source{}, "plain", "Plain", func(context.Context, *Repo) error { ran = true; return nil })
	if err := c.Run(context.Background(), NewRepo(t.TempDir(), "m/plain")); err != nil || !ran {
		t.Fatalf("Run = %v, ran = %t", err, ran)
	}
}

func TestCheck_takesItsNameAndEnabledFromTheSource(t *testing.T) {
	src := &settingtest.Source{Module: "m", Off: []string{"off"}}
	var ran []string
	plain := func(name string) Check {
		return Plain(src, name, "", func(context.Context, *Repo) error { ran = append(ran, name); return nil })
	}
	settings := func(name string) Check {
		return New(src, name, "", func(context.Context, *Repo, *limit) error { ran = append(ran, name); return nil })
	}
	tests := []struct {
		check Check
		want  bool
	}{
		{plain("on"), true},
		{plain("off"), false},
		{settings("on"), true},
		{settings("off"), false},
	}
	for _, tt := range tests {
		ran = nil
		c := tt.check
		if !strings.HasPrefix(c.Name, "m/") || c.Enabled() != tt.want {
			t.Fatalf("check %s: Enabled %t; want a name in module m and %t", c.Name, c.Enabled(), tt.want)
		}
		if err := c.Run(context.Background(), NewRepo(t.TempDir(), c.Name)); err != nil || (len(ran) == 1) != tt.want {
			t.Fatalf("Run of %s = %v, ran %v; want it to run only when enabled", c.Name, err, ran)
		}
	}
}

func TestCheck_literalIsEnabled(t *testing.T) {
	if !(Check{}).Enabled() {
		t.Fatal("a Check literal must be enabled")
	}
}
