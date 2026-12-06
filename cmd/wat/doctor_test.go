package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	hostclaude "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	hostcursor "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/cursor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
	"github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/hook"
	"github.com/sviatsviatsviat/wat/internal/module"
	sdkrun "github.com/sviatsviatsviat/wat/internal/run"
)

func doctorTestModules() []module.Module {
	return []module.Module{{
		Name: "demo",
		Hooks: []sdkrun.Hooks{
			hook.UseHooks().OnSessionEnd(func(context.Context, hook.SessionEndEvent) error { return nil }),
		},
	}}
}

func TestRunDoctor_missingWatProject(t *testing.T) {
	dir := t.TempDir()
	deps := doctorTestDeps(dir, filepath.Join(dir, "wat"))

	outBuf := captureStdout(t)
	code := runDoctor(deps)
	if code != exitCheckFailed {
		t.Fatalf("exit = %d, want %d\n%s", code, exitCheckFailed, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "no .wat/ directory found") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_invalidConfig(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	if err := os.WriteFile(filepath.Join(project, ".wat", "nosuch.toml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	deps := doctorTestDeps(project, watAbs)

	outBuf := captureStdout(t)
	code := runDoctor(deps)
	if code != exitCheckFailed {
		t.Fatalf("exit = %d, want %d\n%s", code, exitCheckFailed, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), `no module named "nosuch"`) {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_allPass(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)

	outBuf := captureStdout(t)
	code := runDoctor(deps)
	if code != exitOK {
		t.Fatalf("exit = %d, want %d\n%s", code, exitOK, outBuf.String())
	}
	if strings.Contains(outBuf.String(), "FAIL") || strings.Contains(outBuf.String(), "WARN") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_emptyProject(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".wat"), 0o755); err != nil {
		t.Fatal(err)
	}
	deps := doctorTestDeps(dir, filepath.Join(dir, "wat"))
	deps.Modules = nil

	outBuf := captureStdout(t)
	if code := runDoctor(deps); code != exitOK {
		t.Fatalf("exit = %d, want %d\n%s", code, exitOK, outBuf.String())
	}
}

func TestRunDoctor_watNotOnPath(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	deps.LookPath = func(string) (string, error) { return "", os.ErrNotExist }

	outBuf := captureStdout(t)
	code := runDoctor(deps)
	if code != exitOK {
		t.Fatalf("exit = %d, want %d\n%s", code, exitOK, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "wat not found on PATH") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_missingInstallEntry(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	var f hostcursor.File
	data, err := os.ReadFile(cursorPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	delete(f.Hooks, cursor.EventSessionEnd)
	b, _ := json.MarshalIndent(f, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(cursorPath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	outBuf := captureStdout(t)
	code := runDoctor(deps)
	if code != exitOK {
		t.Fatalf("exit = %d, want %d\n%s", code, exitOK, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "missing hook entry") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_staleEntryOfDisabledModule(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	if err := os.Remove(filepath.Join(project, ".wat", "demo.toml")); err != nil {
		t.Fatal(err)
	}
	deps := doctorTestDeps(project, watAbs)

	outBuf := captureStdout(t)
	code := runDoctor(deps)
	if code != exitCheckFailed {
		t.Fatalf("exit = %d, want %d\n%s", code, exitCheckFailed, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "unregistered --event") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_legacyRunEntry(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	claudePath := filepath.Join(project, ".claude", "settings.json")
	settings := hostclaude.Settings{
		Hooks: map[string][]hostclaude.MatcherGroup{
			claude.EventSessionEnd: {{
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: watAbs + " run --agent claude --event " + claude.EventSessionEnd}),
				},
			}},
		},
	}
	b, _ := json.MarshalIndent(settings, "", "  ")
	if err := os.WriteFile(claudePath, append(b, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	deps := doctorTestDeps(project, watAbs)

	outBuf := captureStdout(t)
	code := runDoctor(deps)
	if code != exitCheckFailed {
		t.Fatalf("exit = %d, want %d\n%s", code, exitCheckFailed, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), `removed "wat run" command`) {
		t.Fatalf("output: %s", outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "fix: run wat install --agent claude") {
		t.Fatalf("output lacks the reinstall fix: %s", outBuf.String())
	}
}

func TestRunDoctor_invalidEventInConfig(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	claudePath := filepath.Join(project, ".claude", "settings.json")
	badCmd := watAbs + " hook --agent claude --event NotARealEvent"
	settings := hostclaude.Settings{
		Hooks: map[string][]hostclaude.MatcherGroup{
			claude.EventPreToolUse: {{
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: badCmd}),
				},
			}},
		},
	}
	b, _ := json.MarshalIndent(settings, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(claudePath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	outBuf := captureStdout(t)
	code := runDoctor(doctorTestDeps(project, watAbs))
	if code != exitCheckFailed {
		t.Fatalf("exit = %d, want %d\n%s", code, exitCheckFailed, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "unregistered --event") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_disableAllHooks(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	claudePath := filepath.Join(project, ".claude", "settings.json")
	var settings hostclaude.Settings
	data, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}
	settings.DisableAllHooks = true
	b, _ := json.MarshalIndent(settings, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(claudePath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	outBuf := captureStdout(t)
	code := runDoctor(doctorTestDeps(project, watAbs))
	if code != exitOK {
		t.Fatalf("exit = %d, want %d\n%s", code, exitOK, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "disableAllHooks is true") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_noInstallConfigs(t *testing.T) {
	project, watAbs := doctorTestProject(t, doctorProjectOpts{skipInstall: true})

	outBuf := captureStdout(t)
	code := runDoctor(doctorTestDeps(project, watAbs))
	if code != exitOK {
		t.Fatalf("exit = %d, want %d\n%s", code, exitOK, outBuf.String())
	}
	if !strings.Contains(outBuf.String(), "hook config file missing") {
		t.Fatalf("output: %s", outBuf.String())
	}
}

func TestRunDoctor_noLongerChecksTheToolchain(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	lookPath := deps.LookPath
	deps.LookPath = func(name string) (string, error) {
		if name != "wat" {
			t.Errorf("doctor looked up %q, want only wat", name)
		}
		return lookPath(name)
	}

	outBuf := captureStdout(t)
	if code := runDoctor(deps); code != exitOK {
		t.Fatalf("exit = %d\n%s", code, outBuf.String())
	}
	for _, gone := range []string{"toolchain", "script", "cache"} {
		if strings.Contains(outBuf.String(), gone) {
			t.Fatalf("output mentions %q: %s", gone, outBuf.String())
		}
	}
}

type doctorProjectOpts struct {
	skipInstall bool
}

// doctorTestProject creates a repository whose .wat/ enables the demo module
// and installs its hooks for every agent.
func doctorTestProject(t *testing.T, opts ...doctorProjectOpts) (project, watAbs string) {
	t.Helper()
	var o doctorProjectOpts
	if len(opts) > 0 {
		o = opts[0]
	}

	project = t.TempDir()
	writeWatProjectFixture(t, project)

	watAbs = filepath.Join(project, "bin", "wat")
	if !o.skipInstall {
		if err := installcfg.Install(installcfg.Config{
			Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
			WatPath: watAbs,
			Modules: doctorTestModules(),
		}, installTestDeps(project)); err != nil {
			t.Fatalf("installProject: %v", err)
		}
	}
	return project, watAbs
}

func doctorTestDeps(project, watAbs string) doctorDeps {
	deps := defaultDoctorDeps()
	deps.Modules = doctorTestModules()
	deps.Getenv = func(string) string { return "" }
	deps.LookupEnv = func(string) (string, bool) { return "", false }
	deps.Getwd = func() (string, error) { return project, nil }
	deps.LookPath = func(name string) (string, error) {
		if name == "wat" {
			return watAbs, nil
		}
		return exec.LookPath(name)
	}
	return deps
}

func captureStdout(t *testing.T) *strings.Builder {
	t.Helper()
	prevStdout := stdout
	buf := &strings.Builder{}
	stdout = buf
	t.Cleanup(func() { stdout = prevStdout })
	return buf
}
