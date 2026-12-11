package settings_test

import (
	"encoding/json/jsontext"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

func decode(raw string) (sample, error) {
	s := defaultSample()
	return s, settings.Decode("m.c", jsontext.Value(raw), &s)
}

func TestDecode_mergesOverTheDefaults(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want func(*sample)
	}{
		{name: "no table", raw: "", want: func(*sample) {}},
		{name: "an empty object", raw: "{}", want: func(*sample) {}},
		{name: "one key", raw: `{"max": 3}`, want: func(s *sample) { s.Max = 3 }},
		{name: "every kind of scalar", raw: `{"max": 3, "name": "m", "on": true}`, want: func(s *sample) { s.Max, s.Name, s.On = 3, "m", true }},
		{name: "an array replaces the default", raw: `{"globs": ["x", "y"]}`, want: func(s *sample) { s.Globs = []string{"x", "y"} }},
		{name: "an empty array replaces the default", raw: `{"globs": []}`, want: func(s *sample) { s.Globs = []string{} }},
		{
			name: "elements start from zero values",
			raw:  `{"items": [{"glob": "z"}]}`,
			want: func(s *sample) { s.Items = []sampleItem{{Glob: "z"}} },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decode(tt.raw)
			if err != nil {
				t.Fatal(err)
			}
			want := defaultSample()
			tt.want(&want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("merged = %+v, want %+v", got, want)
			}
		})
	}
}

func TestDecode_errors(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{name: "an unknown key", raw: `{"nope": 1}`, want: []string{"unknown key m.c.nope"}},
		{name: "an unknown key in an element", raw: `{"items": [{"glob": "a"}, {"glbo": "b"}]}`, want: []string{"unknown key m.c.items[2].glbo"}},
		{name: "a string for an integer", raw: `{"max": "x"}`, want: []string{"m.c.max: want an integer, got a string"}},
		{name: "a fraction for an integer", raw: `{"max": 1.5}`, want: []string{"m.c.max: want an integer, got a number"}},
		{name: "an integer for a string", raw: `{"name": 1}`, want: []string{"m.c.name: want a string, got a number"}},
		{name: "a string for a boolean", raw: `{"on": "yes"}`, want: []string{"m.c.on: want a boolean, got a string"}},
		{name: "an object for an array", raw: `{"globs": {}}`, want: []string{"m.c.globs: want an array, got an object"}},
		{name: "a number in an array of strings", raw: `{"globs": ["a", 1]}`, want: []string{"m.c.globs[2]: want a string, got a number"}},
		{name: "an array for an element", raw: `{"items": [[]]}`, want: []string{"m.c.items[1]: want an object, got an array"}},
		{name: "a wrong type in an element", raw: `{"items": [{"glob": 1}]}`, want: []string{"m.c.items[1].glob: want a string, got a number"}},
		{name: "a null for an array", raw: `{"globs": null}`, want: []string{"m.c.globs: must not be null"}},
		{name: "a null in an element", raw: `{"items": [{"glob": "a"}, {"glob": null}]}`, want: []string{"m.c.items[2].glob: must not be null"}},
		{name: "one problem of a table at a time", raw: `{"max": "x", "nope": 1}`, want: []string{"m.c.max: want an integer, got a string"}},
		{name: "a rule of a key", raw: `{"max": 0}`, want: []string{"m.c.max: must be at least 1"}},
		{name: "a rule of an enum", raw: `{"name": "z"}`, want: []string{`m.c.name: must be "n" or "m", not "z"`}},
		{name: "a rule of an element", raw: `{"items": [{"glob": ""}]}`, want: []string{"m.c.items[1].glob: must not be empty"}},
		{name: "a rule across keys", raw: `{"on": true, "globs": []}`, want: []string{"m.c: on needs the glob g"}},
		{name: "every rule that fails", raw: `{"max": 0, "name": "z"}`, want: []string{"m.c.max: must be at least 1", `m.c.name: must be "n" or "m", not "z"`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decode(tt.raw)
			if err == nil {
				t.Fatal("Decode = nil, want an error")
			}
			if got := strings.Split(err.Error(), "\n"); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("errors = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecode_validateSeesTheMergedValue(t *testing.T) {
	// The default is valid, but the file sets only the key that makes the
	// merged value invalid: the check runs on the merge, not on the file.
	_, err := decode(`{"globs": ["x"], "on": true}`)
	if err == nil || err.Error() != "m.c: on needs the glob g" {
		t.Fatalf("Decode = %v, want the rule across keys", err)
	}
}

func TestDecode_noValidateMethod(t *testing.T) {
	type plain struct {
		Dir string `json:"dir"`
	}
	s := plain{Dir: "d"}
	if err := settings.Decode("m.c", jsontext.Value(`{"dir": "x"}`), &s); err != nil || s.Dir != "x" {
		t.Fatalf("Decode = %v, dir = %q", err, s.Dir)
	}
	if err := settings.Decode("m.c", jsontext.Value(`{"nope": 1}`), &s); err == nil || err.Error() != "unknown key m.c.nope" {
		t.Fatalf("Decode = %v, want an unknown key", err)
	}
}

func TestDescribeKind(t *testing.T) {
	for raw, want := range map[string]string{`"x"`: "a string", `1`: "a number", `true`: "a boolean", `false`: "a boolean", `null`: "null", `{}`: "an object", `[]`: "an array"} {
		if got := settings.DescribeKind(jsontext.Value(raw).Kind()); got != want {
			t.Errorf("DescribeKind(%s) = %q, want %q", raw, got, want)
		}
	}
}
