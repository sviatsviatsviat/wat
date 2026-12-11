package setting_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

func TestRules(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{name: "at least passes", err: setting.AtLeast(1, 1)},
		{name: "at least fails", err: setting.AtLeast(0, 1), want: "must be at least 1"},
		{name: "not empty passes", err: setting.NotEmpty("x")},
		{name: "not empty fails", err: setting.NotEmpty(""), want: "must not be empty"},
		{name: "one of passes", err: setting.OneOf("a", "a", "b")},
		{name: "one of two", err: setting.OneOf("c", "a", "b"), want: `must be "a" or "b", not "c"`},
		{name: "one of three", err: setting.OneOf("d", "a", "b", "c"), want: `must be "a", "b" or "c", not "d"`},
		{name: "one of one", err: setting.OneOf("b", "a"), want: `must be "a", not "b"`},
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
	check := setting.NotEmpty
	if err := setting.Each([]string{"a", "b"}, check); err != nil {
		t.Fatalf("Each of valid elements = %v", err)
	}
	if err := setting.Each([]string(nil), check); err != nil {
		t.Fatalf("Each of no element = %v", err)
	}
	err := setting.Each([]string{"", "a", ""}, check)
	if err == nil || strings.Count(err.Error(), "must not be empty") != 2 {
		t.Fatalf("Each reports %v, want one error for each empty element", err)
	}
}

func TestField(t *testing.T) {
	if err := setting.Field("k", nil); err != nil {
		t.Fatalf("Field of nil = %v", err)
	}
	tests := []struct {
		name string
		err  error
		want []string
	}{
		{name: "one error", err: errors.New("bad"), want: []string{"k: bad"}},
		{name: "each joined error", err: errors.Join(errors.New("a"), errors.New("b")), want: []string{"k: a", "k: b"}},
		{name: "a named key nests", err: setting.Field("sub", errors.New("bad")), want: []string{"k.sub: bad"}},
		{name: "nested joins flatten", err: errors.Join(errors.Join(errors.New("a")), setting.Field("s", errors.New("b"))), want: []string{"k: a", "k.s: b"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := strings.Split(setting.Field("k", tt.err).Error(), "\n")
			if strings.Join(got, "|") != strings.Join(tt.want, "|") {
				t.Fatalf("Field = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestElems(t *testing.T) {
	check := func(s string) error {
		if s == "" {
			return setting.Field("name", errors.New("empty"))
		}
		if s == "x" {
			return errors.New("bad")
		}
		return nil
	}
	if err := setting.Elems("items", []string{"a"}, check); err != nil {
		t.Fatalf("Elems of valid elements = %v", err)
	}
	err := setting.Elems("items", []string{"a", "", "x"}, check)
	if want := "items[2].name: empty\nitems[3]: bad"; err == nil || err.Error() != want {
		t.Fatalf("Elems = %v, want %q", err, want)
	}
}
