package checksapi

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

func TestNew_bindsItsSettings(t *testing.T) {
	c := New("size", "Sizes", func(context.Context, *Repo, *limit) error { return nil })
	if c.Name != "size" || c.Summary != "Sizes" {
		t.Fatalf("check = %+v, want the name and summary", c)
	}
	doc, err := setting.Write(c)
	if err != nil {
		t.Fatal(err)
	}
	want := setting.Doc{Entries: []setting.Entry{{Key: kibKey, Doc: "The limit.", Value: int64(5)}}}
	if !reflect.DeepEqual(doc, want) {
		t.Fatalf("Write = %+v, want %+v", doc, want)
	}
}

func TestNew_runsWithTheSettingsReadIntoIt(t *testing.T) {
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
			var got int64
			c := New("size", "", func(_ context.Context, _ *Repo, l *limit) error {
				got = l.KiB
				return nil
			})
			if errs := setting.Read(c, "checks.size", tt.table); len(errs) != 0 {
				t.Fatal(errs)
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
	c := New("size", "", func(context.Context, *Repo, *limit) error { return nil })
	errs := setting.Read(c, "checks.size", setting.Table{"nope": true})
	if len(errs) != 1 || errs[0].Error() != "unknown key checks.size.nope" {
		t.Fatalf("Read errors = %v, want one unknown key", errs)
	}
}

func TestCheck_Run(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name    string
		check   Check
		wantErr error
	}{
		{name: "New", check: New("size", "", func(context.Context, *Repo, *limit) error { return nil })},
		{name: "New error", check: New("size", "", func(context.Context, *Repo, *limit) error { return boom }), wantErr: boom},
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

func TestPlain_declaresNoKeys(t *testing.T) {
	ran := false
	c := Plain("plain", "Plain", func(context.Context, *Repo) error { ran = true; return nil })
	doc, err := setting.Write(c)
	if err != nil || len(doc.Entries) != 0 || len(doc.Arrays) != 0 {
		t.Fatalf("Write = %+v, %v, want an empty doc", doc, err)
	}
	if errs := setting.Read(c, "checks.plain", setting.Table{kibKey: int64(1)}); len(errs) != 1 {
		t.Fatalf("Read errors = %v, want the unknown key", errs)
	}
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
		{name: "New", check: New("size", "", func(context.Context, *Repo, *limit) error { return nil }), want: true},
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
