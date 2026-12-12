package installcmd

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

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"

	claudepre "github.com/sviatsviatsviat/wat/internal/hookapis/claude/hooks/tool/pretooluse"
	copilotpre "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	cursorpre "github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/pretooluse"
)

const watBinary = "wat"

const (
	handlerCommand = "command"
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

	deps := installTestProject(project, installTestModules()...)

	watAbs := filepath.Join(project, "bin", watBinary)
	if err := installWithFixture(config{
		Agents:  agentPlan{Claude: true, Copilot: true, Cursor: true},
		WatPath: watAbs,
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

	// Claude settings.json two-level shape.
	claudePath := filepath.Join(project, ".claude", "settings.json")
	settings := readFixtureJSON[claudeFile](t, claudePath)
	if len(settings.Hooks) == 0 {
		t.Fatalf("expected claude hooks to be populated")
	}
	foundClaude := false
	for event, groups := range settings.Hooks {
		for _, g := range groups {
			for _, raw := range g.Hooks {
				h := parseHandler[shared.ClaudeHandler](t, raw)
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
	if !namesWat || !shared.IsWatManagedCommand(command, agent, event, watAbs) {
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
			if got := parseHandler[shared.FlatCommandHandler](t, raw).Cwd; got != want {
				t.Errorf("%s cwd = %q, want %q", event, got, want)
			}
		}
	}
}

func TestInstallProject_mergePreservesUnrelated(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project)

	// Seed Cursor config with an unrelated hook entry.
	unrelated := flatHooks{
		Hooks: map[string][]json.RawMessage{
			"sessionStart": {
				mustHandlerRaw(t, shared.FlatCommandHandler{Type: handlerCommand, Command: echoUnrelated}),
			},
		},
	}
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	writeFixtureJSON(t, cursorPath, unrelated)

	watAbs := filepath.Join(project, "bin", watBinary)
	installFixture(t, project, watAbs, agentPlan{Cursor: true})

	got := readFixtureJSON[flatHooks](t, cursorPath)
	raw := got.Hooks["sessionStart"][0]
	h := parseHandler[shared.FlatCommandHandler](t, raw)
	if h.Command != echoUnrelated {
		t.Fatalf("unrelated command changed: %q", h.Command)
	}
}

func TestInstallProject_reinstallReplacesWatEntries(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	cursorPath := writeCursorFixture(t, project, map[string][]json.RawMessage{
		"preToolUse": {
			mustHandlerRaw(t, shared.FlatCommandHandler{Type: handlerCommand, Command: watAbs + " hook --agent cursor --event preToolUse"}),
			mustHandlerRaw(t, shared.FlatCommandHandler{Type: handlerCommand, Command: echoKeepMe}),
		},
		// An event no enabled hook handles: its wat entry is stale.
		"stop": {
			mustHandlerRaw(t, shared.FlatCommandHandler{Type: handlerCommand, Command: watAbs + " hook --agent cursor --event stop"}),
		},
	})

	installFixture(t, project, watAbs, agentPlan{Cursor: true})

	got := readFixtureJSON[flatHooks](t, cursorPath)
	if _, ok := got.Hooks["stop"]; ok {
		t.Fatalf("stale stop entry was kept: %#v", got.Hooks["stop"])
	}
	var commands []string
	for _, raw := range got.Hooks["preToolUse"] {
		commands = append(commands, parseHandler[shared.FlatCommandHandler](t, raw).Command)
	}
	if len(commands) != 2 || commands[0] != echoKeepMe {
		t.Fatalf("preToolUse commands = %q, want %q and one wat command", commands, echoKeepMe)
	}
	assertWatCommand(t, commands[1], watAbs, "cursor", "preToolUse")
}

func TestInstallProject_agentFiltering(t *testing.T) {
	project, watAbs := installTestWorkspace(t)
	installFixture(t, project, watAbs, agentPlan{Cursor: true})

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

	deps := installTestProject(project, hooktest.Module{Name: "demo"})
	if err := installWithFixture(config{
		Agents:  agentPlan{Claude: true, Copilot: true, Cursor: true},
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
		agent agentPlan
		path  []string
		seed  string
		want  []string
	}{
		{
			name:  "claude settings and matcher groups",
			agent: agentPlan{Claude: true},
			path:  []string{".claude", "settings.json"},
			seed: `{"permissions":{"deny":["Read(.env)"],"allow":["Bash(a && b)"]},` +
				`"hooks":{"PreToolUse":[{"note":"mine","matcher":"Bash","hooks":[{"type":"command","command":"echo mine"}]}]},"env":{"A":"1"}}`,
			want: []string{`"permissions"`, `"Read(.env)"`, `"Bash(a && b)"`, hooksObject, `"note": "mine"`, `"matcher": "Bash"`, `"env"`},
		},
		{
			name:  "copilot",
			agent: agentPlan{Copilot: true},
			path:  []string{".github", "hooks", "wat.json"},
			seed:  `{"disableAllHooks":true,"version":1,"extra":{"a":1},"hooks":{}}`,
			want:  []string{`"disableAllHooks": true`, `"version": 1`, `"extra"`, hooksObject},
		},
		{
			name:  "cursor",
			agent: agentPlan{Cursor: true},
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
			mustHandlerRaw(t, shared.FlatCommandHandler{
				Type:    handlerCommand,
				Command: oldCommand(project, "cursor", cursorPostToolUse),
			}),
			mustHandlerRaw(t, shared.FlatCommandHandler{
				Type:    handlerCommand,
				Command: echoKeepMe,
			}),
		},
	})

	deps := installTestProject(project, installTestModules()...)
	if err := installWithFixture(config{
		Agents:  agentPlan{Cursor: true},
		WatPath: watAbs,
	}, deps); err != nil {
		t.Fatal(err)
	}

	var got flatHooks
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
	if handler := parseHandler[shared.FlatCommandHandler](t, staleHandlers[0]); handler.Command != echoKeepMe {
		t.Fatalf("preserved command = %q, want echo keep-me", handler.Command)
	}
}

func seedStaleClaudeSettings(t *testing.T, project, claudePath string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(claudePath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := claudeFile{
		Hooks: map[string][]shared.ClaudeMatcherGroup{
			claudePostToolUse: {{
				Matcher: bashTool,
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, shared.ClaudeHandler{
						Type:    handlerCommand,
						Command: oldCommand(project, agentClaude, claudePostToolUse),
					}),
					mustHandlerRaw(t, shared.ClaudeHandler{
						Type:    handlerCommand,
						Command: "echo keep-claude",
					}),
				},
			}},
			claudeSessionEnd: {{
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, shared.ClaudeHandler{
						Type:    handlerCommand,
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

	deps := installTestProject(project, installTestModules()...)
	if err := installWithFixture(config{
		Agents:  agentPlan{Claude: true},
		WatPath: watAbs,
	}, deps); err != nil {
		t.Fatal(err)
	}

	var got claudeFile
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
	if handler := parseHandler[shared.ClaudeHandler](t, groups[0].Hooks[0]); handler.Command != "echo keep-claude" {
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
	if err := os.WriteFile(filepath.Join(project, shared.WatFile), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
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
	return hooktest.Module{Name: "demo", Hooks: hooks}
}

func installTestModules() []hooktest.Module {
	return []hooktest.Module{demoModule(claudePreToolHook(), copilotPreToolHook(), cursorPreToolHook())}
}

func mustHandlerRaw[T any](t *testing.T, h T) json.RawMessage {
	t.Helper()
	raw, err := json.Marshal(h)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func parseHandler[T any](t *testing.T, raw json.RawMessage) T {
	t.Helper()
	parsed, err := shared.ParseHandler[T](raw)
	if err != nil {
		t.Fatalf("parse handler: %v", err)
	}
	return parsed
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
	return install(cfg, DefaultDeps())
}

func runInstall(t *testing.T, project, agent, watPath string, errOut io.Writer) int {
	t.Helper()
	cmd := New(DefaultDeps(), installTestProject(project, installTestModules()...), errOut)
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
		{Name: "off", Off: true, Hooks: []common.Hook{cursorPreToolHook()}},
		{Name: "on", Off: true, Hooks: []common.Hook{claudePreToolHook()}},
	}

	watAbs := filepath.Join(project, "bin", watBinary)
	if err := installWithFixture(config{
		Agents:  agentPlan{Claude: true, Cursor: true},
		WatPath: watAbs,
	}, installTestProject(project, mods...)); err != nil {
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
	cfg := config{Agents: agentPlan{Claude: true}, WatPath: watAbs}
	if err := installWithFixture(cfg, installTestProject(project, installTestModules()...)); err != nil {
		t.Fatal(err)
	}

	writeWatConfig(t, project, `{"demo": {"enabled": false}}`)
	if err := installWithFixture(cfg, installTestProject(project, installTestModules()...)); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(filepath.Join(project, ".claude", "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	var got claudeFile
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
		Agents:  agentPlan{Claude: true},
		WatPath: filepath.Join(project, "bin", watBinary),
	}, installTestProject(project, installTestModules()...))

	if err == nil || !strings.Contains(err.Error(), `no module named "nosuch"`) {
		t.Fatalf("err = %v, want the unknown module", err)
	}
	if _, statErr := os.Stat(filepath.Join(project, ".claude", "settings.json")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("settings.json was written for an invalid configuration (stat err = %v)", statErr)
	}
}

func TestRun_exitCodes(t *testing.T) {
	t.Run("writes wat hook commands", func(t *testing.T) {
		project := t.TempDir()
		writeWatProjectFixture(t, project)
		errBuf := &bytes.Buffer{}
		watAbs := filepath.Join(project, "bin", watBinary)

		if code := runInstall(t, project, agentClaude, watAbs, errBuf); code != 0 {
			t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
		}
		settings := readFixtureJSON[claudeFile](t, filepath.Join(project, ".claude", "settings.json"))
		groups := settings.Hooks[claudePreToolUse]
		if len(groups) != 1 || len(groups[0].Hooks) != 1 {
			t.Fatalf("PreToolUse groups = %#v, want one wat handler", groups)
		}
		handler := parseHandler[shared.ClaudeHandler](t, groups[0].Hooks[0])
		assertClaudeCommand(t, handler.Command, watAbs, claudePreToolUse)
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

func installFixture(t *testing.T, project, watPath string, agents agentPlan) {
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

func writeCursorFixture(t *testing.T, project string, hooks map[string][]json.RawMessage) string {
	t.Helper()
	path := filepath.Join(project, ".cursor", "hooks.json")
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

type claudeFile struct {
	Hooks map[string][]shared.ClaudeMatcherGroup `json:"hooks"`
}

type flatHooks struct {
	Hooks map[string][]json.RawMessage `json:"hooks"`
}
