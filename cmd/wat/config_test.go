package main

import (
	"encoding/json/v2"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

const (
	testConfigPath       = "project-settings.json"
	unknownModuleFile    = `{"nope": {}}`
	unknownModuleProblem = `no module named "nope"`
)

type sample struct {
	Enabled bool     `json:"enabled"`
	Limit   int64    `json:"limit"`
	Names   []string `json:"names"`
	Plain   string   `json:"plain"`
}

func defaultSample() sample {
	return sample{Enabled: true, Limit: 10, Names: []string{}, Plain: "p"}
}

type validationErrors []error

func (v validationErrors) Validate() error { return errors.Join(v...) }

func testConfig(t *testing.T, content string) *config {
	t.Helper()
	var file config
	if err := json.Unmarshal([]byte(content), &file.raw); err != nil {
		t.Fatal(err)
	}
	return &file
}

func registered(t *testing.T, content string) (*config, sample, sample) {
	t.Helper()
	file := testConfig(t, content)
	a, b := defaultSample(), defaultSample()
	file.BindSettings("a", &a)
	file.BindSettings("b", &b)
	return file, a, b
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
			if err := file.validate(testConfigPath); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, tt.want) || !reflect.DeepEqual(b, defaultSample()) {
				t.Fatalf("a = %+v, b = %+v, want %+v and the defaults", a, b, tt.want)
			}
		})
	}
}

func TestConfig_Validate(t *testing.T) {
	negative := settings.Field("limit", errors.New("must not be negative"))
	empty := settings.Field("plain", errors.New("must not be empty"))
	tests := []struct {
		name, config string
		a, b         validationErrors
		// want holds each problem, in the order of the error, without the file name prefix.
		want []string
	}{
		{
			name: "every rule that fails in one module is a problem of its own", config: "{}",
			a: validationErrors{empty, negative}, want: []string{"a.limit: must not be negative", "a.plain: must not be empty"},
		},
		{name: "an unknown module", config: unknownModuleFile, want: []string{unknownModuleProblem}},
		{
			name:   "every module is reported, sorted",
			config: unknownModuleFile,
			a:      validationErrors{negative},
			b:      validationErrors{empty},
			want:   []string{"a.limit: must not be negative", "b.plain: must not be empty", unknownModuleProblem},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := testConfig(t, tt.config)
			file.BindSettings("b", tt.b)
			file.BindSettings("a", tt.a)
			err := file.validate(testConfigPath)
			if err == nil {
				t.Fatal("validate = nil, want an error")
			}
			got := strings.Split(err.Error(), "\n")
			if len(got) != len(tt.want) {
				t.Fatalf("errors = %q, want %q", got, tt.want)
			}
			for i, want := range tt.want {
				wantError := fmt.Sprintf("%s: %s", testConfigPath, want)
				if got[i] != wantError {
					t.Errorf("error %d = %q, want %q", i+1, got[i], wantError)
				}
			}
		})
	}
}

func TestConfig_Validate_decodeError(t *testing.T) {
	// json/v2 words its messages differently from run to run, so only the
	// module prefix and the location are stable.
	file, _, _ := registered(t, `{"a": {"limit": "x", "typo": 1}}`)
	err := file.validate(testConfigPath)
	if err == nil || strings.Contains(err.Error(), "\n") || !strings.HasPrefix(err.Error(), testConfigPath+": a: json: ") || !strings.Contains(err.Error(), `"/limit"`) {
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
	if err := again.validate(testConfigPath); err != nil {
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
