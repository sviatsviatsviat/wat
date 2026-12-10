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
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/configtest"
)

func ok(context.Context, *checksapi.Repo) error { return nil }

// testModules registers the modules of the tests, whose checks take no
// settings.
var testModules = build(
	hooktest.Module{
		Name:   "gh",
		Header: "GitHub conventions",
		Checks: func(src setting.Source) []checksapi.Check {
			return []checksapi.Check{
				checksapi.Plain(src, "pr-title", "PR titles follow conventional commits", ok),
				checksapi.Plain(src, "labels", "", ok),
			}
		},
		Hooks: []common.Hook{hooktest.Targeting{{Agent: "claude", Event: "PreToolUse"}}},
	},
	hooktest.Module{Name: "bare"},
)

// build returns the build function that registers mods without agents.
func build(mods ...hooktest.Module) func(setting.Store) *modules.Registry {
	return hooktest.Build(hooktest.Agents(), mods...)
}

func demoTemplates() setting.Templates {
	var files setting.Templates
	gh := setting.Template{Name: "gh", Header: "GitHub conventions"}
	gh.Check("pr-title", "PR titles follow conventional commits", nil)
	gh.Check("labels", "", nil)
	files.Add(gh)
	files.Add(setting.Template{Name: "bare"})
	return files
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
	if err := Init(dir, demoTemplates(), DefaultDeps(), &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}

	cfg, err := configtest.Load(filepath.Join(dir, ".wat"), testModules)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	var enabled []string
	for _, c := range cfg.Checks() {
		if c.Enabled() {
			enabled = append(enabled, c.Name)
		}
	}
	if want := []string{"gh/pr-title", "gh/labels"}; !reflect.DeepEqual(enabled, want) {
		t.Fatalf("enabled checks = %v, want %v", enabled, want)
	}
	if len(cfg.Hooks()) != 1 {
		t.Fatalf("hooks = %d, want the gh hook enabled", len(cfg.Hooks()))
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

	t.Run(".wat is a file", func(t *testing.T) {
		dir := hooktest.ProjectWithConfigFile(t)
		err := Init(dir, demoTemplates(), DefaultDeps(), &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "not a directory") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run("write failure", func(t *testing.T) {
		deps := DefaultDeps()
		deps.WriteFile = func(string, []byte, os.FileMode) error { return boom }
		err := Init(t.TempDir(), demoTemplates(), deps, &bytes.Buffer{})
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
		err := Init(dir, demoTemplates(), deps, &bytes.Buffer{})
		if !errors.Is(err, boom) {
			t.Fatalf("err = %v, want it to wrap the stat error", err)
		}
	})
}

func TestTemplate_checkSettings(t *testing.T) {
	var got *templateOptions
	x := build(hooktest.Module{Name: "x", Checks: func(src setting.Source) []checksapi.Check {
		sized := checksapi.New(src, "sized", "Sizes", func(_ context.Context, _ *checksapi.Repo, s *templateOptions) error {
			got = s
			return nil
		})
		return []checksapi.Check{sized, checksapi.Plain(src, "plain", "", ok)}
	}})

	file := &setting.Template{Name: "x"}
	file.Check("sized", "Sizes", &templateOptions{})
	file.Check("plain", "", nil)
	cfg := loadTemplate(t, x, file, `# x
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
	if err := cfg.Checks()[0].Run(context.Background(), checksapi.NewRepo(t.TempDir(), "x/sized")); err != nil {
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

func TestTemplate_hookSettings(t *testing.T) {
	var got *templateSettings
	x := build(hooktest.Module{Name: "x", Checks: func(src setting.Source) []checksapi.Check {
		got = &templateSettings{}
		src.Hooks(got)
		return []checksapi.Check{checksapi.Plain(src, "plain", "", ok)}
	}})

	file := &setting.Template{Name: "x", Hooks: &templateSettings{}}
	file.Check("plain", "", nil)
	loadTemplate(t, x, file, `# x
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
	if want := settingtest.New[templateSettings](); !reflect.DeepEqual(got, want) {
		t.Fatalf("settings loaded from the template = %+v, want the defaults", got)
	}

	without, err := template(&setting.Template{Name: "y"})
	if err != nil || strings.Contains(without, "[hooks]") {
		t.Fatalf("template without settings = %q, %v, want no [hooks] table", without, err)
	}

	if _, err := template(&setting.Template{Name: "z", Hooks: &settingtest.Unwritable{}}); err == nil || !strings.Contains(err.Error(), "hooks settings") {
		t.Fatalf("template with unwritable settings: err = %v, want the settings named", err)
	}
}

func TestTemplate_unwritableCheckSettings(t *testing.T) {
	file := &setting.Template{Name: "x"}
	file.Check("c", "", &settingtest.Unwritable{})
	if _, err := template(file); err == nil || !strings.Contains(err.Error(), "check c settings") {
		t.Fatalf("template err = %v, want the check's settings named", err)
	}
	if err := Init(t.TempDir(), setting.Templates{file}, DefaultDeps(), &bytes.Buffer{}); err == nil || !strings.Contains(err.Error(), "module x") {
		t.Fatalf("Init err = %v, want the module named", err)
	}
}

func TestTemplate_summariesStayOnOneCommentLine(t *testing.T) {
	x := build(hooktest.Module{Name: "x", Header: "line one\nline two", Checks: func(src setting.Source) []checksapi.Check {
		return []checksapi.Check{checksapi.Plain(src, "c", "first\n[checks.evil]", ok)}
	}})
	file := &setting.Template{Name: "x", Header: "line one\nline two"}
	file.Check("c", "first\n[checks.evil]", nil)
	cfg, err := configtest.Load(writeTemplate(t, file), x)
	if err != nil {
		t.Fatalf("template with multi-line summaries is not valid config: %v", err)
	}
	if len(cfg.Checks()) != 1 {
		t.Fatalf("config = %+v", cfg)
	}
}

// loadTemplate checks that the template of the first module of build is want
// and that the repository can load it, and returns the loaded configuration.
func loadTemplate(t *testing.T, build func(setting.Store) *modules.Registry, file *setting.Template, want string) *modules.Registry {
	t.Helper()
	got, err := template(file)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("template:\n%s\nwant:\n%s", got, want)
	}
	cfg, err := configtest.Load(writeTemplate(t, file), build)
	if err != nil {
		t.Fatalf("template is not valid config: %v", err)
	}
	return cfg
}

// writeTemplate writes the template of the first module of build into a new
// directory and returns the directory.
func writeTemplate(t *testing.T, file *setting.Template) string {
	t.Helper()
	dir := t.TempDir()
	content, err := template(file)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, file.Name+config.Ext), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

func initFixture(t *testing.T, dir string) string {
	t.Helper()
	var out bytes.Buffer
	if err := Init(dir, demoTemplates(), DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}
	return out.String()
}
