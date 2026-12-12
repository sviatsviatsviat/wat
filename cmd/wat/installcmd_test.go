package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/paths"

	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	hostclaude "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	hostcursor "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/cursor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
	claudepre "github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	copilotpre "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	cursorpre "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
)

const (
	handlerCommand = "command"
	cmdInstall     = "install"
)

const (
	agentClaude = "claude"
)

const (
	bashTool      = "Bash"
	claudePrefix  = `cd "$CLAUDE_PROJECT_DIR" && `
	echoKeepMe    = "echo keep-me"
	echoUnrelated = "echo unrelated"
)

func TestInstallProject_freshInstallAll(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project)

	deps := installTestDeps(project, installTestModules()...)

	watAbs := filepath.Join(project, "bin", watBinary)
	if err := installWithFixture(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
		WatPath: watAbs,
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

	// Claude settings.json two-level shape.
	claudePath := filepath.Join(project, ".claude", "settings.json")
	settings := readFixtureJSON[hostclaude.Settings](t, claudePath)
	if len(settings.Hooks) == 0 {
		t.Fatalf("expected claude hooks to be populated")
	}
	foundClaude := false
	for event, groups := range settings.Hooks {
		for _, g := range groups {
			for _, raw := range g.Hooks {
				h := parseHandler[hostclaude.Handler](t, raw)
				if strings.Contains(h.Command, "hook --agent claude --event "+claudePreToolUse) {
					assertClaudeCommand(t, h.Command, watAbs, event)
					foundClaude = true
				}
			}
		}
	}
	if !foundClaude {
		t.Fatalf("expected at least one claude wat-managed hook command")
	}

	// Copilot hooks file flat shape.
	copilotPath := filepath.Join(project, ".github", "hooks", "wat.json")
	copilotFile := readFixtureJSON[flatHooksFile](t, copilotPath)
	if copilotFile.Version != 1 {
		t.Fatalf("copilot version = %d, want 1", copilotFile.Version)
	}
	if len(copilotFile.Hooks) == 0 {
		t.Fatalf("expected copilot hooks to be populated")
	}
	assertCwd(t, copilotFile, ".")

	// Cursor hooks file flat shape.
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	cursorFile := readFixtureJSON[flatHooksFile](t, cursorPath)
	if cursorFile.Version != 1 {
		t.Fatalf("cursor version = %d, want 1", cursorFile.Version)
	}
	if len(cursorFile.Hooks) == 0 {
		t.Fatalf("expected cursor hooks to be populated")
	}
	assertCwd(t, cursorFile, "")
}

func oldCommand(project, agent, event string) string {
	return fmt.Sprintf("%s hook --agent %s --event %s", filepath.Join(project, "old", watBinary), agent, event)
}

func assertWatCommand(t *testing.T, command, watAbs, agent, event string) {
	t.Helper()
	// A quoted Windows path is written with each backslash doubled.
	namesWat := strings.Contains(strings.ReplaceAll(command, `\\`, `\`), watAbs)
	if !namesWat || !installcfg.IsWatManagedCommand(command, agent, event, watAbs) {
		t.Fatalf("command = %q, want %s hook for --agent %s --event %s", command, watAbs, agent, event)
	}
}

func assertClaudeCommand(t *testing.T, command, watAbs, event string) {
	t.Helper()
	if !strings.HasPrefix(command, claudePrefix) {
		t.Fatalf("claude command = %q, want prefix %q", command, claudePrefix)
	}
	assertWatCommand(t, command, watAbs, agentClaude, event)
}

func assertCwd(t *testing.T, file flatHooksFile, want string) {
	t.Helper()
	for event, handlers := range file.Hooks {
		for _, raw := range handlers {
			if got := parseHandler[hookconfig.FlatCommandHandler](t, raw).Cwd; got != want {
				t.Errorf("%s cwd = %q, want %q", event, got, want)
			}
		}
	}
}

func TestInstallProject_mergePreservesUnrelated(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project)

	// Seed Cursor config with an unrelated hook entry.
	unrelated := hostcursor.File{
		Hooks: map[string][]json.RawMessage{
			"sessionStart": {
				mustHandlerRaw(t, hookconfig.FlatCommandHandler{Type: handlerCommand, Command: echoUnrelated}),
			},
		},
	}
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	writeFixtureJSON(t, cursorPath, unrelated)

	watAbs := filepath.Join(project, "bin", watBinary)
	installFixture(t, project, watAbs, installcfg.AgentPlan{Cursor: true})

	got := readFixtureJSON[hostcursor.File](t, cursorPath)
	raw := got.Hooks["sessionStart"][0]
	h := parseHandler[hookconfig.FlatCommandHandler](t, raw)
	if h.Command != echoUnrelated {
		t.Fatalf("unrelated command changed: %q", h.Command)
	}
}

func TestInstallProject_reinstallReplacesWatEntries(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	cursorPath := writeCursorFixture(t, project, map[string][]json.RawMessage{
		"preToolUse": {
			mustHandlerRaw(t, hookconfig.FlatCommandHandler{Type: handlerCommand, Command: watAbs + " hook --agent cursor --event preToolUse"}),
			mustHandlerRaw(t, hookconfig.FlatCommandHandler{Type: handlerCommand, Command: echoKeepMe}),
		},
		// An event no enabled hook handles: its wat entry is stale.
		"stop": {
			mustHandlerRaw(t, hookconfig.FlatCommandHandler{Type: handlerCommand, Command: watAbs + " hook --agent cursor --event stop"}),
		},
	})

	installFixture(t, project, watAbs, installcfg.AgentPlan{Cursor: true})

	got := readFixtureJSON[hostcursor.File](t, cursorPath)
	if _, ok := got.Hooks["stop"]; ok {
		t.Fatalf("stale stop entry was kept: %#v", got.Hooks["stop"])
	}
	var commands []string
	for _, raw := range got.Hooks["preToolUse"] {
		commands = append(commands, parseHandler[hookconfig.FlatCommandHandler](t, raw).Command)
	}
	if len(commands) != 2 || commands[0] != echoKeepMe {
		t.Fatalf("preToolUse commands = %q, want %q and one wat command", commands, echoKeepMe)
	}
	assertWatCommand(t, commands[1], watAbs, "cursor", "preToolUse")
}

func TestInstallProject_agentFiltering(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	installFixture(t, project, watAbs, installcfg.AgentPlan{Cursor: true})

	if _, err := os.Stat(filepath.Join(project, ".cursor", "hooks.json")); err != nil {
		t.Fatalf("cursor hooks not written: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".claude", "settings.json")); err == nil {
		t.Fatalf("claude settings.json should not be written when installing only cursor")
	}
	if _, err := os.Stat(filepath.Join(project, ".github", "hooks", "wat.json")); err == nil {
		t.Fatalf("copilot wat.json should not be written when installing only cursor")
	}
}

func TestInstallProject_noHooksDoesNotCreateConfigs(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project)

	deps := installTestDeps(project, hooktest.Module{Name: demoModuleName})
	if err := installWithFixture(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
		WatPath: filepath.Join(project, "bin", watBinary),
	}, deps); err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		filepath.Join(project, ".claude", "settings.json"),
		filepath.Join(project, ".github", "hooks", "wat.json"),
		filepath.Join(project, ".cursor", "hooks.json"),
	} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("config %s was created for modules without hooks", path)
		}
	}
}

func TestInstallProject_keepsKeysItDoesNotModel(t *testing.T) {
	const hooksObject = `"hooks"`
	tests := []struct {
		name  string
		agent installcfg.AgentPlan
		path  []string
		seed  string
		want  []string
	}{
		{
			name:  "claude settings and matcher groups",
			agent: installcfg.AgentPlan{Claude: true},
			path:  []string{".claude", "settings.json"},
			seed: `{"permissions":{"deny":["Read(.env)"],"allow":["Bash(a && b)"]},` +
				`"hooks":{"PreToolUse":[{"note":"mine","matcher":"Bash","hooks":[{"type":"command","command":"echo mine"}]}]},"env":{"A":"1"}}`,
			want: []string{`"permissions"`, `"Read(.env)"`, `"Bash(a && b)"`, hooksObject, `"note": "mine"`, `"matcher": "Bash"`, `"env"`},
		},
		{
			name:  "copilot",
			agent: installcfg.AgentPlan{Copilot: true},
			path:  []string{".github", "hooks", "wat.json"},
			seed:  `{"disableAllHooks":true,"version":1,"extra":{"a":1},"hooks":{}}`,
			want:  []string{`"disableAllHooks": true`, `"version": 1`, `"extra"`, hooksObject},
		},
		{
			name:  "cursor",
			agent: installcfg.AgentPlan{Cursor: true},
			path:  []string{".cursor", "hooks.json"},
			seed:  `{"extra":{"a":1},"hooks":{}}`,
			want:  []string{`"extra"`, hooksObject, `"version": 1`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			project, watPath := installTestWorkspace(t)
			path := filepath.Join(append([]string{project}, tt.path...)...)
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(tt.seed), 0o600); err != nil {
				t.Fatal(err)
			}

			installFixture(t, project, watPath, tt.agent)

			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			rest := string(data)
			for _, want := range tt.want {
				_, after, found := strings.Cut(rest, want)
				if !found {
					t.Fatalf("missing or out of order: %s in\n%s", want, data)
				}
				rest = after
			}
		})
	}
}

func TestInstallProject_removesStaleManagedEvents(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	cursorPath := writeCursorFixture(t, project, map[string][]json.RawMessage{
		cursorPostToolUse: {
			mustHandlerRaw(t, hookconfig.FlatCommandHandler{
				Type:    handlerCommand,
				Command: oldCommand(project, "cursor", cursorPostToolUse),
			}),
			mustHandlerRaw(t, hookconfig.FlatCommandHandler{
				Type:    handlerCommand,
				Command: echoKeepMe,
			}),
		},
	})

	deps := installTestDeps(project, installTestModules()...)
	if err := installWithFixture(installcfg.Config{
		Agents:  installcfg.AgentPlan{Cursor: true},
		WatPath: watAbs,
	}, deps); err != nil {
		t.Fatal(err)
	}

	var got hostcursor.File
	installed, err := os.ReadFile(cursorPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(installed, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Hooks[cursorPreToolUse]) != 1 {
		t.Fatalf("preToolUse handlers = %d, want 1", len(got.Hooks[cursorPreToolUse]))
	}
	staleHandlers := got.Hooks[cursorPostToolUse]
	if len(staleHandlers) != 1 {
		t.Fatalf("postToolUse handlers = %d, want unrelated handler only", len(staleHandlers))
	}
	if handler := parseHandler[hookconfig.FlatCommandHandler](t, staleHandlers[0]); handler.Command != echoKeepMe {
		t.Fatalf("preserved command = %q, want echo keep-me", handler.Command)
	}
}

func seedStaleClaudeSettings(t *testing.T, project, claudePath string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(claudePath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := hostclaude.Settings{
		Hooks: map[string][]hostclaude.MatcherGroup{
			claudePostToolUse: {{
				Matcher: bashTool,
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, hostclaude.Handler{
						Type:    commandType,
						Command: oldCommand(project, agentClaude, claudePostToolUse),
					}),
					mustHandlerRaw(t, hostclaude.Handler{
						Type:    commandType,
						Command: "echo keep-claude",
					}),
				},
			}},
			claudeSessionEnd: {{
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, hostclaude.Handler{
						Type:    commandType,
						Command: oldCommand(project, agentClaude, claudeSessionEnd),
					}),
				},
			}},
		},
	}
	body, err := json.MarshalIndent(seed, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(claudePath, append(body, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestInstallProject_removesStaleClaudeManagedEvents(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	claudePath := filepath.Join(project, ".claude", "settings.json")
	seedStaleClaudeSettings(t, project, claudePath)

	deps := installTestDeps(project, installTestModules()...)
	if err := installWithFixture(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true},
		WatPath: watAbs,
	}, deps); err != nil {
		t.Fatal(err)
	}

	var got hostclaude.Settings
	installed, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(installed, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got.Hooks[claudeSessionEnd]; ok {
		t.Fatalf("expected empty SessionEnd event to be removed, got %#v", got.Hooks[claudeSessionEnd])
	}
	groups := got.Hooks[claudePostToolUse]
	if len(groups) != 1 || len(groups[0].Hooks) != 1 {
		t.Fatalf("PostToolUse groups = %#v, want one group with unrelated handler only", groups)
	}
	if handler := parseHandler[hostclaude.Handler](t, groups[0].Hooks[0]); handler.Command != "echo keep-claude" {
		t.Fatalf("preserved command = %q, want echo keep-claude", handler.Command)
	}
	if len(got.Hooks[claudePreToolUse]) != 1 {
		t.Fatalf("PreToolUse groups = %d, want 1", len(got.Hooks[claudePreToolUse]))
	}
}

func writeWatProjectFixture(t *testing.T, project string) {
	t.Helper()
	writeWatConfig(t, project, "{}")
}

func writeWatConfig(t *testing.T, project, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(project, paths.WatFile), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func installTestDeps(dir string, mods ...hooktest.Module) *cli {
	return fixtureCLI(dir, hooktest.Build(hooktest.Agents(), mods...), io.Discard, io.Discard)
}

func fixtureCLI(dir string, build func(settings.Config) *modules.Registry, out, errOut io.Writer) *cli {
	getwd := func() (string, error) { return dir, nil }
	return newCLI(openProject(getwd, build), build, out, errOut)
}

func installWithFixture(cfg installcfg.Config, commands *cli) error {
	project := commands.Install.project
	if project.err != nil {
		return project.err
	}
	cfg.Root, cfg.Hooks = project.root, project.hooks
	return installcfg.Install(cfg, commands.Install.deps)
}

const (
	claudePreToolUse  = "PreToolUse"
	claudePostToolUse = "PostToolUse"
	claudeSessionEnd  = "SessionEnd"
	cursorPreToolUse  = "preToolUse"
	cursorPostToolUse = "postToolUse"
)

func claudePreToolHook() common.Hook {
	return common.ResultHook[claudepre.Event, *claudepre.Output]{Run: func(context.Context, common.Env, claudepre.Event) (*claudepre.Output, error) {
		return nil, nil
	}}
}

func copilotPreToolHook() common.Hook {
	return common.ResultHook[copilotpre.Event, *copilotpre.Output]{Run: func(context.Context, common.Env, copilotpre.Event) (*copilotpre.Output, error) {
		return nil, nil
	}}
}

func cursorPreToolHook() common.Hook {
	return cursorpre.Hook{Run: func(context.Context, common.Env, cursorpre.Event) (*cursorpre.Output, error) {
		return nil, nil
	}}
}

func demoModule(hooks ...common.Hook) hooktest.Module {
	return hooktest.Module{Name: demoModuleName, Hooks: hooks}
}

func installTestModules() []hooktest.Module {
	return []hooktest.Module{demoModule(claudePreToolHook(), copilotPreToolHook(), cursorPreToolHook())}
}

func mustHandlerRaw[T any](t *testing.T, h T) json.RawMessage {
	t.Helper()
	raw, err := hookconfig.MarshalHandler(h)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func parseHandler[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	parsed, err := hookconfig.ParseHandler[T](raw)
	if err != nil {
		t.Fatalf("parse handler: %v", err)
	}
	return parsed
}

func testInstallCLI(project string, out, errOut io.Writer) *cli {
	return fixtureCLI(project, hooktest.Build(hooktest.Agents(), installTestModules()...), out, errOut)
}

func TestInstallProject_onlyEnabledModulesAreInstalled(t *testing.T) {
	project := hooktest.Project(t, `{"on": {"enabled": true}}`)
	mods := []hooktest.Module{
		{Name: "off", Off: true, Hooks: []common.Hook{cursorPreToolHook()}},
		{Name: "on", Off: true, Hooks: []common.Hook{claudePreToolHook()}},
	}

	watAbs := filepath.Join(project, "bin", watBinary)
	if err := installWithFixture(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Cursor: true},
		WatPath: watAbs,
	}, installTestDeps(project, mods...)); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(project, ".claude", "settings.json")); err != nil {
		t.Fatalf("the enabled module's claude hook was not installed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".cursor", "hooks.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a disabled module's cursor hook was installed (stat err = %v)", err)
	}
}

func TestInstallProject_disablingAModuleRemovesItsEntries(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	cfg := installcfg.Config{Agents: installcfg.AgentPlan{Claude: true}, WatPath: watAbs}
	if err := installWithFixture(cfg, installTestDeps(project, installTestModules()...)); err != nil {
		t.Fatal(err)
	}

	writeWatConfig(t, project, `{"demo": {"enabled": false}}`)
	if err := installWithFixture(cfg, installTestDeps(project, installTestModules()...)); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(project, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got hostclaude.Settings
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	if len(got.Hooks) != 0 {
		t.Fatalf("hooks = %#v, want none after the module was disabled", got.Hooks)
	}
}

func TestInstallProject_invalidConfigWritesNothing(t *testing.T) {
	project := hooktest.Project(t, `{"nosuch": {}}`)

	err := installWithFixture(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true},
		WatPath: filepath.Join(project, "bin", watBinary),
	}, installTestDeps(project, installTestModules()...))

	if err == nil || !strings.Contains(err.Error(), `no module named "nosuch"`) {
		t.Fatalf("err = %v, want the unknown module", err)
	}
	if _, statErr := os.Stat(filepath.Join(project, ".claude", "settings.json")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("settings.json was written for an invalid configuration (stat err = %v)", statErr)
	}
}

func TestRunInstall_exitCodes(t *testing.T) {
	t.Run("writes wat hook commands", func(t *testing.T) {
		project := t.TempDir()
		writeWatProjectFixture(t, project)
		outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
		watAbs := filepath.Join(project, "bin", watBinary)

		code := run([]string{cmdInstall, flagAgent, agentClaude, "--wat-path", watAbs}, testInstallCLI(project, outBuf, errBuf), outBuf, errBuf)

		if code != exitOK {
			t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
		}
		settings := readFixtureJSON[hostclaude.Settings](t, filepath.Join(project, ".claude", "settings.json"))
		groups := settings.Hooks[claudePreToolUse]
		if len(groups) != 1 || len(groups[0].Hooks) != 1 {
			t.Fatalf("PreToolUse groups = %#v, want one wat handler", groups)
		}
		handler := parseHandler[hostclaude.Handler](t, groups[0].Hooks[0])
		assertClaudeCommand(t, handler.Command, watAbs, claudePreToolUse)
	})

	t.Run("unknown agent", func(t *testing.T) {
		outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
		if code := run([]string{cmdInstall, flagAgent, unknownName}, &cli{Install: installCmd{stderr: errBuf}}, outBuf, errBuf); code != exitUsage {
			t.Fatalf("exit = %d, want %d", code, exitUsage)
		}
		if !strings.Contains(errBuf.String(), "unknown agent") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	})

	t.Run("without .wat.json", func(t *testing.T) {
		project := t.TempDir()
		outBuf, errBuf := &bytes.Buffer{}, &bytes.Buffer{}
		watAbs := filepath.Join(project, "bin", watBinary)
		if code := run([]string{cmdInstall, "--wat-path", watAbs}, testInstallCLI(project, outBuf, errBuf), outBuf, errBuf); code != exitOK {
			t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
		}
		if _, err := os.Stat(filepath.Join(project, ".claude", "settings.json")); err != nil {
			t.Fatalf("claude hooks not written: %v", err)
		}
	})
}

func installTestWorkspace(t *testing.T) (string, string) {
	t.Helper()
	project := t.TempDir()
	writeWatProjectFixture(t, project)
	return project, filepath.Join(project, "bin", watBinary)
}

func installFixture(t *testing.T, project, watPath string, agents installcfg.AgentPlan) {
	t.Helper()
	cfg := installcfg.Config{Agents: agents, WatPath: watPath}
	if err := installWithFixture(cfg, installTestDeps(project, installTestModules()...)); err != nil {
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

func writeCursorFixture(t *testing.T, project string, hooks map[string][]json.RawMessage) string {
	t.Helper()
	path := filepath.Join(project, ".cursor", "hooks.json")
	writeFixtureJSON(t, path, hostcursor.File{Hooks: hooks})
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
