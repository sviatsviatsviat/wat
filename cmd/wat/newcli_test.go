package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/checkcmd"
	"github.com/sviatsviatsviat/wat/internal/core/branch"
	"github.com/sviatsviatsviat/wat/internal/core/checks"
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
			want := fmt.Sprintf("{\n  \"demo\": {\n    \"enabled\": %t\n  },\n  \"base\": \"main\"\n}\n", tt.enabled)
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

func baseRepo(t *testing.T, config string) string {
	t.Helper()
	root := t.TempDir()
	if config != "" {
		writeConfig(t, root, config)
	}
	for _, args := range [][]string{
		{"init", "--quiet", "--initial-branch=main"},
		{"add", "--all"},
		{"-c", "user.name=wat", "-c", "user.email=wat@example.invalid", "-c", "commit.gpgsign=false", "commit", "--quiet", "--allow-empty", "--message=base"},
	} {
		cmd := exec.Command("git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return root
}

func writeConfig(t *testing.T, root, config string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(root, testConfigPath), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
}

func buildDemo(cfg *settings.Config) *composition.Registry {
	r := composition.NewRegistry(cfg)
	_, module := r.Module("demo", settings.Switch{Enabled: true}, nil)
	module.AddCheck(true, "size", "", func(context.Context, *checks.Repo) error { return nil })
	return r
}

func TestNewBaseChecks(t *testing.T) {
	const demoOff = `{"demo": {"enabled": false}}`
	tests := []struct {
		name, base, branch string
		want               []string
	}{
		{name: "the branch switched the module off", base: "{}", branch: demoOff, want: []string{"demo.size"}},
		{name: "the base has it off", base: demoOff, branch: "{}"},
		{name: "a base without the file uses the defaults", branch: demoOff, want: []string{"demo.size"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := baseRepo(t, tt.base)
			writeConfig(t, root, tt.branch)

			found, err := newBaseChecks(root, testConfigPath, buildDemo)(t.Context(), "main")

			var got []string
			for _, check := range found {
				got = append(got, check.Name)
			}
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("checks = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestNewBaseChecks_failures(t *testing.T) {
	tests := []struct {
		name, config, base string
		wantIs             error
		want               string
	}{
		{name: "invalid JSON", config: "{", base: "main", wantIs: checkcmd.ErrInvalidRules, want: "project-settings.json: jsontext: "},
		{name: "a module this wat does not know", config: unknownModuleFile, base: "main", wantIs: checkcmd.ErrInvalidRules, want: `project-settings.json: no module named "nope"`},
		{name: "a base that names no commit", config: "{}", base: "gone", wantIs: branch.ErrNoBase, want: "gone"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := baseRepo(t, tt.config)
			found, err := newBaseChecks(root, testConfigPath, buildDemo)(t.Context(), tt.base)
			if found != nil || !errors.Is(err, tt.wantIs) || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("checks = %v, %v, want %v with %q", found, err, tt.wantIs, tt.want)
			}
		})
	}
}
