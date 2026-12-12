package main

import (
	"bytes"
	"errors"
	"io"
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
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
)

const (
	commandType = "command"
	watBinary   = "wat"
)

var doctorTestModules = hooktest.Build(hooktest.Agents(claudeportable.Register, copilotportable.Register, cursorportable.Register), hooktest.StopModule())

func TestRunDoctor_withoutConfigFile(t *testing.T) {
	dir := t.TempDir()
	deps := doctorTestDeps(dir, filepath.Join(dir, watBinary))

	out := checkedDoctor(t, deps, exitOK)
	if !strings.Contains(out, "PASS  config     no .wat.json in") {
		t.Fatalf("output: %s", out)
	}
}

func TestRunDoctor_invalidConfig(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	writeWatConfig(t, project, `{"nosuch": {}}`)
	deps := doctorTestDeps(project, watAbs)

	out := checkedDoctor(t, deps, exitCheckFailed)
	if !strings.Contains(out, `FAIL  config     .wat.json: no module named "nosuch"`) {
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

func TestRunDoctor_watNotOnPath(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	deps.Doctor.deps.LookPath = func(string) (string, error) { return "", os.ErrNotExist }

	out := checkedDoctor(t, deps, exitOK)
	if !strings.Contains(out, "wat not found on PATH") {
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

func TestRunDoctor_noLongerChecksTheToolchain(t *testing.T) {
	project, watAbs := doctorTestProject(t)
	deps := doctorTestDeps(project, watAbs)
	lookPath := deps.Doctor.deps.LookPath
	deps.Doctor.deps.LookPath = func(name string) (string, error) {
		if name != watBinary {
			t.Errorf("doctor looked up %q, want only wat", name)
		}
		return lookPath(name)
	}

	outBuf := &strings.Builder{}
	deps.Doctor.stdout = outBuf
	if code := run([]string{cmdDoctor}, deps, outBuf, io.Discard); code != exitOK {
		t.Fatalf("exit = %d\n%s", code, outBuf.String())
	}
	for _, gone := range []string{"toolchain", "script", "cache"} {
		if strings.Contains(outBuf.String(), gone) {
			t.Fatalf("output mentions %q: %s", gone, outBuf.String())
		}
	}
}

func doctorTestProject(t *testing.T) (project, watAbs string) {
	t.Helper()
	project = t.TempDir()
	writeWatProjectFixture(t, project)

	watAbs = filepath.Join(project, "bin", watBinary)
	deps := fixtureCLI(project, doctorTestModules, io.Discard, io.Discard)
	cfg := installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
		WatPath: watAbs,
	}
	if err := installWithFixture(cfg, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}
	return project, watAbs
}

func doctorTestDeps(project, watAbs string) *cli {
	deps := fixtureCLI(project, doctorTestModules, io.Discard, io.Discard)
	deps.Doctor.deps.Getenv = func(string) string { return "" }
	deps.Doctor.deps.LookupEnv = func(string) (string, bool) { return "", false }
	deps.Doctor.deps.LookPath = func(name string) (string, error) {
		if name == watBinary {
			return watAbs, nil
		}
		return exec.LookPath(name)
	}
	return deps
}

func checkedDoctor(t *testing.T, deps *cli, wantCode int) string {
	t.Helper()
	stdout := &strings.Builder{}
	deps.Doctor.stdout = stdout
	if code := run([]string{cmdDoctor}, deps, stdout, io.Discard); code != wantCode {
		t.Fatalf("exit = %d, want %d\n%s", code, wantCode, stdout.String())
	}
	return stdout.String()
}

func TestRunDoctor_noWorkingDirectory(t *testing.T) {
	outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
	found := openProject(func() (string, error) { return "", errors.New("boom") }, doctorTestModules)

	code := run([]string{cmdDoctor}, newCLI(found, doctorTestModules, outBuf, errBuf), outBuf, errBuf)

	if code != exitRuntimeFailure || outBuf.Len() != 0 || !strings.Contains(errBuf.String(), "getwd: boom") {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want only the getwd error", code, outBuf.String(), errBuf.String())
	}
}
