package config

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

const (
	enableLabels     = "[checks.labels]\nenabled = true\n"
	claudePreToolUse = "PreToolUse"
	docsModule       = "docs"
	docsTOML         = docsModule + ".toml"
	ghTOML           = "gh.toml"
	ghTOMLErrPrefix  = "gh.toml:"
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
	if err := c.Run(context.Background(), checksapi.NewRepo(t.TempDir(), c.Name)); err != nil {
		t.Fatal(err)
	}
	return loadedOptions
}

// testModules registers the modules of the tests with the settings of store.
var testModules = buildTestModules(nil)

// buildTestModules returns the build function of the modules of the tests, gh,
// docs and bare, in that order. When gh registers, extra, unless nil, gets
// its Source and returns the checks that gh adds after its own.
func buildTestModules(extra func(src setting.Source) []checksapi.Check) func(setting.Store) *modules.Registry {
	preToolUse := hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}
	return hooktest.Build(hooktest.Agents(),
		hooktest.Module{
			Name: "gh",
			Checks: func(src setting.Source) []checksapi.Check {
				checks := []checksapi.Check{checksapi.Plain(src, "pr-title", "", run), checksapi.Plain(src, "labels", "", run), checksapi.New(src, "size", "", runSize)}
				if extra != nil {
					checks = append(checks, extra(src)...)
				}
				return checks
			},
			Hooks: []common.Hook{preToolUse},
		},
		hooktest.Module{
			Name: docsModule,
			Checks: func(src setting.Source) []checksapi.Check {
				return []checksapi.Check{checksapi.Plain(src, "links", "", run)}
			},
			Hooks: []common.Hook{preToolUse},
		},
		hooktest.Module{Name: "bare"},
	)
}

// checkOf returns the check of cfg named name of the gh module, enabled or
// not.
func checkOf(t *testing.T, cfg *modules.Registry, name string) checksapi.Check {
	t.Helper()
	i := slices.IndexFunc(cfg.Checks(), func(c checksapi.Check) bool { return c.Name == "gh/"+name })
	if i < 0 {
		t.Fatalf("module gh has no check %s", name)
	}
	return cfg.Checks()[i]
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

// summary reduces a Registry to the "module/check" names of its enabled checks
// for comparison.
func summary(cfg *modules.Registry) []string {
	var out []string
	for _, c := range cfg.Checks() {
		if c.Enabled() {
			out = append(out, c.Name)
		}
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
			want: []string{"gh/pr-title", "gh/size"},
		},
		{
			name: "unlisted and disabled checks are off",
			files: map[string]string{
				ghTOML: "[checks.pr-title]\nenabled = true\n[checks.labels]\nenabled = false\n",
			},
			want: []string{"gh/pr-title"},
		},
		{
			name:  "file presence enables a module, not its checks",
			files: map[string]string{"bare.toml": "", ghTOML: ""},
			want:  nil,
		},
		{
			name: "modules follow the module list, not file names",
			files: map[string]string{
				docsTOML: "[checks.links]\nenabled = true\n",
				ghTOML:   enableLabels,
			},
			want: []string{"gh/labels", "docs/links"},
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
				t.Fatalf("enabled checks = %q, want %q", got, tt.want)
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
		want:  []string{`nope.toml: no module named "nope"`},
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
			got := checkOf(t, cfg, "size")
			if opts := optionsOf(t, got); got.Name != "gh/size" || !reflect.DeepEqual(opts, tt.want) {
				t.Fatalf("check %s options = %+v, want %+v", got.Name, opts, tt.want)
			}
		})
	}

	t.Run("a check without settings runs as it is", func(t *testing.T) {
		cfg, err := loadFixture(t, map[string]string{ghTOML: enableLabels})
		if err != nil {
			t.Fatal(err)
		}
		if got := checkOf(t, cfg, "labels"); !got.Enabled() {
			t.Fatalf("check = %+v, want the valid labels check", got)
		}
	})
	t.Run("a disabled check is not enabled whatever its options", func(t *testing.T) {
		cfg, err := loadFixture(t, map[string]string{ghTOML: "[checks.size]\nenabled = false\nlimit = 3\n"})
		if err != nil {
			t.Fatal(err)
		}
		if got := checkOf(t, cfg, "size"); got.Enabled() || optionsOf(t, got) != nil {
			t.Fatalf("check = %+v, want it disabled and not run", got)
		}
	})
	t.Run("each load starts from fresh defaults", func(t *testing.T) {
		files := map[string]string{ghTOML: "[checks.size]\nenabled = true\nlimit = 3\n"}
		first, _ := loadFixture(t, files)
		second, _ := loadFixture(t, files)
		if optionsOf(t, checkOf(t, first, "size")) == optionsOf(t, checkOf(t, second, "size")) {
			t.Fatal("two loads share one settings value")
		}
	})
}

func TestLoad_noModules(t *testing.T) {
	dir := writeFiles(t, map[string]string{ghTOML: ""})
	got, err := load(dir, hooktest.Build(hooktest.Agents()), DefaultDeps())
	if err == nil || !strings.Contains(err.Error(), `no module named "gh"`) || got != nil {
		t.Fatalf("Load = (%v, %v), want no result and gh unknown", got, err)
	}
}

func TestLoad_missingDirectory(t *testing.T) {
	_, err := load(filepath.Join(t.TempDir(), "absent"), testModules, DefaultDeps())
	if err == nil {
		t.Fatal("Load = nil error, want a read error")
	}
}

func TestLoad_readFileError(t *testing.T) {
	dir := writeFiles(t, map[string]string{ghTOML: ""})
	deps := DefaultDeps()
	deps.ReadFile = func(string) ([]byte, error) { return nil, os.ErrPermission }
	_, err := load(dir, testModules, deps)
	if err == nil || !strings.Contains(err.Error(), ghTOML) {
		t.Fatalf("Load error = %v, want read error naming gh.toml", err)
	}
}

func TestLoad_holdsTheChecksAndHooksOfTheEnabledModulesAlone(t *testing.T) {
	cfg, err := loadFixture(t, map[string]string{docsTOML: "[checks.links]\nenabled = true\n"})
	if err != nil {
		t.Fatal(err)
	}
	if got := summary(cfg); len(cfg.Checks()) != 1 || !reflect.DeepEqual(got, []string{"docs/links"}) || len(cfg.Hooks()) != 1 {
		t.Fatalf("checks = %q, %d hooks; want docs/links and the docs hook alone", got, len(cfg.Hooks()))
	}
}

func TestLoad_keepsACheckThatIsNotEnabledAndDoesNotRunIt(t *testing.T) {
	cfg, err := loadFixture(t, map[string]string{ghTOML: enableLabels})
	if err != nil {
		t.Fatal(err)
	}
	size := checkOf(t, cfg, "size")
	if size.Enabled() || optionsOf(t, size) != nil {
		t.Fatal("a check the file does not enable must be listed, disabled, and do nothing")
	}
}

func TestLoad_activeHookEvents(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  []string
	}{
		{name: "an enabled module's hooks are active", files: map[string]string{ghTOML: ""}, want: []string{claudePreToolUse}},
		{name: "a file without hook tables still enables the hooks", files: map[string]string{docsTOML: "[checks.links]\nenabled = false\n"}, want: []string{claudePreToolUse}},
		{name: "a module without hooks adds no target", files: map[string]string{"bare.toml": ""}},
		{name: "a module without a file adds no target", files: map[string]string{}},
		{name: "targets are deduplicated across modules", files: map[string]string{ghTOML: "", docsTOML: ""}, want: []string{claudePreToolUse}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := load(writeFiles(t, tt.files), testModules, DefaultDeps())
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got := hookconfig.Events(cfg.Hooks())["claude"]; !slices.Equal(got, tt.want) {
				t.Fatalf("Claude events = %q, want %q", got, tt.want)
			}
		})
	}
}

func loadFixture(t *testing.T, files map[string]string) (*modules.Registry, error) {
	t.Helper()
	return load(writeFiles(t, files), testModules, DefaultDeps())
}

func load(watDir string, build func(setting.Store) *modules.Registry, deps Deps) (*modules.Registry, error) {
	files, err := Read(watDir, deps)
	if err != nil {
		return nil, err
	}
	r := build(files)
	if err := files.Validate(); err != nil {
		return nil, err
	}
	return r, nil
}
