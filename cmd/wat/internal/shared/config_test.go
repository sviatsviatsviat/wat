package shared

import (
	"encoding/json/v2"
	"reflect"
	"strings"
	"testing"
)

const (
	unknownModuleFile    = `{"nope": {}}`
	unknownModuleProblem = `no module named "nope"`
)

func registered(t *testing.T, content string) (*config, sample, sample) {
	t.Helper()
	var file config
	if err := json.Unmarshal([]byte(content), &file.raw); err != nil {
		t.Fatal(err)
	}
	a, b := defaultSample(), defaultSample()
	file.BindSettings("a", &a)
	file.BindSettings("b", &b)
	return &file, a, b
}

func TestConfig_BindSettings(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   sample
	}{
		{name: "a module the file omits keeps its defaults", config: "{}", want: defaultSample()},
		{name: "a key the file omits keeps its default", config: `{"a": {"limit": 3}}`, want: sample{Enabled: true, Limit: 3, Names: []string{}, Plain: "p"}},
		{name: "an array replaces the default", config: `{"a": {"names": ["x", "y"], "enabled": false}}`, want: sample{Limit: 10, Names: []string{"x", "y"}, Plain: "p"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, a, b := registered(t, tt.config)
			if err := file.validate(); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, tt.want) || !reflect.DeepEqual(b, defaultSample()) {
				t.Fatalf("a = %+v, b = %+v, want %+v and the defaults", a, b, tt.want)
			}
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	tests := []struct {
		name   string
		config string
		// want holds each problem, in the order of the error, without the file name prefix.
		want []string
	}{
		{name: "every rule that fails in one module is a problem of its own", config: `{"a": {"limit": -1, "plain": ""}}`, want: []string{"a.limit: must not be negative", "a.plain: must not be empty"}},
		{name: "an unknown module", config: unknownModuleFile, want: []string{unknownModuleProblem}},
		{
			name:   "every module is reported, sorted",
			config: `{"b": {"plain": ""}, "a": {"limit": -1}, "nope": {}}`,
			want:   []string{"a.limit: must not be negative", "b.plain: must not be empty", unknownModuleProblem},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, _, _ := registered(t, tt.config)
			err := file.validate()
			if err == nil {
				t.Fatal("validate = nil, want an error")
			}
			got := strings.Split(err.Error(), "\n")
			if len(got) != len(tt.want) {
				t.Fatalf("errors = %q, want %q", got, tt.want)
			}
			for i, want := range tt.want {
				if got[i] != ".wat.json: "+want {
					t.Errorf("error %d = %q, want %q", i+1, got[i], ".wat.json: "+want)
				}
			}
		})
	}
}

func TestConfig_Validate_decodeError(t *testing.T) {
	// json/v2 words its messages differently from run to run, so only the
	// module prefix and the location are stable.
	file, _, _ := registered(t, `{"a": {"limit": "x", "typo": 1}}`)
	err := file.validate()
	if err == nil || strings.Contains(err.Error(), "\n") || !strings.HasPrefix(err.Error(), ".wat.json: a: json: ") || !strings.Contains(err.Error(), `"/limit"`) {
		t.Fatalf("validate = %v, want one problem of a at /limit", err)
	}
}

func TestConfig_Encode(t *testing.T) {
	const defaults = `{
  "a": {
    "enabled": true,
    "limit": 10,
    "names": [],
    "plain": "p"
  },
  "b": {
    "enabled": true,
    "limit": 10,
    "names": [],
    "plain": "p"
  }
}
`
	file, _, _ := registered(t, "{}")
	got, err := file.encode()
	if err != nil || string(got) != defaults {
		t.Fatalf("encode = %q, %v, want %q", got, err, defaults)
	}

	// The effective configuration reads back to itself.
	again, _, _ := registered(t, string(got))
	if err := again.validate(); err != nil {
		t.Fatal(err)
	}
	if second, err := again.encode(); err != nil || string(second) != defaults {
		t.Fatalf("second encode = %q, %v, want the same text", second, err)
	}

	// The file's values are kept, in the order the modules asked.
	merged, _, _ := registered(t, `{"b": {"limit": 3}, "a": {"enabled": false}}`)
	const want = `{
  "a": {
    "enabled": false,
    "limit": 10,
    "names": [],
    "plain": "p"
  },
  "b": {
    "enabled": true,
    "limit": 3,
    "names": [],
    "plain": "p"
  }
}
`
	if got, err := merged.encode(); err != nil || string(got) != want {
		t.Fatalf("encode = %q, %v, want %q", got, err, want)
	}
}
