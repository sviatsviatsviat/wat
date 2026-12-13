package settings_test

import (
	"encoding/json/jsontext"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

func TestDecode_mergesOverTheDefaults(t *testing.T) {
	type item struct {
		Glob string `json:"glob"`
		Mode string `json:"mode"`
	}
	type table struct {
		Max   int      `json:"max"`
		Globs []string `json:"globs"`
		Items []item   `json:"items"`
	}
	defaults := func() table {
		return table{Max: 10, Globs: []string{"g"}, Items: []item{{Glob: "a", Mode: "lines"}}}
	}
	tests := []struct {
		name string
		raw  string
		want func(*table)
	}{
		{name: "no table", raw: "", want: func(*table) {}},
		{name: "an empty object", raw: "{}", want: func(*table) {}},
		{name: "one key", raw: `{"max": 3}`, want: func(s *table) { s.Max = 3 }},
		{name: "an array replaces the default", raw: `{"globs": ["x", "y"]}`, want: func(s *table) { s.Globs = []string{"x", "y"} }},
		{name: "an empty array replaces the default", raw: `{"globs": []}`, want: func(s *table) { s.Globs = []string{} }},
		{name: "elements start from zero values", raw: `{"items": [{"glob": "z"}]}`, want: func(s *table) { s.Items = []item{{Glob: "z"}} }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := defaults()
			if err := settings.Decode("m.c", jsontext.Value(tt.raw), &got); err != nil {
				t.Fatal(err)
			}
			want := defaults()
			tt.want(&want)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("merged = %+v, want %+v", got, want)
			}
		})
	}
}

func TestDecode_validatesTheMergedValue(t *testing.T) {
	for _, tt := range []struct{ name, def, raw, want string }{
		{name: "from the table", def: "d", raw: `{"dir": "rejected"}`, want: "m.c: bad dir"},
		{name: "from the defaults", def: rejectedDir, raw: "", want: "m.c: bad dir"},
		{name: "the table fixes the default", def: rejectedDir, raw: `{"dir": "d"}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := stubSettings{Dir: tt.def}
			err := settings.Decode("m.c", jsontext.Value(tt.raw), &s)
			switch {
			case tt.want == "" && err != nil:
				t.Fatalf("Decode = %v, want nil", err)
			case tt.want != "" && (err == nil || err.Error() != tt.want):
				t.Fatalf("Decode = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestDecode_decodeError(t *testing.T) {
	// json/v2 words its messages differently from run to run, so only the
	// path prefix and the place json names are stable.
	for _, tt := range []struct{ name, raw, where string }{
		{name: "an unknown key", raw: `{"nope": 1}`, where: `"nope"`},
		{name: "a wrong type", raw: `{"dir": 1}`, where: `"/dir"`},
		{name: "a decode problem skips Validate", raw: `{"dir": "rejected", "nope": 1}`, where: `"nope"`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			err := settings.Decode("m.c", jsontext.Value(tt.raw), &stubSettings{})
			if err == nil || strings.Contains(err.Error(), "\n") || !strings.HasPrefix(err.Error(), "m.c: json: ") || !strings.Contains(err.Error(), tt.where) {
				t.Fatalf("Decode = %v, want one json error at %s", err, tt.where)
			}
		})
	}
}
