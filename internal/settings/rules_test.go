package settings_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

func TestRules(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "at least passes", err: settings.AtLeast(1, 1)},
		{name: "at least fails", err: settings.AtLeast(0, 1), want: "must be at least 1"},
		{name: "not empty passes", err: settings.NotEmpty("x")},
		{name: "not empty fails", err: settings.NotEmpty(""), want: "must not be empty"},
		{name: "one of passes", err: settings.OneOf("a", "a", "b")},
		{name: "one of two", err: settings.OneOf("c", "a", "b"), want: `must be "a" or "b", not "c"`},
		{name: "one of three", err: settings.OneOf("d", "a", "b", "c"), want: `must be "a", "b" or "c", not "d"`},
		{name: "one of one", err: settings.OneOf("b", "a"), want: `must be "a", not "b"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want == "" {
				if tt.err != nil {
					t.Fatalf("error = %v, want nil", tt.err)
				}
				return
			}
			if tt.err == nil || tt.err.Error() != tt.want {
				t.Fatalf("error = %v, want %q", tt.err, tt.want)
			}
		})
	}
}

func TestEach(t *testing.T) {
	check := settings.NotEmpty
	if err := settings.Each([]string{"a", "b"}, check); err != nil {
		t.Fatalf("Each of valid elements = %v", err)
	}
	if err := settings.Each([]string(nil), check); err != nil {
		t.Fatalf("Each of no element = %v", err)
	}
	err := settings.Each([]string{"", "a", ""}, check)
	if err == nil || strings.Count(err.Error(), "must not be empty") != 2 {
		t.Fatalf("Each reports %v, want one error for each empty element", err)
	}
}

func TestField(t *testing.T) {
	if err := settings.Field("k", nil); err != nil {
		t.Fatalf("Field of nil = %v", err)
	}
	tests := []struct {
		name string
		err  error
		want []string
	}{
		{name: "one error", err: errors.New("bad"), want: []string{"k: bad"}},
		{name: "each joined error", err: errors.Join(errors.New("a"), errors.New("b")), want: []string{"k: a", "k: b"}},
		{name: "a named key nests", err: settings.Field("sub", errors.New("bad")), want: []string{"k.sub: bad"}},
		{name: "nested joins flatten", err: errors.Join(errors.Join(errors.New("a")), settings.Field("s", errors.New("b"))), want: []string{"k: a", "k.s: b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Split(settings.Field("k", tt.err).Error(), "\n")
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("Field = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestElems(t *testing.T) {
	check := func(s string) error {
		if s == "" {
			return settings.Field("name", errors.New("empty"))
		}
		if s == "x" {
			return errors.New("bad")
		}
		return nil
	}
	if err := settings.Elems("items", []string{"a"}, check); err != nil {
		t.Fatalf("Elems of valid elements = %v", err)
	}
	err := settings.Elems("items", []string{"a", "", "x"}, check)
	if want := "items[2].name: empty\nitems[3]: bad"; err == nil || err.Error() != want {
		t.Fatalf("Elems = %v, want %q", err, want)
	}
}
