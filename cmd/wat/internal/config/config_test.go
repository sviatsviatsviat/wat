package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeConfig returns a directory whose .wat.json holds config, or no file when
// config is empty.
func writeConfig(t *testing.T, config string) string {
	t.Helper()
	dir := t.TempDir()
	if config != "" {
		if err := os.WriteFile(filepath.Join(dir, ".wat.json"), []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// registered reads config and asks for the modules a and b, which hold the
// settings of the sample type, in that order.
func registered(t *testing.T, config string) (*File, sample, sample) {
	t.Helper()
	file, err := Read(writeConfig(t, config))
	if err != nil {
		t.Fatal(err)
	}
	a, b := defaultSample(), defaultSample()
	file.BindSettings("a", &a)
	file.BindSettings("b", &b)
	return file, a, b
}

func TestFile_Module(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   sample
	}{
		{name: "a module the file omits keeps its defaults", config: "", want: defaultSample()},
		{name: "a key the file omits keeps its default", config: `{"a": {"limit": 3}}`, want: sample{Enabled: true, Limit: 3, Names: []string{}, Plain: "p"}},
		{name: "an array replaces the default", config: `{"a": {"names": ["x", "y"], "enabled": false}}`, want: sample{Limit: 10, Names: []string{"x", "y"}, Plain: "p"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, a, b := registered(t, tt.config)
			if err := file.Validate(); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(a, tt.want) || !reflect.DeepEqual(b, defaultSample()) {
				t.Fatalf("a = %+v, b = %+v, want %+v and the defaults", a, b, tt.want)
			}
		})
	}
}

func TestFile_Validate(t *testing.T) {
	tests := []struct {
		name   string
		config string
		// want holds each problem, in the order of the error, without the file name prefix.
		want []string
	}{
		{name: "every rule that fails in one module is a problem of its own", config: `{"a": {"limit": -1, "plain": ""}}`, want: []string{"a.limit: must not be negative", "a.plain: must not be empty"}},
		{name: "a null setting", config: `{"a": {"names": null}}`, want: []string{"a.names: must not be null"}},
		{name: "an unknown module", config: `{"nope": {}}`, want: []string{`no module named "nope"`}},
		{name: "an unknown key", config: `{"a": {"Limit": 2}}`, want: []string{"unknown key a.Limit"}},
		{name: "a wrong type", config: `{"a": {"limit": "big"}}`, want: []string{"a.limit: want an integer, got a string"}},
		{name: "a module that is not an object", config: `{"a": []}`, want: []string{"a: want an object, got an array"}},
		{name: "a null module", config: `{"a": null}`, want: []string{"a: must not be null"}},
		{name: "a module reports one decode problem at a time", config: `{"a": {"limit": "x", "typo": 1}}`, want: []string{"a.limit: want an integer, got a string"}},
		{
			name:   "every module is reported, sorted",
			config: `{"b": {"plain": ""}, "a": {"limit": -1}, "nope": {}}`,
			want:   []string{"a.limit: must not be negative", "b.plain: must not be empty", `no module named "nope"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, _, _ := registered(t, tt.config)
			err := file.Validate()
			if err == nil {
				t.Fatal("Validate = nil, want an error")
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

func TestFile_Encode(t *testing.T) {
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
	file, _, _ := registered(t, "")
	got, err := file.Encode()
	if err != nil || string(got) != defaults {
		t.Fatalf("Encode = %q, %v, want %q", got, err, defaults)
	}

	// The effective configuration reads back to itself.
	again, _, _ := registered(t, string(got))
	if err := again.Validate(); err != nil {
		t.Fatal(err)
	}
	if second, err := again.Encode(); err != nil || string(second) != defaults {
		t.Fatalf("second Encode = %q, %v, want the same text", second, err)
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
		t.Fatalf("Encode = %q, %v, want %q", got, err, want)
	}
}

func TestRead_errors(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "invalid JSON", config: `{"gh": `, want: `.wat.json: jsontext: unexpected EOF within "/gh" after offset 7`},
		{name: "an empty file", config: " ", want: ".wat.json: jsontext: unexpected EOF after offset 1"},
		{name: "not an object", config: `[]`, want: ".wat.json: want an object, got an array"},
		{name: "null", config: `null`, want: ".wat.json: want an object, got null"},
		{name: "a repeated module", config: `{"gh": {}, "gh": {}}`, want: `.wat.json: jsontext: duplicate object member name "gh"`},
		{name: "a repeated key inside a module", config: `{"gh": {"size": {"limit": 1, "limit": 2}}}`, want: `.wat.json: jsontext: duplicate object member name "limit" within "/gh/size"`},
		{name: "trailing text", config: `{} x`, want: ".wat.json: jsontext: invalid character 'x' after top-level value after offset 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Read(writeConfig(t, tt.config))
			if err == nil || err.Error() != tt.want {
				t.Fatalf("Read error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestRead_readError(t *testing.T) {
	// A directory where the file belongs cannot be read on any platform.
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".wat.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := Read(root)
	if err == nil || !strings.HasPrefix(err.Error(), "read ") {
		t.Fatalf("Read error = %v, want a read error", err)
	}
}

func TestRead_missingFileIsAnEmptyObject(t *testing.T) {
	file, err := Read(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Validate(); err != nil {
		t.Fatalf("Validate of no module = %v", err)
	}
}
