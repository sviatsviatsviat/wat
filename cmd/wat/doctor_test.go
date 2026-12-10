package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	claudeportable "github.com/sviatsviatsviat/wat/internal/hookapis/claude/portable"
	copilotportable "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/portable"
	cursorportable "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/portable"

	hostclaude "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	hostcursor "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/cursor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

const (
	commandType = "command"
	watBinary   = "wat"
)

func doctorTestModules() []hooktest.Module {
	return []hooktest.Module{
		hooktest.StopModule(),
	}
}

func TestRunDoctor_missingWatProject(t *testing.T) {
	dir := t.TempDir()
	deps := doctorTestDeps(dir, filepath.Join(dir, watBinary))

	out := checkedDoctor(t, deps, exitCheckFailed)
	if !strings.Contains(out, "no .wat/ directory found") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_invalidConfig(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	if err := os.WriteFile(filepath.Join(project, ".wat", "nosuch.toml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	deps := doctorTestDeps(project, watAbs)

	out := checkedDoctor(t, deps, exitCheckFailed)
	if !strings.Contains(out, `no module named "nosuch"`) {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_allPass(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)

	out := checkedDoctor(t, deps, exitOK)
	if strings.Contains(out, "FAIL") || strings.Contains(out, "WARN") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_emptyProject(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, ".wat"), 0o755); err != nil {
		t.Fatal(err)
	}
	deps := doctorTestDeps(dir, filepath.Join(dir, watBinary))
	deps.Modules = hooktest.Build(hooktest.Agents())

	outBuf := captureStdout(t)
	if code := runDoctor(deps); code != exitOK {
		t.Fatalf("exit = %d, want %d\n%s", code, exitOK, outBuf.String())
	}
}

func TestRunDoctor_watNotOnPath(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	deps.LookPath = func(string) (string, error) { return "", os.ErrNotExist }

	out := checkedDoctor(t, deps, exitOK)
	if !strings.Contains(out, "wat not found on PATH") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_missingInstallEntry(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	f := readFixtureJSON[hostcursor.File](t, cursorPath)
	delete(f.Hooks, cursorStop)
	writeFixtureJSON(t, cursorPath, f)

	out := checkedDoctor(t, deps, exitOK)
	if !strings.Contains(out, "missing hook entry") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_staleEntryOfDisabledModule(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	if err := os.Remove(filepath.Join(project, ".wat", "demo.toml")); err != nil {
		t.Fatal(err)
	}
	deps := doctorTestDeps(project, watAbs)

	out := checkedDoctor(t, deps, exitCheckFailed)
	if !strings.Contains(out, "unregistered --event") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_invalidEventInConfig(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	claudePath := filepath.Join(project, ".claude", "settings.json")
	badCmd := watAbs + " hook --agent claude --event NotARealEvent"
	settings := hostclaude.Settings{
		Hooks: map[string][]hostclaude.MatcherGroup{
			claudePreToolUse: {{
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, hostclaude.Handler{Type: commandType, Command: badCmd}),
				},
			}},
		},
	}
	writeFixtureJSON(t, claudePath, settings)

	out := checkedDoctor(t, doctorTestDeps(project, watAbs), exitCheckFailed)
	if !strings.Contains(out, "unregistered --event") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_disableAllHooks(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	claudePath := filepath.Join(project, ".claude", "settings.json")
	settings := readFixtureJSON[hostclaude.Settings](t, claudePath)
	settings.DisableAllHooks = true
	writeFixtureJSON(t, claudePath, settings)

	out := checkedDoctor(t, doctorTestDeps(project, watAbs), exitOK)
	if !strings.Contains(out, "disableAllHooks is true") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_noInstallConfigs(t *testing.T) {
	project, watAbs := doctorTestProject(t, doctorProjectOpts{skipInstall: true})

	out := checkedDoctor(t, doctorTestDeps(project, watAbs), exitOK)
	if !strings.Contains(out, "hook config file missing") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_noLongerChecksTheToolchain(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	lookPath := deps.LookPath
	deps.LookPath = func(name string) (string, error) {
		if name != watBinary {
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

	watAbs = filepath.Join(project, "bin", watBinary)
	if !o.skipInstall {
		if err := installcfg.Install(installcfg.Config{
			Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
			WatPath: watAbs,
			Modules: hooktest.Build(hooktest.Agents(claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest()), doctorTestModules()...),
		}, installTestDeps(project)); err != nil {
			t.Fatalf("installProject: %v", err)
		}
	}
	return project, watAbs
}

func doctorTestDeps(project, watAbs string) doctorDeps {
	deps := defaultDoctorDeps()
	deps.Modules = hooktest.Build(hooktest.Agents(claudeportable.Manifest(), copilotportable.Manifest(), cursorportable.Manifest()), doctorTestModules()...)
	deps.Getenv = func(string) string { return "" }
	deps.LookupEnv = func(string) (string, bool) { return "", false }
	deps.Getwd = func() (string, error) { return project, nil }
	deps.LookPath = func(name string) (string, error) {
		if name == watBinary {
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

func checkedDoctor(t *testing.T, deps doctorDeps, wantCode int) string {
	t.Helper()
	stdout := captureStdout(t)
	if code := runDoctor(deps); code != wantCode {
		t.Fatalf("exit = %d, want %d\n%s", code, wantCode, stdout.String())
	}
	return stdout.String()
}
