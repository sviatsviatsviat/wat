package config

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	enableLabels           = "[checks.labels]\nenabled = true\n"
	claudePreToolUseTarget = "claude/PreToolUse"
	docsModule             = "docs"
	docsTOML               = docsModule + ".toml"
	ghTOML                 = "gh.toml"
	ghTOMLErrPrefix        = "gh.toml:"
)

func run(context.Context, *checksapi.Repo) error { return nil }

// loadedOptions is the settings that the size check of testModules ran with.
var loadedOptions *sampleOptions

func runSize(_ context.Context, _ *checksapi.Repo, o *sampleOptions) error {
	loadedOptions = o
	return nil
}

// optionsOf runs the enabled size check c and returns the settings it ran with.
func optionsOf(t *testing.T, c checksapi.Check) *sampleOptions {
	t.Helper()
	loadedOptions = nil
	if err := c.Run(context.Background(), checksapi.NewRepo(t.TempDir(), "gh", c.Name)); err != nil {
		t.Fatal(err)
	}
	return loadedOptions
}

// testModules builds the modules of the tests with the settings of store.
func testModules(store setting.Store) []modules.Module {
	return []modules.Module{
		{
			Name:   "gh",
			Checks: []checksapi.Check{checksapi.Plain("pr-title", "", run), checksapi.Plain("labels", "", run), checksapi.New(store.Module("gh"), "size", "", runSize)},
			Hooks:  []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}},
		},
		{Name: docsModule, Checks: []checksapi.Check{checksapi.Plain("links", "", run)}, Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}}},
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
		out = append(out, fmt.Sprintf("%s: %s", m.Module.Name, strings.Join(names, " ")))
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
				ghTOML:   enableLabels,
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
		want:  []string{ghTOMLErrPrefix, "checks.labels.enabled: want a boolean, got a string"},
	},
	{
		name:  "hook tables are not configuration",
		files: map[string]string{ghTOML: "[hooks.guard]\nenabled = true\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key hooks"},
	},
	{
		name:  "option keys on a check without options",
		files: map[string]string{ghTOML: "[checks.labels]\nenabled = true\nlimit = 2\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key checks.labels.limit"},
	},
	{
		name:  "option key misspelled in case",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = true\nLimit = 2\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key checks.size.Limit"},
	},
	{
		name:  "option key misspelled",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = true\nlimt = 2\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key checks.size.limt"},
	},
	{
		name:  "every unknown key is reported",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = true\nHidden = \"x\"\n_ = 1\n"},
		want:  []string{ghTOMLErrPrefix, "unknown key checks.size.Hidden; unknown key checks.size._"},
	},
	{
		name:  "enabled is not a table",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = true\n[checks.size.enabled]\nx = 1\n"},
		want:  []string{ghTOMLErrPrefix},
	},
	{
		name:  "option of the wrong type",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = true\nlimit = \"big\"\n"},
		want:  []string{ghTOMLErrPrefix, "checks.size.limit: want an integer, got a string"},
	},
	{
		name:  "option rejected by its check",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = true\nlimit = -1\n"},
		want:  []string{ghTOMLErrPrefix, "checks.size.limit: must not be negative"},
	},
	{
		name:  "a disabled check's invalid option is still reported",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = false\nlimit = -1\n"},
		want:  []string{ghTOMLErrPrefix, "checks.size.limit: must not be negative"},
	},
	{
		name:  "option problems are collected and sorted with the others",
		files: map[string]string{ghTOML: "[checks.size]\nenabled = true\nlimit = -1\n[checks.labels]\n[checks.typo]\nenabled = true\n"},
		want: []string{
			ghTOMLErrPrefix,
			`checks.labels: enabled is required; checks.size.limit: must not be negative; module "gh" has no check "typo"`,
		},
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

func TestLoad_options(t *testing.T) {
	tests := []struct {
		name  string
		table string
		want  *sampleOptions
	}{
		{name: "no option keys leave the defaults", table: "enabled = true\n", want: &sampleOptions{Limit: 10, Names: []string{}, Plain: "p"}},
		{name: "a key absent keeps its default", table: "enabled = true\nlimit = 3\n", want: &sampleOptions{Limit: 3, Names: []string{}, Plain: "p"}},
		{name: "keys replace their defaults", table: "enabled = true\nlimit = 0\nnames = [\"a\", \"b\"]\n", want: &sampleOptions{Limit: 0, Names: []string{"a", "b"}, Plain: "p"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadFixture(t, map[string]string{ghTOML: "[checks.size]\n" + tt.table})
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			got := cfg.Modules[0].Checks[0]
			if opts := optionsOf(t, got); got.Name != "size" || !reflect.DeepEqual(opts, tt.want) {
				t.Fatalf("check %s options = %+v, want %+v", got.Name, opts, tt.want)
			}
		})
	}

	t.Run("a check without settings runs as it is", func(t *testing.T) {
		cfg, err := loadFixture(t, map[string]string{ghTOML: enableLabels})
		if err != nil {
			t.Fatal(err)
		}
		if got := cfg.Modules[0].Checks[0]; got.Name != "labels" || !got.Valid() {
			t.Fatalf("check = %+v, want the valid labels check", got)
		}
	})
	t.Run("a disabled check is not enabled whatever its options", func(t *testing.T) {
		cfg, err := loadFixture(t, map[string]string{ghTOML: "[checks.size]\nenabled = false\nlimit = 3\n"})
		if err != nil {
			t.Fatal(err)
		}
		if len(cfg.Modules[0].Checks) != 0 {
			t.Fatalf("checks = %+v, want none", cfg.Modules[0].Checks)
		}
	})
	t.Run("each load starts from fresh defaults", func(t *testing.T) {
		files := map[string]string{ghTOML: "[checks.size]\nenabled = true\nlimit = 3\n"}
		first, _ := loadFixture(t, files)
		second, _ := loadFixture(t, files)
		if optionsOf(t, first.Modules[0].Checks[0]) == optionsOf(t, second.Modules[0].Checks[0]) {
			t.Fatal("two loads share one settings value")
		}
	})
}

func TestLoad_noModules(t *testing.T) {
	dir := writeFiles(t, map[string]string{ghTOML: ""})
	_, err := Load(dir, hooktest.Modules(), DefaultDeps())
	if err == nil || !strings.Contains(err.Error(), "known modules: none") {
		t.Fatalf("Load error = %v, want unknown module with none known", err)
	}
}

func TestLoad_invalidModuleList(t *testing.T) {
	_, err := Load(t.TempDir(), hooktest.Modules(modules.Module{Name: "a"}, modules.Module{Name: "a"}), DefaultDeps())
	if err == nil || !strings.Contains(err.Error(), "invalid module list") {
		t.Fatalf("Load error = %v, want invalid module list", err)
	}
}

func TestLoad_missingDirectory(t *testing.T) {
	_, err := Load(filepath.Join(t.TempDir(), "absent"), testModules, DefaultDeps())
	if err == nil {
		t.Fatal("Load = nil error, want a read error")
	}
}

func TestLoad_readFileError(t *testing.T) {
	dir := writeFiles(t, map[string]string{ghTOML: ""})
	deps := DefaultDeps()
	deps.ReadFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
	_, err := Load(dir, testModules, deps)
	if err == nil || !strings.Contains(err.Error(), ghTOML) {
		t.Fatalf("Load error = %v, want read error naming gh.toml", err)
	}
}

func TestLoad_knowsEveryModule(t *testing.T) {
	cfg, err := loadFixture(t, map[string]string{docsTOML: ""})
	if err != nil {
		t.Fatal(err)
	}
	var known []string
	for _, m := range cfg.Known {
		known = append(known, m.Name)
	}
	if want := []string{"gh", docsModule, "bare"}; !reflect.DeepEqual(known, want) || len(cfg.Modules) != 1 {
		t.Fatalf("known = %q with %d enabled, want %q with docs alone enabled", known, len(cfg.Modules), want)
	}
}

func TestLoad_bindsAModuleWithoutAFileToItsDefaults(t *testing.T) {
	var got *sampleOptions
	build := func(store setting.Store) []modules.Module {
		size := checksapi.New(store.Module("gh"), "size", "", func(_ context.Context, _ *checksapi.Repo, o *sampleOptions) error { got = o; return nil })
		return []modules.Module{{Name: "gh", Checks: []checksapi.Check{size}}, {Name: docsModule}}
	}
	cfg, err := Load(writeFiles(t, map[string]string{docsTOML: ""}), build, DefaultDeps())
	if err != nil || len(cfg.Modules) != 1 || cfg.Modules[0].Module.Name != docsModule {
		t.Fatalf("Load = %+v, %v, want docs alone enabled", cfg, err)
	}
	if err := cfg.Known[0].Checks[0].Run(context.Background(), checksapi.NewRepo(t.TempDir(), "gh", "size")); err != nil {
		t.Fatal(err)
	}
	if want := (&sampleOptions{Limit: 10, Names: []string{}, Plain: "p"}); !reflect.DeepEqual(got, want) {
		t.Fatalf("options = %+v, want the defaults %+v", got, want)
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
			cfg, err := Load(writeFiles(t, tt.files), testModules, DefaultDeps())
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			var got []string
			for _, target := range cfg.Targets() {
				got = append(got, fmt.Sprintf("%s/%s", target.Agent, target.Event))
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Targets = %q, want %q", got, tt.want)
			}
		})
	}
}

func loadFixture(t *testing.T, files map[string]string) (*Config, error) {
	t.Helper()
	return Load(writeFiles(t, files), testModules, DefaultDeps())
}
