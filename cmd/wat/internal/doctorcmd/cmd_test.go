package doctorcmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func runDoctor(t *testing.T, deps Deps, project shared.Project) (int, string) {
	t.Helper()
	stdout := &strings.Builder{}
	deps.Agents, deps.Project, deps.Stdout = testAgents, project, stdout
	err := New(deps).Run()
	if err == nil {
		return 0, stdout.String()
	}
	var code shared.Status
	if !errors.As(err, &code) {
		t.Fatalf("Run = %v, want a shared.Status", err)
	}
	return int(code), stdout.String()
}

func TestRun_withoutConfigFilePasses(t *testing.T) {
	deps, project := runDeps(t, t.TempDir())
	code, out := runDoctor(t, deps, project)

	if code != 0 || !strings.Contains(out, "PASS  config     no .wat.json in") {
		t.Fatalf("exit = %d, output: %s", code, out)
	}
}

func TestRun_failedCheckExitsWithItsCode(t *testing.T) {
	deps, project := runDeps(t, t.TempDir())
	project.Hooks, project.Err = nil, errors.New(`.wat.json: no module named "nosuch"`)

	code, out := runDoctor(t, deps, project)

	if code != exitCheckFailed || !strings.Contains(out, `FAIL  config     .wat.json: no module named "nosuch"`) {
		t.Fatalf("exit = %d, output: %s", code, out)
	}
}

func TestRun_watNotOnPath(t *testing.T) {
	deps, project := runDeps(t, t.TempDir())
	deps.LookPath = func(string) (string, error) { return "", os.ErrNotExist }

	code, out := runDoctor(t, deps, project)

	if code != 0 || !strings.Contains(out, "wat not found on PATH") {
		t.Fatalf("exit = %d, output: %s", code, out)
	}
}

func TestRun_configWarnings(t *testing.T) {
	dir := t.TempDir()
	writeHookFile(t, dir, "delta", `{}`)
	agents := hooktest.FakeAgents()
	agents.Add(common.Agent{Name: "delta", Config: warningConfig{common.FlatHookConfig{File: "delta/hooks.json"}}})
	deps, project := runDeps(t, dir)

	results := runChecks(deps, agents, project)

	if failCount(results) != 0 || !hasMessageContaining(results, "delta hooks are off") {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_looksUpOnlyWat(t *testing.T) {
	deps, project := runDeps(t, t.TempDir())
	lookPath := deps.LookPath
	deps.LookPath = func(name string) (string, error) {
		if name != "wat" {
			t.Errorf("doctor looked up %q, want only wat", name)
		}
		return lookPath(name)
	}

	code, out := runDoctor(t, deps, project)

	if code != 0 {
		t.Fatalf("exit = %d\n%s", code, out)
	}
	for _, gone := range []string{"toolchain", "script", "cache"} {
		if strings.Contains(out, gone) {
			t.Fatalf("output mentions %q: %s", gone, out)
		}
	}
}

func TestRun_noWorkingDirectory(t *testing.T) {
	boom := errors.New("getwd: boom")
	stdout := &strings.Builder{}

	err := New(Deps{Agents: testAgents, Project: shared.Project{Err: boom}, Stdout: stdout}).Run()

	if !errors.Is(err, boom) || stdout.Len() != 0 {
		t.Fatalf("Run = %v, stdout = %q, want only the getwd error", err, stdout.String())
	}
}

const demoOn = `{"demo": {"enabled": true}}`

func offDemo() hooktest.Module {
	demo := hooktest.StopModule()
	demo.Off = true
	return demo
}

var testAgents = hooktest.FakeAgents()

var testModules = hooktest.Build(
	testAgents,
	offDemo(),
	hooktest.Module{Name: "bare"},
)

func writeHookFile(t *testing.T, dir, agent, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, agent), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, agent, "hooks.json"), []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func runChecksOf(deps Deps, project shared.Project) []result {
	return runChecks(deps, testAgents, project)
}

func runDeps(t *testing.T, dir string) (Deps, shared.Project) {
	t.Helper()
	deps := osDeps()
	deps.Getenv = func(string) string { return "" }
	deps.LookPath = func(string) (string, error) { return filepath.Join(dir, "bin", "wat"), nil }
	return deps, shared.Project{Root: dir, Hooks: hooktest.Load(t, dir, testModules).Hooks()}
}

func TestRun_withoutConfigFile(t *testing.T) {
	dir := t.TempDir()
	results := runChecksOf(runDeps(t, dir))

	if got := failCount(results); got != 0 {
		t.Fatalf("fail count = %d, want none\n%#v", got, results)
	}
	if !hasMessageContaining(results, fmt.Sprintf("no .wat.json in %s; the defaults apply", dir)) {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_invalidConfig(t *testing.T) {
	deps, project := runDeps(t, t.TempDir())
	project.Hooks, project.Err = nil, errors.New(`.wat.json: no module named "nosuch"`)
	results := runChecks(deps, testAgents, project)

	if !hasMessageContaining(results, `no module named "nosuch"`) {
		t.Fatalf("config error missing: %#v", results)
	}
	if !hasMessageContaining(results, "cannot verify install without a valid .wat.json") {
		t.Fatalf("install check must report it cannot run: %#v", results)
	}
	if failCount(results) != 2 {
		t.Fatalf("fail count = %d, want 2\n%#v", failCount(results), results)
	}
}

func TestRun_emptyProject(t *testing.T) {
	results := runChecksOf(runDeps(t, hooktest.Project(t, "")))

	if failCount(results) != 0 || statusCount(results, warn) != 0 {
		t.Fatalf("an empty project must pass cleanly: %#v", results)
	}
	if !hasMessageContaining(results, ".wat.json configuration is valid") || !hasMessageContaining(results, "no enabled hook") {
		t.Fatalf("results = %#v", results)
	}
}

func TestRun_enabledModuleNeedsInstall(t *testing.T) {
	dir := hooktest.Project(t, demoOn)
	results := runChecksOf(runDeps(t, dir))

	if failCount(results) != 0 {
		t.Fatalf("missing install entries must only warn: %#v", results)
	}
	if !hasMessageContaining(results, ".wat.json configuration is valid") {
		t.Fatalf("results = %#v", results)
	}
	for _, agent := range []string{"alpha", "beta", "gamma"} {
		if !slices.ContainsFunc(results, func(r result) bool {
			return r.group == agent && strings.Contains(r.message, "hook config file missing")
		}) {
			t.Fatalf("no warning for %s: %#v", agent, results)
		}
	}
}

func TestRun_disabledModuleExpectsNoEntries(t *testing.T) {
	// demo has a hook but the repository leaves the module off, so a leftover
	// wat entry is stale.
	dir := hooktest.Project(t, `{"bare": {}}`)
	body, err := alphaConfigJSON(filepath.Join(dir, "bin", "wat"), false)
	if err != nil {
		t.Fatal(err)
	}
	writeHookFile(t, dir, "alpha", strings.ReplaceAll(string(body), preToolUseEvent, "SessionEnd"))

	results := runChecksOf(runDeps(t, dir))
	if !hasMessageContaining(results, `unregistered --event "SessionEnd" is still installed`) {
		t.Fatalf("stale entry not reported: %#v", results)
	}
	if failCount(results) != 1 {
		t.Fatalf("fail count = %d, want 1\n%#v", failCount(results), results)
	}
}

func osDeps() Deps {
	return Deps{
		Getenv:    os.Getenv,
		LookupEnv: os.LookupEnv,
		Stat:      os.Stat,
		ReadFile:  os.ReadFile,
		LookPath:  exec.LookPath,
	}
}
