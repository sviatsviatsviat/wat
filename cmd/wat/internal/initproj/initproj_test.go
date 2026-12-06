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

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

func ok(context.Context, *module.Repo) error { return nil }

// stubHook is a module.Hook with a name and a summary.
type stubHook struct{ name, summary string }

func (h stubHook) HookName() string    { return h.name }
func (h stubHook) HookSummary() string { return h.summary }
func (stubHook) Targets() []hookkit.Target {
	return []hookkit.Target{{Agent: "claude", Event: "PreToolUse"}}
}
func (stubHook) Invoke(context.Context, module.Env, hookkit.Target, hookkit.Event) (hookkit.Output, error) {
	return nil, nil
}

func testModules() []module.Module {
	return []module.Module{
		{Name: "gh", Summary: "GitHub conventions", Checks: []module.Check{
			{Name: "pr-title", Summary: "PR titles follow conventional commits", Run: ok},
			{Name: "labels", Run: ok},
		}, Hooks: []module.Hook{
			stubHook{name: "guard", summary: "Blocks pushes to main"},
			stubHook{name: "notify"},
		}},
		{Name: "bare"},
	}
}

func TestInit_createsConfigForEveryModule(t *testing.T) {
	dir := t.TempDir()
	var out bytes.Buffer

	if err := Init(dir, testModules(), DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(dir, ".wat", "gh.toml"))
	if err != nil {
		t.Fatal(err)
	}
	want := `# gh: GitHub conventions
#
# This file's presence enables the module. A check or hook without a table here is
# off; set enabled = false to switch one off.

# PR titles follow conventional commits
[checks.pr-title]
enabled = true

[checks.labels]
enabled = true

# Blocks pushes to main
[hooks.guard]
enabled = true

[hooks.notify]
enabled = true
`
	if string(got) != want {
		t.Fatalf("gh.toml:\n%s\nwant:\n%s", got, want)
	}
	if _, err := os.Stat(filepath.Join(dir, ".wat", "bare.toml")); err != nil {
		t.Fatalf("module without checks must still get a file: %v", err)
	}
	if wantOut := "created .wat/\ncreated .wat/gh.toml\ncreated .wat/bare.toml\n"; out.String() != wantOut {
		t.Fatalf("stdout = %q, want %q", out.String(), wantOut)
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
			enabled = append(enabled, m.Module.Name+"/"+c.Name)
		}
	}
	if want := []string{"gh/pr-title", "gh/labels"}; !reflect.DeepEqual(enabled, want) {
		t.Fatalf("enabled checks = %v, want %v", enabled, want)
	}
	var hooks []string
	for _, m := range cfg.Modules {
		for _, h := range m.Hooks {
			hooks = append(hooks, m.Module.Name+"/"+h.HookName())
		}
	}
	if want := []string{"gh/guard", "gh/notify"}; !reflect.DeepEqual(hooks, want) {
		t.Fatalf("enabled hooks = %v, want %v", hooks, want)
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
	var out bytes.Buffer

	if err := Init(dir, testModules(), DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}

	got, err := os.ReadFile(filepath.Join(watDir, "gh.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != custom {
		t.Fatalf("gh.toml was changed:\n%s", got)
	}
	if want := "kept .wat/\nkept .wat/gh.toml\ncreated .wat/bare.toml\n"; out.String() != want {
		t.Fatalf("stdout = %q, want %q", out.String(), want)
	}

	// A second run keeps everything.
	out.Reset()
	if err := Init(dir, testModules(), DefaultDeps(), &out); err != nil {
		t.Fatal(err)
	}
	if want := "kept .wat/\nkept .wat/gh.toml\nkept .wat/bare.toml\n"; out.String() != want {
		t.Fatalf("second run stdout = %q, want %q", out.String(), want)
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
		err := Init(t.TempDir(), []module.Module{{Name: "Bad Name"}}, DefaultDeps(), &bytes.Buffer{})
		if err == nil || !strings.Contains(err.Error(), "invalid module list") {
			t.Fatalf("err = %v", err)
		}
	})

	t.Run(".wat is a file", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, ".wat"), []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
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

func TestTemplate_summariesStayOnOneCommentLine(t *testing.T) {
	m := module.Module{Name: "x", Summary: "line one\nline two", Checks: []module.Check{
		{Name: "c", Summary: "first\n[checks.evil]", Run: ok},
	}, Hooks: []module.Hook{stubHook{name: "h", summary: "first\n[hooks.evil]"}}}
	cfg, err := config.Load(writeTemplate(t, m), []module.Module{m}, config.DefaultDeps())
	if err != nil {
		t.Fatalf("template with multi-line summaries is not valid config: %v", err)
	}
	if len(cfg.Modules) != 1 || len(cfg.Modules[0].Checks) != 1 || len(cfg.Modules[0].Hooks) != 1 {
		t.Fatalf("config = %+v", cfg)
	}
}

func writeTemplate(t *testing.T, m module.Module) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, m.Name+config.Ext), []byte(Template(m)), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}
