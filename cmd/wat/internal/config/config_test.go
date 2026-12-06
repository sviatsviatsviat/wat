package config

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	claudePreToolUseTarget = "claude/PreToolUse"
	docsTOML               = "docs.toml"
	ghTOML                 = "gh.toml"
	ghTOMLErrPrefix        = "gh.toml:"
)

func run(context.Context, *checksapi.Repo) error { return nil }

func testModules() []modules.Module {
	return []modules.Module{
		{
			Name:   "gh",
			Checks: []checksapi.Check{{Name: "pr-title", Run: run}, {Name: "labels", Run: run}, {Name: "size", Run: run}},
			Hooks:  []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}},
		},
		{Name: "docs", Checks: []checksapi.Check{{Name: "links", Run: run}}, Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}}},
		{Name: "bare"},
	}
}

func writeFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// summary reduces a Config to "module: check check" strings for comparison.
func summary(cfg *Config) []string {
	var out []string
	for _, m := range cfg.Modules {
		names := make([]string, len(m.Checks))
		for i, c := range m.Checks {
			names[i] = c.Name
		}
		out = append(out, m.Module.Name+": "+strings.Join(names, " "))
	}
	return out
}

func TestLoad(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{name: "empty directory", files: map[string]string{}, want: nil},
		{
			name: "enabled checks come out in module order",
			files: map[string]string{
				ghTOML: "[checks.size]\nenabled = true\n[checks.pr-title]\nenabled = true\n",
			},
			want: []string{"gh: pr-title size"},
		},
		{
			name: "unlisted and disabled checks are off",
			files: map[string]string{
				ghTOML: "[checks.pr-title]\nenabled = true\n[checks.labels]\nenabled = false\n",
			},
			want: []string{"gh: pr-title"},
		},
		{
			name:  "file presence enables a module without checks",
			files: map[string]string{"bare.toml": ""},
			want:  []string{"bare: "},
		},
		{
			name: "modules follow the module list, not file names",
			files: map[string]string{
				docsTOML: "[checks.links]\nenabled = true\n",
				ghTOML:   "[checks.labels]\nenabled = true\n",
			},
			want: []string{"gh: labels", "docs: links"},
		},
		{
			name: "other files and directories are ignored",
			files: map[string]string{
				".gitignore":           ".cache/\n",
				".cache/whatever.toml": "not even toml [[[",
				"notes.txt":            "x",
				"gh.toml.bak":          "[[[",
				"UPPER.TOML":           "[[[",
				"gh.toml/inner":        "x",
			},
			want: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadFixture(t, tt.files)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got := summary(cfg); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("modules = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLoad_errors(t *testing.T) {
	for _, tt := range loadErrorsCases {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadFixture(t, tt.files)
			if err == nil {
				t.Fatalf("Load = %v, want error", summary(cfg))
			}
			for _, want := range tt.want {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("error %q does not contain %q", err, want)
				}
			}
		})
	}
}

type loadErrorsCase struct {
	name  string
	files map[string]string
	want  []string
}

var loadErrorsCases = []loadErrorsCase{
	{
		name:  "unknown module",
		files: map[string]string{"nope.toml": ""},
		want:  []string{`nope.toml: no module named "nope"`, "known modules: gh, docs, bare"},
	},
	{
		name:  "unknown check",
		files: map[string]string{ghTOML: "[checks.typo]\nenabled = true\n"},
		want:  []string{ghTOMLErrPrefix, `module "gh" has no check "typo"`, "pr-title, labels, size"},
	},
	{
		name:  "unknown top-level key",
		files: map[string]string{ghTOML: "[tools.x]\nenabled = true\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key tools"},
	},
	{
		name:  "unknown check key",
		files: map[string]string{ghTOML: "[checks.labels]\nenabled = true\nlevel = 2\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key checks.labels.level"},
	},
	{
		name:  "enabled spelled with a capital",
		files: map[string]string{ghTOML: "[checks.labels]\nEnabled = true\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key checks.labels.Enabled"},
	},
	{
		name:  "checks table spelled with a capital",
		files: map[string]string{ghTOML: "[Checks.labels]\nenabled = true\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key Checks"},
	},
	{
		name:  "enabled repeated in another case does not override",
		files: map[string]string{ghTOML: "[checks.labels]\nenabled = false\nENABLED = true\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key checks.labels.ENABLED"},
	},
	{
		name:  "check table without enabled",
		files: map[string]string{ghTOML: "[checks.labels]\n"},
		want:  []string{ghTOMLErrPrefix, "checks.labels: enabled is required"},
	},
	{
		name:  "enabled has the wrong type",
		files: map[string]string{ghTOML: "[checks.labels]\nenabled = \"yes\"\n"},
		want:  []string{ghTOMLErrPrefix, "enabled"},
	},
	{
		name:  "hook tables are not configuration",
		files: map[string]string{ghTOML: "[hooks.guard]\nenabled = true\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key hooks"},
	},
	{
		name:  "invalid TOML",
		files: map[string]string{ghTOML: "[checks.labels\n"},
		want:  []string{ghTOMLErrPrefix},
	},
	{
		name: "every invalid file is reported",
		files: map[string]string{
			ghTOML:      "[checks.typo]\nenabled = true\n",
			"nope.toml": "",
		},
		want: []string{`module "gh" has no check "typo"`, `no module named "nope"`},
	},
}

func TestLoad_noModules(t *testing.T) {
	dir := writeFiles(t, map[string]string{ghTOML: ""})
	_, err := Load(dir, nil, DefaultDeps())
	if err == nil || !strings.Contains(err.Error(), "known modules: none") {
		t.Fatalf("Load error = %v, want unknown module with none known", err)
	}
}

func TestLoad_invalidModuleList(t *testing.T) {
	_, err := Load(t.TempDir(), []modules.Module{{Name: "a"}, {Name: "a"}}, DefaultDeps())
	if err == nil || !strings.Contains(err.Error(), "invalid module list") {
		t.Fatalf("Load error = %v, want invalid module list", err)
	}
}

func TestLoad_missingDirectory(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "absent"), testModules(), DefaultDeps())
	if err == nil {
		t.Fatal("Load = nil error, want a read error")
	}
}

func TestLoad_readFileError(t *testing.T) {
	dir := writeFiles(t, map[string]string{ghTOML: ""})
	deps := DefaultDeps()
	deps.ReadFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
	_, err := Load(dir, testModules(), deps)
	if err == nil || !strings.Contains(err.Error(), ghTOML) {
		t.Fatalf("Load error = %v, want read error naming gh.toml", err)
	}
}

func TestLoad_doesNotRetainModuleList(t *testing.T) {
	mods := testModules()
	dir := writeFiles(t, map[string]string{ghTOML: "[checks.labels]\nenabled = true\n"})
	cfg, err := Load(dir, mods, DefaultDeps())
	if err != nil {
		t.Fatal(err)
	}
	mods[0].Name = "changed"
	if cfg.Modules[0].Module.Name != "gh" {
		t.Fatalf("module name = %q, want gh", cfg.Modules[0].Module.Name)
	}
}

func TestConfig_Targets(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{name: "an enabled module's hooks are active", files: map[string]string{ghTOML: ""}, want: []string{claudePreToolUseTarget}},
		{name: "a file without hook tables still enables the hooks", files: map[string]string{docsTOML: "[checks.links]\nenabled = false\n"}, want: []string{claudePreToolUseTarget}},
		{name: "a module without hooks adds no target", files: map[string]string{"bare.toml": ""}},
		{name: "a module without a file adds no target", files: map[string]string{}},
		{name: "targets are deduplicated across modules", files: map[string]string{ghTOML: "", docsTOML: ""}, want: []string{claudePreToolUseTarget}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := Load(writeFiles(t, tt.files), testModules(), DefaultDeps())
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			var got []string
			for _, target := range cfg.Targets() {
				got = append(got, target.Agent+"/"+target.Event)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Targets = %q, want %q", got, tt.want)
			}
		})
	}
}

func loadFixture(t *testing.T, files map[string]string) (*Config, error) {
	t.Helper()
	return Load(writeFiles(t, files), testModules(), DefaultDeps())
}
