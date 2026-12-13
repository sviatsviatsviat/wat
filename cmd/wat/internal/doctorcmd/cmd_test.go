package doctorcmd

import (
	"bytes"
	"errors"
	"fmt"
	"io"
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
	deps.Project, deps.Stdout = project, stdout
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

func TestRun_runsEveryDoctor(t *testing.T) {
	dir := t.TempDir()
	writeHookFile(t, dir, "delta", `{}`)
	deps, project := runDeps(t, dir)
	deps.Doctors = []common.Doctor{{
		Agent:  "delta",
		Config: common.FlatHookConfig{File: "delta/hooks.json"},
		Settings: func(common.JSONObject) []common.Diagnosis {
			return []common.Diagnosis{{Level: common.Warn, Message: "delta hooks are off", Fix: "turn them on"}}
		},
	}}

	code, out := runDoctor(t, deps, project)

	if code != 0 || !strings.Contains(out, "WARN  delta      delta hooks are off") {
		t.Fatalf("exit = %d, output: %s", code, out)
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

	err := New(Deps{Project: shared.Project{Err: boom}, Stdout: stdout}).Run()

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

func runChecksOf(deps Deps, project shared.Project) []common.Diagnosis {
	return runChecks(deps, project)
}

func runDeps(t *testing.T, dir string) (Deps, shared.Project) {
	t.Helper()
	deps := osDeps()
	deps.Doctors = testAgents.Doctors()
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
	results := runChecks(deps, project)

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

	if failCount(results) != 0 || statusCount(results, common.Warn) != 0 {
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
		if !slices.ContainsFunc(results, func(r common.Diagnosis) bool {
			return r.Subject == agent && strings.Contains(r.Message, "hook config file missing")
		}) {
			t.Fatalf("no warning for %s: %#v", agent, results)
		}
	}
}

func TestRun_disabledModuleExpectsNoEntries(t *testing.T) {
	// demo has a hook but the repository leaves the module off, so a leftover
	// wat entry is stale.
	dir := hooktest.Project(t, `{"bare": {}}`)
	command := filepath.ToSlash(filepath.Join(dir, "bin", "wat")) + " hook --agent alpha --event SessionEnd"
	writeHookFile(t, dir, "alpha", fmt.Sprintf(`{"hooks":{"SessionEnd":[{"command":%q}]}}`, command))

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

func statusCount(results []common.Diagnosis, want common.Level) int {
	n := 0
	for _, r := range results {
		if r.Level == want {
			n++
		}
	}
	return n
}

func hasMessageContaining(results []common.Diagnosis, sub string) bool {
	for _, r := range results {
		if strings.Contains(r.Message, sub) {
			return true
		}
	}
	return false
}

const (
	cacheGroup = "cache"
)

func TestPrintResult_knownStatuses(t *testing.T) {
	var buf bytes.Buffer
	printResult(&buf, common.Diagnosis{Subject: cacheGroup, Level: common.Pass, Message: "ok"}, false)
	if got := buf.String(); !strings.HasPrefix(got, "PASS") {
		t.Fatalf("pass prefix = %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: cacheGroup, Level: common.Fail, Message: "bad", Fix: "fix it"}, false)
	if got := buf.String(); !strings.Contains(got, "FAIL") || !strings.Contains(got, "fix: fix it") {
		t.Fatalf("fail output = %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: cacheGroup, Level: common.Warn, Message: "maybe"}, false)
	if got := buf.String(); !strings.HasPrefix(got, "WARN") {
		t.Fatalf("warn prefix = %q", got)
	}
}

func TestPrintResult_unknownStatus(t *testing.T) {
	var buf bytes.Buffer
	printResult(&buf, common.Diagnosis{Subject: cacheGroup, Level: common.Level(99), Message: "odd"}, false)
	if got := buf.String(); !strings.HasPrefix(got, "????") {
		t.Fatalf("unknown prefix = %q", got)
	}
}

func TestPrintResult_color(t *testing.T) {
	var buf bytes.Buffer
	printResult(&buf, common.Diagnosis{Subject: cacheGroup, Level: common.Pass, Message: "ok"}, true)
	got := buf.String()
	if !strings.Contains(got, ansiGreen) || !strings.Contains(got, ansiReset) {
		t.Fatalf("expected green PASS, got %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: "install", Level: common.Warn, Message: "gap"}, true)
	got = buf.String()
	if !strings.Contains(got, ansiYellow) {
		t.Fatalf("expected yellow WARN, got %q", got)
	}
	buf.Reset()
	printResult(&buf, common.Diagnosis{Subject: "script", Level: common.Fail, Message: "bad"}, true)
	got = buf.String()
	if !strings.Contains(got, ansiRed) {
		t.Fatalf("expected red FAIL, got %q", got)
	}
}

func TestColorEnabled(t *testing.T) {
	t.Run("no_color", func(t *testing.T) {
		deps := Deps{
			LookupEnv: func(key string) (string, bool) {
				if key == "NO_COLOR" {
					return "1", true
				}
				return "", false
			},
			Getenv:     func(string) string { return "1" },
			IsTerminal: func(io.Writer) bool { return true },
		}
		if colorEnabled(deps, io.Discard) {
			t.Fatal("NO_COLOR should disable color")
		}
	})
	t.Run("force_color", func(t *testing.T) {
		deps := Deps{
			LookupEnv: func(string) (string, bool) { return "", false },
			Getenv: func(key string) string {
				if key == "FORCE_COLOR" {
					return "1"
				}
				return ""
			},
			IsTerminal: func(io.Writer) bool { return false },
		}
		if !colorEnabled(deps, io.Discard) {
			t.Fatal("FORCE_COLOR should enable color")
		}
	})
	t.Run("terminal", func(t *testing.T) {
		deps := Deps{
			LookupEnv:  func(string) (string, bool) { return "", false },
			Getenv:     func(string) string { return "" },
			IsTerminal: func(io.Writer) bool { return true },
		}
		if !colorEnabled(deps, io.Discard) {
			t.Fatal("terminal should enable color")
		}
	})
}

func TestPrintFailureSummary(t *testing.T) {
	var buf bytes.Buffer
	printFailureSummary(&buf, 0, false)
	if buf.Len() != 0 {
		t.Fatalf("expected empty summary for 0 fails, got %q", buf.String())
	}
	printFailureSummary(&buf, 2, false)
	if got := buf.String(); got != "\nwat doctor: 2 check(s) failed\n" {
		t.Fatalf("summary = %q", got)
	}

	buf.Reset()
	printFailureSummary(&buf, 2, true)
	got := buf.String()
	want := "\n" + ansiRed + "wat doctor: 2 check(s) failed" + ansiReset + "\n"
	if got != want {
		t.Fatalf("colored summary = %q, want %q", got, want)
	}
}
