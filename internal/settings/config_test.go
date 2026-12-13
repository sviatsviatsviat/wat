package settings_test

import (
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

func testConfig(t *testing.T, content string) *settings.Config {
	t.Helper()
	file, err := settings.Parse([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	return file
}

func registered(t *testing.T, content string) (*settings.Config, sample, sample) {
	t.Helper()
	file := testConfig(t, content)
	a, b := defaultSample(), defaultSample()
	file.BindSettings("a", &a, nil)
	file.BindSettings("b", &b, nil)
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
			if err := file.Validate(testConfigPath); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, tt.want) || !reflect.DeepEqual(b, defaultSample()) {
				t.Fatalf("a = %+v, b = %+v, want %+v and the defaults", a, b, tt.want)
			}
		})
	}
}

func TestConfig_BindSettings_replacesArrays(t *testing.T) {
	type item struct {
		Glob string `json:"glob"`
		Mode string `json:"mode"`
	}
	type table struct {
		Items []item `json:"items"`
	}
	defaults := func() table { return table{Items: []item{{Glob: "a", Mode: "lines"}}} }
	tests := []struct {
		name, config string
		want         table
	}{
		{name: "an empty object keeps the defaults", config: `{"a": {}}`, want: defaults()},
		{name: "an empty array replaces the default", config: `{"a": {"items": []}}`, want: table{Items: []item{}}},
		{name: "elements start from zero values", config: `{"a": {"items": [{"glob": "z"}]}}`, want: table{Items: []item{{Glob: "z"}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := testConfig(t, tt.config)
			got := defaults()
			file.BindSettings("a", &got, nil)
			if err := file.Validate(testConfigPath); err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("merged = %+v, %v, want %+v", got, err, tt.want)
			}
		})
	}
}

func TestConfig_BindSettings_validatesTheMergedValue(t *testing.T) {
	file := testConfig(t, `{"a": {"limit": 3}}`)
	s := defaultSample()
	var seen int64
	file.BindSettings("a", &s, func() error {
		seen = s.Limit
		return nil
	})
	if seen != 3 {
		t.Fatalf("validate saw the limit %d, want 3", seen)
	}
}

func TestConfig_BindSettings_skipsValidateOnADecodeError(t *testing.T) {
	for _, content := range []string{`{"a": {"limit": "x"}}`, `{"a": {"typo": 1}}`} {
		file := testConfig(t, content)
		s := defaultSample()
		file.BindSettings("a", &s, func() error {
			t.Errorf("%s: validate ran", content)
			return nil
		})
		if err := file.Validate(testConfigPath); err == nil {
			t.Errorf("%s: Validate = nil, want an error", content)
		}
	}
}

func TestConfig_Validate(t *testing.T) {
	negative := settings.Field("limit", errors.New("must not be negative"))
	empty := settings.Field("plain", errors.New("must not be empty"))
	tests := []struct {
		name, config string
		a, b         []error
		// want holds each problem, in the order of the error, without the file name prefix.
		want []string
	}{
		{
			name: "every rule that fails in one module is a problem of its own", config: "{}",
			a: []error{empty, negative}, want: []string{"a.limit: must not be negative", "a.plain: must not be empty"},
		},
		{name: "an unknown module", config: unknownModuleFile, want: []string{unknownModuleProblem}},
		{
			name:   "every module is reported, sorted",
			config: unknownModuleFile,
			a:      []error{negative},
			b:      []error{empty},
			want:   []string{"a.limit: must not be negative", "b.plain: must not be empty", unknownModuleProblem},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file := testConfig(t, tt.config)
			file.BindSettings("b", &sample{}, func() error { return errors.Join(tt.b...) })
			file.BindSettings("a", &sample{}, func() error { return errors.Join(tt.a...) })
			err := file.Validate(testConfigPath)
			if err == nil {
				t.Fatal("Validate = nil, want an error")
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
	err := file.Validate(testConfigPath)
	if err == nil || strings.Contains(err.Error(), "\n") || !strings.HasPrefix(err.Error(), testConfigPath+": a: json: ") || !strings.Contains(err.Error(), `"/limit"`) {
		t.Fatalf("Validate = %v, want one problem of a at /limit", err)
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
	got, err := file.Encode()
	if err != nil || string(got) != defaults {
		t.Fatalf("encode = %q, %v, want %q", got, err, defaults)
	}

	// The effective configuration reads back to itself.
	again, _, _ := registered(t, string(got))
	if err := again.Validate(testConfigPath); err != nil {
		t.Fatal(err)
	}
	if second, err := again.Encode(); err != nil || string(second) != defaults {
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
	if got, err := merged.Encode(); err != nil || string(got) != want {
		t.Fatalf("encode = %q, %v, want %q", got, err, want)
	}
}
