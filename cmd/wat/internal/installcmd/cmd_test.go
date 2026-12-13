package installcmd

import (
	"bytes"
	"encoding/json"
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

const watBinary = "wat"

const (
	handlerCommand = "command"
)

const (
	agentAlpha = "alpha"
	agentBeta  = "beta"
	agentGamma = "gamma"
)

const (
	echoKeepMe    = "echo keep-me"
	echoUnrelated = "echo unrelated"
)

const (
	preToolUse  = "preToolUse"
	postToolUse = "postToolUse"
)

func hooksFile(project, agent string) string {
	return filepath.Join(project, agent, "hooks.json")
}

func TestInstallProject_freshInstallAll(t *testing.T) {
	project, watAbs := installTestWorkspace(t)

	installFixture(t, project, watAbs, agentsNamed(agentAlpha, agentBeta, agentGamma))

	for _, agent := range []string{agentAlpha, agentBeta, agentGamma} {
		file := readFixtureJSON[flatHooksFile](t, hooksFile(project, agent))
		if file.Version != 1 || len(file.Hooks[preToolUse]) != 1 {
			t.Fatalf("%s hooks = %+v, want version 1 and one %s handler", agent, file, preToolUse)
		}
		assertWatCommand(t, parseHandler(t, file.Hooks[preToolUse][0]).Command, watAbs, agent, preToolUse)
	}
}

func oldCommand(project, agent, event string) string {
	return fmt.Sprintf("%s hook --agent %s --event %s", filepath.Join(project, "old", watBinary), agent, event)
}

func assertWatCommand(t *testing.T, command, watAbs, agent, event string) {
	t.Helper()
	// A quoted Windows path is written with each backslash doubled.
	namesWat := strings.Contains(strings.ReplaceAll(command, `\\`, `\`), watAbs)
	if !namesWat || !common.IsWatManagedAgentCommand(command, agent, watAbs) || !strings.HasSuffix(command, " --event "+event) {
		t.Fatalf("command = %q, want %s hook for --agent %s --event %s", command, watAbs, agent, event)
	}
}

func TestInstallProject_mergePreservesUnrelated(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project)

	// Seed Cursor config with an unrelated hook entry.
	unrelated := flatHooks{
		Hooks: map[string][]json.RawMessage{
			"sessionStart": {
				mustHandlerRaw(t, handlerJSON{Type: handlerCommand, Command: echoUnrelated}),
			},
		},
	}
	betaPath := hooksFile(project, agentBeta)
	writeFixtureJSON(t, betaPath, unrelated)

	watAbs := filepath.Join(project, "bin", watBinary)
	installFixture(t, project, watAbs, agentsNamed(agentBeta))

	got := readFixtureJSON[flatHooks](t, betaPath)
	raw := got.Hooks["sessionStart"][0]
	h := parseHandler(t, raw)
	if h.Command != echoUnrelated {
		t.Fatalf("unrelated command changed: %q", h.Command)
	}
}

func TestInstallProject_reinstallReplacesWatEntries(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	betaPath := writeBetaFixture(t, project, map[string][]json.RawMessage{
		preToolUse: {
			mustHandlerRaw(t, handlerJSON{Type: handlerCommand, Command: watAbs + " hook --agent beta --event preToolUse"}),
			mustHandlerRaw(t, handlerJSON{Type: handlerCommand, Command: echoKeepMe}),
		},
		// An event no enabled hook handles: its wat entry is stale.
		"stop": {
			mustHandlerRaw(t, handlerJSON{Type: handlerCommand, Command: watAbs + " hook --agent beta --event stop"}),
		},
	})

	installFixture(t, project, watAbs, agentsNamed(agentBeta))

	got := readFixtureJSON[flatHooks](t, betaPath)
	if _, ok := got.Hooks["stop"]; ok {
		t.Fatalf("stale stop entry was kept: %#v", got.Hooks["stop"])
	}
	var commands []string
	for _, raw := range got.Hooks[preToolUse] {
		commands = append(commands, parseHandler(t, raw).Command)
	}
	if len(commands) != 2 || commands[0] != echoKeepMe {
		t.Fatalf("preToolUse commands = %q, want %q and one wat command", commands, echoKeepMe)
	}
	assertWatCommand(t, commands[1], watAbs, agentBeta, preToolUse)
}

func TestInstallProject_agentFiltering(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	installFixture(t, project, watAbs, agentsNamed(agentBeta))

	if _, err := os.Stat(hooksFile(project, agentBeta)); err != nil {
		t.Fatalf("beta hooks not written: %v", err)
	}
	for _, agent := range []string{agentAlpha, agentGamma} {
		if _, err := os.Stat(hooksFile(project, agent)); err == nil {
			t.Fatalf("%s hooks should not be written when installing only beta", agent)
		}
	}
}

func TestInstallProject_noHooksDoesNotCreateConfigs(t *testing.T) {
	project, watAbs := installTestWorkspace(t)

	deps := installTestProject(project, hooktest.Module{Name: "demo"})
	if err := installWithFixture(config{Agents: testAgents.Agents(), WatPath: watAbs}, deps); err != nil {
		t.Fatal(err)
	}

	for _, agent := range []string{agentAlpha, agentBeta, agentGamma} {
		if _, err := os.Stat(hooksFile(project, agent)); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s config was created for modules without hooks", agent)
		}
	}
}

func TestInstallProject_keepsKeysItDoesNotModel(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	path := hooksFile(project, agentAlpha)
	writeFixtureJSON(t, path, map[string]any{})
	if err := os.WriteFile(path, []byte(`{"extra":"a && b","version":2,"hooks":{}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	installFixture(t, project, watAbs, agentsNamed(agentAlpha))

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	rest := string(data)
	for _, want := range []string{`"extra": "a && b"`, `"version": 2`, `"hooks"`} {
		_, after, found := strings.Cut(rest, want)
		if !found {
			t.Fatalf("missing or out of order: %s in\n%s", want, data)
		}
		rest = after
	}
}

func TestInstallProject_removesStaleManagedEvents(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	betaPath := writeBetaFixture(t, project, map[string][]json.RawMessage{
		postToolUse: {
			mustHandlerRaw(t, handlerJSON{
				Type:    handlerCommand,
				Command: oldCommand(project, agentBeta, postToolUse),
			}),
			mustHandlerRaw(t, handlerJSON{
				Type:    handlerCommand,
				Command: echoKeepMe,
			}),
		},
	})

	deps := installTestProject(project, installTestModules()...)
	if err := installWithFixture(config{
		Agents:  agentsNamed(agentBeta),
		WatPath: watAbs,
	}, deps); err != nil {
		t.Fatal(err)
	}

	var got flatHooks
	installed, err := os.ReadFile(betaPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(installed, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Hooks[preToolUse]) != 1 {
		t.Fatalf("preToolUse handlers = %d, want 1", len(got.Hooks[preToolUse]))
	}
	staleHandlers := got.Hooks[postToolUse]
	if len(staleHandlers) != 1 {
		t.Fatalf("postToolUse handlers = %d, want unrelated handler only", len(staleHandlers))
	}
	if handler := parseHandler(t, staleHandlers[0]); handler.Command != echoKeepMe {
		t.Fatalf("preserved command = %q, want echo keep-me", handler.Command)
	}
}

func writeWatProjectFixture(t *testing.T, project string) {
	t.Helper()
	writeWatConfig(t, project, "{}")
}

func writeWatConfig(t *testing.T, project, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(project, shared.WatFile), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func nativeHook(agent string) common.Hook {
	return hooktest.Targeting{{Agent: agent, Event: preToolUse}}
}

func demoModule(hooks ...common.Hook) hooktest.Module {
	return hooktest.Module{Name: "demo", Hooks: hooks}
}

func installTestModules() []hooktest.Module {
	return []hooktest.Module{demoModule(nativeHook(agentAlpha), nativeHook(agentBeta), nativeHook(agentGamma))}
}

func mustHandlerRaw[T any](t *testing.T, h T) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func parseHandler(t *testing.T, raw json.RawMessage) handlerJSON {
	t.Helper()
	var parsed handlerJSON
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("parse handler: %v", err)
	}
	return parsed
}

var testAgents = hooktest.FakeAgents()

func agentsNamed(names ...string) []common.Agent {
	return slices.DeleteFunc(testAgents.Agents(), func(a common.Agent) bool { return !slices.Contains(names, a.Name) })
}

type handlerJSON struct {
	Type    string `json:"type,omitempty"`
	Command string `json:"command,omitempty"`
	Cwd     string `json:"cwd,omitempty"`
}

func installTestProject(dir string, mods ...hooktest.Module) shared.Project {
	getwd := func() (string, error) { return dir, nil }
	return shared.OpenProject(getwd, hooktest.Build(hooktest.Agents(), mods...))
}

func installWithFixture(cfg config, project shared.Project) error {
	if project.Err != nil {
		return project.Err
	}
	cfg.Root, cfg.Hooks = project.Root, project.Hooks
	return install(cfg, osDeps())
}

func runInstall(t *testing.T, project, agent, watPath string, errOut io.Writer) int {
	t.Helper()
	cmd := New(depsOf(installTestProject(project, installTestModules()...), errOut))
	cmd.Agent, cmd.WatPath = agent, watPath
	err := cmd.Run()
	if err == nil {
		return 0
	}
	var code shared.Status
	if !errors.As(err, &code) {
		t.Fatalf("Run = %v, want a shared.Status", err)
	}
	return int(code)
}

func TestInstallProject_onlyEnabledModulesAreInstalled(t *testing.T) {
	project := hooktest.Project(t, `{"on": {"enabled": true}}`)
	mods := []hooktest.Module{
		{Name: "off", Off: true, Hooks: []common.Hook{nativeHook(agentBeta)}},
		{Name: "on", Off: true, Hooks: []common.Hook{nativeHook(agentAlpha)}},
	}

	watAbs := filepath.Join(project, "bin", watBinary)
	if err := installWithFixture(config{
		Agents:  agentsNamed(agentAlpha, agentBeta),
		WatPath: watAbs,
	}, installTestProject(project, mods...)); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(hooksFile(project, agentAlpha)); err != nil {
		t.Fatalf("the enabled module's alpha hook was not installed: %v", err)
	}
	if _, err := os.Stat(hooksFile(project, agentBeta)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a disabled module's beta hook was installed (stat err = %v)", err)
	}
}

func TestInstallProject_disablingAModuleRemovesItsEntries(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	cfg := config{Agents: agentsNamed(agentAlpha), WatPath: watAbs}
	if err := installWithFixture(cfg, installTestProject(project, installTestModules()...)); err != nil {
		t.Fatal(err)
	}

	writeWatConfig(t, project, `{"demo": {"enabled": false}}`)
	if err := installWithFixture(cfg, installTestProject(project, installTestModules()...)); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(hooksFile(project, agentAlpha))
	if err != nil {
		t.Fatal(err)
	}
	var got flatHooks
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Hooks) != 0 {
		t.Fatalf("hooks = %#v, want none after the module was disabled", got.Hooks)
	}
}

func TestInstallProject_invalidConfigWritesNothing(t *testing.T) {
	project := hooktest.Project(t, `{"nosuch": {}}`)

	err := installWithFixture(config{
		Agents:  agentsNamed(agentAlpha),
		WatPath: filepath.Join(project, "bin", watBinary),
	}, installTestProject(project, installTestModules()...))

	if err == nil || !strings.Contains(err.Error(), `no module named "nosuch"`) {
		t.Fatalf("err = %v, want the unknown module", err)
	}
	if _, statErr := os.Stat(hooksFile(project, agentAlpha)); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("the hook config was written for an invalid configuration (stat err = %v)", statErr)
	}
}

func TestRun_exitCodes(t *testing.T) {
	t.Run("writes wat hook commands", func(t *testing.T) {
		project := t.TempDir()
		writeWatProjectFixture(t, project)
		errBuf := &bytes.Buffer{}
		watAbs := filepath.Join(project, "bin", watBinary)

		if code := runInstall(t, project, agentAlpha, watAbs, errBuf); code != 0 {
			t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
		}
		file := readFixtureJSON[flatHooksFile](t, hooksFile(project, agentAlpha))
		if len(file.Hooks[preToolUse]) != 1 {
			t.Fatalf("%s handlers = %d, want one wat handler", preToolUse, len(file.Hooks[preToolUse]))
		}
		assertWatCommand(t, parseHandler(t, file.Hooks[preToolUse][0]).Command, watAbs, agentAlpha, preToolUse)
	})

	t.Run("unknown agent", func(t *testing.T) {
		errBuf := &bytes.Buffer{}
		if code := runInstall(t, t.TempDir(), "nosuch", "", errBuf); code != shared.ExitUsage {
			t.Fatalf("exit = %d, want %d", code, shared.ExitUsage)
		}
		if !strings.Contains(errBuf.String(), "unknown agent") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	})

	t.Run("without .wat.json", func(t *testing.T) {
		project := t.TempDir()
		errBuf := &bytes.Buffer{}
		watAbs := filepath.Join(project, "bin", watBinary)
		if code := runInstall(t, project, "all", watAbs, errBuf); code != 0 {
			t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
		}
		if _, err := os.Stat(hooksFile(project, agentAlpha)); err != nil {
			t.Fatalf("alpha hooks not written: %v", err)
		}
	})
}

func installTestWorkspace(t *testing.T) (string, string) {
	t.Helper()
	project := t.TempDir()
	writeWatProjectFixture(t, project)
	return project, filepath.Join(project, "bin", watBinary)
}

func installFixture(t *testing.T, project, watPath string, agents []common.Agent) {
	t.Helper()
	cfg := config{Agents: agents, WatPath: watPath}
	if err := installWithFixture(cfg, installTestProject(project, installTestModules()...)); err != nil {
		t.Fatalf("install fixture: %v", err)
	}
}

func readFixtureJSON[T any](t *testing.T, path string) T {
	t.Helper()
	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	var value T
	if err := json.Unmarshal(body, &value); err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	return value
}

type flatHooksFile struct {
	Version int                          `json:"version"`
	Hooks   map[string][]json.RawMessage `json:"hooks"`
}

func writeBetaFixture(t *testing.T, project string, hooks map[string][]json.RawMessage) string {
	t.Helper()
	path := hooksFile(project, agentBeta)
	writeFixtureJSON(t, path, flatHooks{Hooks: hooks})
	return path
}

func writeFixtureJSON(t *testing.T, path string, value any) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	body, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(body, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

type flatHooks struct {
	Hooks map[string][]json.RawMessage `json:"hooks"`
}

func osDeps() Deps {
	return Deps{
		Stat:      os.Stat,
		ReadFile:  os.ReadFile,
		MkdirAll:  os.MkdirAll,
		WriteFile: os.WriteFile,
		LookPath:  exec.LookPath,
	}
}

func depsOf(project shared.Project, stderr io.Writer) Deps {
	deps := osDeps()
	deps.Agents, deps.Project, deps.Stderr = testAgents, project, stderr
	return deps
}
