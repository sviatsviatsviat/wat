package main

import (
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

const (
	testConfigPath    = "project-settings.json"
	unknownModuleFile = `{"nope": {}}`
)

func TestLoad_noWorkingDirectory(t *testing.T) {
	boom := errors.New("boom")
	agentsOnly := composition.NewRegistry(nil)
	build := func(cfg *settings.Config) *composition.Registry {
		if cfg != nil {
			t.Fatal("built the modules without a working directory")
		}
		return agentsOnly
	}

	root, registry, encode, err := load(testConfigPath, func() (string, error) { return "", boom }, nil, build)

	if !errors.Is(err, boom) || root != "" || registry != agentsOnly || encode != nil {
		t.Fatalf("load = root %q, %v, want only the getwd error and the registry without modules", root, err)
	}
}

func TestLoad_appliesConfiguration(t *testing.T) {
	tests := []struct {
		name, data string
		readErr    error
		enabled    bool
	}{
		{name: "missing file", readErr: fmt.Errorf("open: %w", fs.ErrNotExist), enabled: true},
		{name: "empty object", data: "{}", enabled: true},
		{name: "explicit override", data: `{"demo":{"enabled":false}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join("repo", "project")
			var settingsUsed settings.Switch
			var built *composition.Registry
			root, registry, encode, err := load(
				testConfigPath,
				func() (string, error) { return dir, nil },
				func(path string) ([]byte, error) {
					if want := filepath.Join(dir, testConfigPath); path != want {
						t.Fatalf("readFile(%q), want %q", path, want)
					}
					return []byte(tt.data), tt.readErr
				},
				func(cfg *settings.Config) *composition.Registry {
					settingsUsed = settings.Switch{Enabled: true}
					cfg.BindSettings("demo", &settingsUsed, nil)
					built = composition.NewRegistry(cfg)
					return built
				},
			)
			if err != nil || root != dir || built == nil || registry != built || encode == nil {
				t.Fatalf("load = root %q, registry %p, encode present %t, %v", root, registry, encode != nil, err)
			}
			if settingsUsed.Enabled != tt.enabled {
				t.Errorf("demo enabled = %t, want %t", settingsUsed.Enabled, tt.enabled)
			}
			got, err := encode()
			want := fmt.Sprintf("{\n  \"demo\": {\n    \"enabled\": %t\n  }\n}\n", tt.enabled)
			if err != nil || string(got) != want {
				t.Fatalf("encode = %q, %v, want %q", got, err, want)
			}
		})
	}
}

func TestLoad_returnsNoModulesOnConfigError(t *testing.T) {
	const dir = "repo"
	const configPath = ".wat.json"
	tests := []struct {
		name, data, want string
		readErr          error
		wantBuild        bool
	}{
		{name: "unknown module", data: unknownModuleFile, want: `.wat.json: no module named "nope"`, wantBuild: true},
		{name: "unreadable file", readErr: fs.ErrPermission, want: fmt.Sprintf("read %s: %v", filepath.Join(dir, configPath), fs.ErrPermission)},
		{name: "invalid JSON", data: `{"gh": `, want: `.wat.json: jsontext: unexpected EOF within "/gh" after offset 7`},
		{name: "an empty file", data: " ", want: ".wat.json: jsontext: unexpected EOF after offset 1"},
		{name: "a repeated module", data: `{"gh": {}, "gh": {}}`, want: `.wat.json: jsontext: duplicate object member name "gh"`},
		{name: "a repeated key inside a module", data: `{"gh": {"size": {"limit": 1, "limit": 2}}}`, want: `.wat.json: jsontext: duplicate object member name "limit" within "/gh/size"`},
		{name: "trailing text", data: `{} x`, want: ".wat.json: jsontext: invalid character 'x' after top-level value after offset 3"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var built bool
			agentsOnly := composition.NewRegistry(nil)
			root, registry, encode, err := load(
				configPath,
				func() (string, error) { return dir, nil },
				func(string) ([]byte, error) { return []byte(tt.data), tt.readErr },
				func(cfg *settings.Config) *composition.Registry {
					if cfg == nil {
						return agentsOnly
					}
					built = true
					return composition.NewRegistry(cfg)
				},
			)
			if err == nil || err.Error() != tt.want || root != dir || registry != agentsOnly || encode != nil || built != tt.wantBuild {
				t.Fatalf("load = root %q, registry %p, encode present %t, build called %t, err %v, want root, the registry without modules and %q",
					root, registry, encode != nil, built, err, tt.want)
			}
			if tt.readErr != nil && !errors.Is(err, tt.readErr) {
				t.Errorf("load error = %v, want wrapped %v", err, tt.readErr)
			}
		})
	}
}
