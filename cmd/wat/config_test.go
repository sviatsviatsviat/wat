package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	unknownModuleFile    = `{"nope": {}}`
	unknownModuleProblem = `no module named "nope"`
)

func writeConfig(t *testing.T, content string) string {
	t.Helper()
	dir := t.TempDir()
	if content != "" {
		if err := os.WriteFile(filepath.Join(dir, ".wat.json"), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func registered(t *testing.T, content string) (*config, sample, sample) {
	t.Helper()
	file, err := readConfig(writeConfig(t, content))
	if err != nil {
		t.Fatal(err)
	}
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
		{name: "a module the file omits keeps its defaults", config: "", want: defaultSample()},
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
	file, _, _ := registered(t, "")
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

func TestReadConfig_errors(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "invalid JSON", config: `{"gh": `, want: `.wat.json: jsontext: unexpected EOF within "/gh" after offset 7`},
		{name: "an empty file", config: " ", want: ".wat.json: jsontext: unexpected EOF after offset 1"},
		{name: "a repeated module", config: `{"gh": {}, "gh": {}}`, want: `.wat.json: jsontext: duplicate object member name "gh"`},
		{name: "a repeated key inside a module", config: `{"gh": {"size": {"limit": 1, "limit": 2}}}`, want: `.wat.json: jsontext: duplicate object member name "limit" within "/gh/size"`},
		{name: "trailing text", config: `{} x`, want: ".wat.json: jsontext: invalid character 'x' after top-level value after offset 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := readConfig(writeConfig(t, tt.config))
			if err == nil || err.Error() != tt.want {
				t.Fatalf("readConfig error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestReadConfig_readError(t *testing.T) {
	// A directory where the file belongs cannot be read on any platform.
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, ".wat.json"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := readConfig(root)
	if err == nil || !strings.HasPrefix(err.Error(), "read ") {
		t.Fatalf("readConfig error = %v, want a read error", err)
	}
}

func TestReadConfig_missingFileIsAnEmptyObject(t *testing.T) {
	file, err := readConfig(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := file.validate(); err != nil {
		t.Fatalf("validate of no module = %v", err)
	}
}

func TestLoadProject_emptyConfigurationReportsNoProblemAndEnablesEveryModule(t *testing.T) {
	for _, config := range []string{"{}", ""} {
		root := hooktest.Project(t, config)
		got := loadProject(root, initModules)
		if got.err != nil {
			t.Fatalf("loadProject(%q) = %v, want every default to pass its own validation", config, got.err)
		}
		var checks []string
		for _, c := range got.checks {
			checks = append(checks, c.Name)
		}
		want := []string{
			"agentContext.agentsImport", "agentContext.skills", "docs.links", "files.size", "decisions.records",
			"changelog.format", "ciPins.actions",
		}
		if !slices.Equal(checks, want) {
			t.Errorf("enabled checks = %v, want every module on by default: %v", checks, want)
		}
		if len(got.hooks) != 3+3+1 {
			t.Errorf("%d hooks, want the decisions (3), exemptions (3) and dependencies (1) hooks", len(got.hooks))
		}
	}
}

func TestLoadProject_aMissingFileReadsAsDefaults(t *testing.T) {
	got := loadProject(t.TempDir(), initModules)
	if got.err != nil || len(got.checks) == 0 || got.config == nil {
		t.Fatalf("loadProject of a directory without .wat.json = %+v, want the defaults", got)
	}
}

func TestLoadProject_errors(t *testing.T) {
	tests := []struct {
		name   string
		config string
		want   string
	}{
		{name: "rejected setting", config: `{"files": {"size": {"maxKib": 0}}}`, want: ".wat.json: files.size.maxKib: must be at least 1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := loadProject(hooktest.Project(t, tt.config), initModules)
			if got.err == nil || got.err.Error() != tt.want {
				t.Fatalf("loadProject error = %v, want %q", got.err, tt.want)
			}
			if len(got.checks) != 0 || len(got.hooks) != 0 || got.config != nil {
				t.Fatalf("loadProject of an invalid configuration returned %+v, want only the root", got)
			}
		})
	}
}
