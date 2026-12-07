package initproj

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
)

func ok(context.Context, *checksapi.Repo) error { return nil }

func testModules() []modules.Module {
	return []modules.Module{
		{Name: "gh", Summary: "GitHub conventions", Checks: []checksapi.Check{
			{Name: "pr-title", Summary: "PR titles follow conventional commits", Run: ok},
			{Name: "labels", Run: ok},
		}, Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}}},
		{Name: "bare"},
	}
}

func TestInit_createsConfigForEveryModule(t *testing.T) {
	dir := t.TempDir()
	out := initFixture(t, dir)

	got, err := os.ReadFile(filepath.Join(dir, ".wat", "gh.toml"))
	if err != nil {
		t.Fatal(err)
	}
	want := `# gh: GitHub conventions
#
# This file's presence enables the module and its hooks. A check without a table
# here is off; set enabled = false to switch one off.

# PR titles follow conventional commits
[checks.pr-title]
enabled = true

[checks.labels]
enabled = true
`
	if string(got) != want {
		t.Fatalf("gh.toml:\n%s\nwant:\n%s", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, ".wat", "bare.toml")); err != nil {
		t.Fatalf("module without checks must still get a file: %v", err)
	}
	if wantOut := "created .wat/\ncreated .wat/gh.toml\ncreated .wat/bare.toml\n"; out != wantOut {
		t.Fatalf("stdout = %q, want %q", out, wantOut)
	}

	entries, err := os.ReadDir(filepath.Join(dir, ".wat"))
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 2 {
		t.Fatalf(".wat/ holds %d entries, want only the two module files", len(entries))
	}
}

func TestInit_generatedFilesLoadWithEveryCheckAndHookEnabled(t *testing.T) {
	dir := t.TempDir()
	mods := testModules()
	if err := Init(dir, mods, DefaultDeps(), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(filepath.Join(dir, ".wat"), mods, config.DefaultDeps())
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	var enabled []string
	for _, m := range cfg.Modules {
		for _, c := range m.Checks {
			enabled = append(enabled, m.Module.Name+"/"+c.Check.Name)
		}
	}
	if want := []string{"gh/pr-title", "gh/labels"}; !reflect.DeepEqual(enabled, want) {
		t.Fatalf("enabled checks = %v, want %v", enabled, want)
	}
	if len(cfg.Modules) != 2 {
		t.Fatalf("modules enabled = %d, want 2", len(cfg.Modules))
	}
}

func TestInit_neverOverwrites(t *testing.T) {
	dir := t.TempDir()
	watDir := filepath.Join(dir, ".wat")
	if err := os.MkdirAll(watDir, 0o755); err != nil {
		t.Fatal(err)
	}
	custom := "[checks.labels]\nenabled = false\n"
	if err := os.WriteFile(filepath.Join(watDir, "gh.toml"), []byte(custom), 0o600); err != nil {
		t.Fatal(err)
	}
	out := initFixture(t, dir)

	got, err := os.ReadFile(filepath.Join(watDir, "gh.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != custom {
		t.Fatalf("gh.toml was changed:\n%s", got)
	}
	if want := "kept .wat/\nkept .wat/gh.toml\ncreated .wat/bare.toml\n"; out != want {
		t.Fatalf("stdout = %q, want %q", out, want)
	}

	// A second run keeps everything.
	out = initFixture(t, dir)
	if want := "kept .wat/\nkept .wat/gh.toml\nkept .wat/bare.toml\n"; out != want {
		t.Fatalf("second run stdout = %q, want %q", out, want)
	}
}

func TestInit_withoutModulesCreatesOnlyTheDirectory(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer

	if err := Init(dir, nil, DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 || entries[0].Name() != ".wat" || !entries[0].IsDir() {
		t.Fatalf("entries = %v, want only .wat/", entries)
	}
	inner, err := os.ReadDir(filepath.Join(dir, ".wat"))
	if err != nil || len(inner) != 0 {
		t.Fatalf(".wat/ = %v, err = %v, want empty", inner, err)
	}
	if out.String() != "created .wat/\n" {
		t.Fatalf("stdout = %q", out.String())
	}
}

func TestInit_errors(t *testing.T) {
	boom := errors.New("boom")

	t.Run("invalid module list", func(t *testing.T) {
		err := Init(t.TempDir(), []modules.Module{{Name: "Bad Name"}}, DefaultDeps(), &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "invalid module list") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run(".wat is a file", func(t *testing.T) {
		dir := hooktest.ProjectWithConfigFile(t)
		err := Init(dir, testModules(), DefaultDeps(), &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "not a directory") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("write failure", func(t *testing.T) {
		deps := DefaultDeps()
		deps.WriteFile = func(string, []byte, os.FileMode) error { return boom }
		err := Init(t.TempDir(), testModules(), deps, &bytes.Buffer{})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want it to wrap the write error", err)
		}
	})

	t.Run("stat failure on a module file", func(t *testing.T) {
		dir := t.TempDir()
		deps := DefaultDeps()
		realStat := deps.Stat
		deps.Stat = func(path string) (os.FileInfo, error) {
			if strings.HasSuffix(path, config.Ext) {
				return nil, boom
			}
			return realStat(path)
		}
		err := Init(dir, testModules(), deps, &bytes.Buffer{})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want it to wrap the stat error", err)
		}
	})
}

type templateOptions struct {
	Limit int64
	Skip  []string
}

func (o *templateOptions) Bind(b *setting.Binder) {
	b.Int("limit", &o.Limit, 512, "The limit,\nin KiB.")
	b.Strings("skip", &o.Skip, []string{}, "Globs to skip.")
}

func TestTemplate_checkSettings(t *testing.T) {
	var got *templateOptions
	sized := checksapi.New("sized", "Sizes", func(_ context.Context, _ *checksapi.Repo, s *templateOptions) error {
		got = s
		return nil
	})
	m := modules.Module{Name: "x", Checks: []checksapi.Check{sized, {Name: "plain", Run: ok}}}

	cfg := loadTemplate(t, m, `# x
#
# This file's presence enables the module and its hooks. A check without a table
# here is off; set enabled = false to switch one off.

# Sizes
[checks.sized]
enabled = true
# The limit, in KiB.
limit = 512
# Globs to skip.
skip = []

[checks.plain]
enabled = true
`)
	if err := cfg.Modules[0].Checks[0].Run(context.Background(), checksapi.NewRepo(t.TempDir(), "x", "sized")); err != nil {
		t.Fatal(err)
	}
	if want := (&templateOptions{Limit: 512, Skip: []string{}}); !reflect.DeepEqual(got, want) {
		t.Fatalf("settings loaded from the template = %+v, want the defaults", got)
	}
}

type templateRule struct {
	Glob    string
	Compare string
}

func bindTemplateRule(b *setting.Binder, r *templateRule) {
	b.String("glob", &r.Glob, "", "")
	b.String("compare", &r.Compare, "", "")
}

type templateSettings struct {
	Mode  string
	Rules []templateRule
	Paths []string
}

func (s *templateSettings) Bind(b *setting.Binder) {
	b.String("mode", &s.Mode, "lax", "How strict\nto be.")
	setting.Tables(b, "rules", &s.Rules, []templateRule{{Glob: "*.go", Compare: "lines"}, {Glob: "*.md"}}, "Files\nto judge.", bindTemplateRule)
	b.Strings("paths", &s.Paths, []string{"a"}, "")
}

func TestTemplate_hookSettings(t *testing.T) {
	newSettings := func() setting.Settings { return setting.New[templateSettings]() }
	m := modules.Module{Name: "x", Checks: []checksapi.Check{{Name: "plain", Run: ok}}, Settings: newSettings}

	cfg := loadTemplate(t, m, `# x
#
# This file's presence enables the module and its hooks. A check without a table
# here is off; set enabled = false to switch one off.

[checks.plain]
enabled = true

# Settings that all of the module's hooks share.
[hooks]
# How strict to be.
mode = "lax"
paths = ["a"]

# Files to judge.
[[hooks.rules]]
glob = "*.go"
compare = "lines"

[[hooks.rules]]
glob = "*.md"
`)
	if got := cfg.Modules[0].Settings; !reflect.DeepEqual(got, newSettings()) {
		t.Fatalf("settings loaded from the template = %+v, want the defaults", got)
	}

	without, err := Template(modules.Module{Name: "y"})
	if err != nil || strings.Contains(without, "[hooks]") {
		t.Fatalf("template without settings = %q, %v, want no [hooks] table", without, err)
	}

	bad := modules.Module{Name: "z", Settings: func() setting.Settings { return setting.New[settingtest.Unwritable]() }}
	if _, err := Template(bad); err == nil || !strings.Contains(err.Error(), "module z settings") {
		t.Fatalf("Template with unwritable settings: err = %v, want the settings named", err)
	}
}

func TestTemplate_unwritableCheckSettings(t *testing.T) {
	m := modules.Module{Name: "x", Checks: []checksapi.Check{
		checksapi.New("c", "", func(context.Context, *checksapi.Repo, *settingtest.Unwritable) error { return nil }),
	}}
	if _, err := Template(m); err == nil || !strings.Contains(err.Error(), "check c settings") {
		t.Fatalf("Template err = %v, want the check's settings named", err)
	}
	if err := Init(t.TempDir(), []modules.Module{m}, DefaultDeps(), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "module x") {
		t.Fatalf("Init err = %v, want the module named", err)
	}
}

func TestTemplate_summariesStayOnOneCommentLine(t *testing.T) {
	m := modules.Module{Name: "x", Summary: "line one\nline two", Checks: []checksapi.Check{
		{Name: "c", Summary: "first\n[checks.evil]", Run: ok},
	}}
	cfg, err := config.Load(writeTemplate(t, m), []modules.Module{m}, config.DefaultDeps())
	if err != nil {
		t.Fatalf("template with multi-line summaries is not valid config: %v", err)
	}
	if len(cfg.Modules) != 1 || len(cfg.Modules[0].Checks) != 1 {
		t.Fatalf("config = %+v", cfg)
	}
}

// loadTemplate checks that Template(m) is want and that the repository can load
// it, and returns the loaded configuration.
func loadTemplate(t *testing.T, m modules.Module, want string) *config.Config {
	t.Helper()
	got, err := Template(m)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("template:\n%s\nwant:\n%s", got, want)
	}
	cfg, err := config.Load(writeTemplate(t, m), []modules.Module{m}, config.DefaultDeps())
	if err != nil {
		t.Fatalf("template is not valid config: %v", err)
	}
	return cfg
}

func writeTemplate(t *testing.T, m modules.Module) string {
	t.Helper()
	dir := t.TempDir()
	content, err := Template(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, m.Name+config.Ext), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func initFixture(t *testing.T, dir string) string {
	t.Helper()
	var out bytes.Buffer
	if err := Init(dir, testModules(), DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}
