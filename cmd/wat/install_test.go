package main

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/hookconfig"
	hostclaude "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/claude"
	hostcopilot "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/copilot"
	hostcursor "github.com/sviatsviatsviat/wat/cmd/wat/internal/hostconfig/cursor"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
	"github.com/sviatsviatsviat/wat/internal/agent/claude"
	claudepre "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/pretooluse"
	copilotpre "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/agent/cursor"
	cursorpre "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/module"
)

func TestInstallProject_freshInstallAll(t *testing.T) {
	dir := t.TempDir()
	project := filepath.Join(dir, "project")
	subdir := filepath.Join(project, "a", "b")
	if err := os.MkdirAll(subdir, 0o755); err != nil {
		t.Fatal(err)
	}
	writeWatProjectFixture(t, project, demoConfig)

	deps := installTestDeps(subdir)

	watAbs := filepath.Join(project, "bin", "wat")
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
		WatPath: watAbs,
		Modules: installTestModules(),
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

	// Claude settings.json two-level shape.
	claudePath := filepath.Join(project, ".claude", "settings.json")
	claudeBytes, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatalf("read %s: %v", claudePath, err)
	}
	var settings hostclaude.Settings
	if err := json.Unmarshal(claudeBytes, &settings); err != nil {
		t.Fatalf("parse %s: %v\n%s", claudePath, err, string(claudeBytes))
	}
	if len(settings.Hooks) == 0 {
		t.Fatalf("expected claude hooks to be populated")
	}
	foundClaude := false
	for event, groups := range settings.Hooks {
		for _, g := range groups {
			for _, raw := range g.Hooks {
				h := parseHandler[hostclaude.Handler](t, raw)
				if strings.Contains(h.Command, "hook --agent claude --event "+event) {
					want := installcfg.WatHookCommand(watAbs, "claude", event)
					if h.Command != want {
						t.Fatalf("claude command = %q, want %q", h.Command, want)
					}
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
	copilotBytes, err := os.ReadFile(copilotPath)
	if err != nil {
		t.Fatalf("read %s: %v", copilotPath, err)
	}
	var copilotFile hostcopilot.File
	if err := json.Unmarshal(copilotBytes, &copilotFile); err != nil {
		t.Fatalf("parse %s: %v\n%s", copilotPath, err, string(copilotBytes))
	}
	if copilotFile.Version != 1 {
		t.Fatalf("copilot version = %d, want 1", copilotFile.Version)
	}
	if len(copilotFile.Hooks) == 0 {
		t.Fatalf("expected copilot hooks to be populated")
	}

	// Cursor hooks file flat shape.
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	cursorBytes, err := os.ReadFile(cursorPath)
	if err != nil {
		t.Fatalf("read %s: %v", cursorPath, err)
	}
	var cursorFile hostcursor.File
	if err := json.Unmarshal(cursorBytes, &cursorFile); err != nil {
		t.Fatalf("parse %s: %v\n%s", cursorPath, err, string(cursorBytes))
	}
	if cursorFile.Version != 1 {
		t.Fatalf("cursor version = %d, want 1", cursorFile.Version)
	}
	if len(cursorFile.Hooks) == 0 {
		t.Fatalf("expected cursor hooks to be populated")
	}
}

func TestInstallProject_mergePreservesUnrelated(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)

	// Seed Cursor config with an unrelated hook entry.
	unrelated := hostcursor.File{
		Version: 1,
		Hooks: map[string][]json.RawMessage{
			"sessionStart": {
				mustHandlerRaw(t, hostcursor.Handler{Type: hostcursor.HandlerTypeCommand, Command: "echo unrelated"}),
			},
		},
	}
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	if err := os.MkdirAll(filepath.Dir(cursorPath), 0o755); err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(unrelated, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(cursorPath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	deps := installTestDeps(project)
	watAbs := filepath.Join(project, "bin", "wat")
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Cursor: true},
		WatPath: watAbs,
		Modules: installTestModules(),
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

	gotBytes, err := os.ReadFile(cursorPath)
	if err != nil {
		t.Fatalf("read %s: %v", cursorPath, err)
	}
	var got hostcursor.File
	if err := json.Unmarshal(gotBytes, &got); err != nil {
		t.Fatalf("parse %s: %v", cursorPath, err)
	}
	raw := got.Hooks["sessionStart"][0]
	h := parseHandler[hostcursor.Handler](t, raw)
	if h.Command != "echo unrelated" {
		t.Fatalf("unrelated command changed: %q", h.Command)
	}
}

func TestInstallProject_reinstallReplacesWatEntries(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)

	watAbs := filepath.Join(project, "bin", "wat")
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	if err := os.MkdirAll(filepath.Dir(cursorPath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := hostcursor.File{
		Version: 1,
		Hooks: map[string][]json.RawMessage{
			"preToolUse": {
				mustHandlerRaw(t, hostcursor.Handler{Type: hostcursor.HandlerTypeCommand, Command: watAbs + " hook --agent cursor --event preToolUse"}),
				mustHandlerRaw(t, hostcursor.Handler{Type: hostcursor.HandlerTypeCommand, Command: "echo keep-me"}),
			},
			// An event no enabled hook handles: its wat entry is stale.
			"stop": {
				mustHandlerRaw(t, hostcursor.Handler{Type: hostcursor.HandlerTypeCommand, Command: watAbs + " hook --agent cursor --event stop"}),
			},
		},
	}
	b, _ := json.MarshalIndent(seed, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(cursorPath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	deps := installTestDeps(project)
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Cursor: true},
		WatPath: watAbs,
		Modules: installTestModules(),
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

	gotBytes, err := os.ReadFile(cursorPath)
	if err != nil {
		t.Fatalf("read %s: %v", cursorPath, err)
	}
	var got hostcursor.File
	if err := json.Unmarshal(gotBytes, &got); err != nil {
		t.Fatalf("parse %s: %v", cursorPath, err)
	}
	if _, ok := got.Hooks["stop"]; ok {
		t.Fatalf("stale stop entry was kept: %#v", got.Hooks["stop"])
	}
	var commands []string
	for _, raw := range got.Hooks["preToolUse"] {
		commands = append(commands, parseHandler[hostcursor.Handler](t, raw).Command)
	}
	want := []string{"echo keep-me", installcfg.WatHookCommand(watAbs, "cursor", "preToolUse")}
	if !reflect.DeepEqual(commands, want) {
		t.Fatalf("preToolUse commands = %q, want %q", commands, want)
	}
}

func TestInstallProject_agentFiltering(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)

	deps := installTestDeps(project)
	watAbs := filepath.Join(project, "bin", "wat")
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Cursor: true},
		WatPath: watAbs,
		Modules: installTestModules(),
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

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
	writeWatProjectFixture(t, project, "")

	deps := installTestDeps(project)
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
		WatPath: filepath.Join(project, "bin", "wat"),
		Modules: []module.Module{{Name: "demo"}},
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

func TestUpsertClaudeGroups_preservesUnrelatedRemovesWatManaged(t *testing.T) {
	watAbs := "/bin/wat"
	event := claudePreToolUse
	cmd := installcfg.WatHookCommand(watAbs, "claude", event)

	groups := []hostclaude.MatcherGroup{
		{
			Matcher: "Bash",
			Hooks: []json.RawMessage{
				mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: "echo unrelated"}),
			},
		},
		{
			Hooks: []json.RawMessage{
				mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: watAbs + " hook --agent claude --event " + event}),
				mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: "echo keep-me"}),
			},
		},
	}

	got := installcfg.UpsertClaudeGroups(groups, cmd, "claude", event, watAbs)
	if len(got) != 2 {
		t.Fatalf("group count = %d, want 2", len(got))
	}
	if got[0].Matcher != "Bash" {
		t.Fatalf("first group matcher = %q, want Bash", got[0].Matcher)
	}
	if h := parseHandler[hostclaude.Handler](t, got[0].Hooks[0]); h.Command != "echo unrelated" {
		t.Fatalf("unrelated matcher-group command changed: %q", h.Command)
	}
	if h := parseHandler[hostclaude.Handler](t, got[1].Hooks[0]); h.Command != "echo keep-me" {
		t.Fatalf("unrelated default-group command removed: %q", h.Command)
	}
	watCount := countClaudeWatHandlers(t, got[1].Hooks, "claude", event)
	if watCount != 1 {
		t.Fatalf("default group wat handler count = %d, want 1", watCount)
	}
	if h := parseHandler[hostclaude.Handler](t, got[1].Hooks[len(got[1].Hooks)-1]); h.Command != cmd {
		t.Fatalf("new wat command = %q, want %q", h.Command, cmd)
	}
}

func TestUpsertClaudeGroups_dropsEmptyGroups(t *testing.T) {
	watAbs := "/bin/wat"
	event := claudePreToolUse
	cmd := installcfg.WatHookCommand(watAbs, "claude", event)

	groups := []hostclaude.MatcherGroup{
		{
			Hooks: []json.RawMessage{
				mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: watAbs + " hook --agent claude --event " + event}),
			},
		},
		{
			Matcher: "Write",
			Hooks: []json.RawMessage{
				mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: "echo unrelated"}),
			},
		},
	}

	got := installcfg.UpsertClaudeGroups(groups, cmd, "claude", event, watAbs)
	if len(got) != 2 {
		t.Fatalf("group count = %d, want 2 (empty wat-only group removed, Write group kept, new default added)", len(got))
	}
	if got[0].Matcher != "Write" {
		t.Fatalf("first group matcher = %q, want Write", got[0].Matcher)
	}
	if got[1].Matcher != "" {
		t.Fatalf("second group should be default matcher group, got matcher %q", got[1].Matcher)
	}
	if countClaudeWatHandlers(t, got[1].Hooks, "claude", event) != 1 {
		t.Fatalf("expected exactly one wat handler in new default group")
	}
}

func TestUpsertClaudeGroups_multipleDefaultGroupsOnlyFirstGetsWat(t *testing.T) {
	watAbs := "/bin/wat"
	event := claudePreToolUse
	cmd := installcfg.WatHookCommand(watAbs, "claude", event)

	groups := []hostclaude.MatcherGroup{
		{
			Hooks: []json.RawMessage{
				mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: "echo first-default"}),
			},
		},
		{
			Hooks: []json.RawMessage{
				mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: "echo second-default"}),
			},
		},
	}

	got := installcfg.UpsertClaudeGroups(groups, cmd, "claude", event, watAbs)
	if len(got) != 2 {
		t.Fatalf("group count = %d, want 2", len(got))
	}
	if h := parseHandler[hostclaude.Handler](t, got[0].Hooks[0]); h.Command != "echo first-default" {
		t.Fatalf("first default group unrelated hook changed: %q", h.Command)
	}
	if countClaudeWatHandlers(t, got[0].Hooks, "claude", event) != 1 {
		t.Fatalf("first default group should contain exactly one wat handler")
	}
	if countClaudeWatHandlers(t, got[1].Hooks, "claude", event) != 0 {
		t.Fatalf("second default group should not receive wat handler")
	}
	if h := parseHandler[hostclaude.Handler](t, got[1].Hooks[0]); h.Command != "echo second-default" {
		t.Fatalf("second default group structure changed: %q", h.Command)
	}
}

func TestInstallProject_claudeMergePreservesUnrelated(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)

	unrelated := hostclaude.Settings{
		Hooks: map[string][]hostclaude.MatcherGroup{
			claudePreToolUse: {
				{
					Matcher: "Bash",
					Hooks: []json.RawMessage{
						mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: "echo unrelated"}),
					},
				},
			},
		},
	}
	claudePath := filepath.Join(project, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(claudePath), 0o755); err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(unrelated, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(claudePath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	deps := installTestDeps(project)
	watAbs := filepath.Join(project, "bin", "wat")
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true},
		WatPath: watAbs,
		Modules: installTestModules(),
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

	gotBytes, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatalf("read %s: %v", claudePath, err)
	}
	var got hostclaude.Settings
	if err := json.Unmarshal(gotBytes, &got); err != nil {
		t.Fatalf("parse %s: %v", claudePath, err)
	}
	groups := got.Hooks[claudePreToolUse]
	if len(groups) < 2 {
		t.Fatalf("expected matcher group plus default wat group, got %d groups", len(groups))
	}
	if groups[0].Matcher != "Bash" {
		t.Fatalf("matcher group lost: %q", groups[0].Matcher)
	}
	if h := parseHandler[hostclaude.Handler](t, groups[0].Hooks[0]); h.Command != "echo unrelated" {
		t.Fatalf("unrelated matcher-group command changed: %q", h.Command)
	}
}

func TestInstallProject_claudeReinstallReplacesWatEntries(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)

	watAbs := filepath.Join(project, "bin", "wat")
	event := claudePreToolUse
	seed := hostclaude.Settings{
		Hooks: map[string][]hostclaude.MatcherGroup{
			event: {
				{
					Hooks: []json.RawMessage{
						mustHandlerRaw(t, hostclaude.Handler{Type: "command", Command: watAbs + " hook --agent claude --event " + event}),
					},
				},
			},
		},
	}
	claudePath := filepath.Join(project, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(claudePath), 0o755); err != nil {
		t.Fatal(err)
	}
	b, _ := json.MarshalIndent(seed, "", "  ")
	b = append(b, '\n')
	if err := os.WriteFile(claudePath, b, 0o644); err != nil {
		t.Fatal(err)
	}

	deps := installTestDeps(project)
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true},
		WatPath: watAbs,
		Modules: installTestModules(),
	}, deps); err != nil {
		t.Fatalf("installProject: %v", err)
	}

	gotBytes, err := os.ReadFile(claudePath)
	if err != nil {
		t.Fatalf("read %s: %v", claudePath, err)
	}
	var got hostclaude.Settings
	if err := json.Unmarshal(gotBytes, &got); err != nil {
		t.Fatalf("parse %s: %v", claudePath, err)
	}
	var commands []string
	for _, g := range got.Hooks[event] {
		for _, raw := range g.Hooks {
			commands = append(commands, parseHandler[hostclaude.Handler](t, raw).Command)
		}
	}
	want := []string{installcfg.WatHookCommand(watAbs, "claude", event)}
	if !reflect.DeepEqual(commands, want) {
		t.Fatalf("%s commands = %q, want %q", event, commands, want)
	}
}

func TestInstallProject_removesStaleManagedEvents(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)

	watAbs := filepath.Join(project, "bin", "wat")
	cursorPath := filepath.Join(project, ".cursor", "hooks.json")
	if err := os.MkdirAll(filepath.Dir(cursorPath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := hostcursor.File{
		Version: 1,
		Hooks: map[string][]json.RawMessage{
			cursorPostToolUse: {
				mustHandlerRaw(t, hostcursor.Handler{
					Type:    hostcursor.HandlerTypeCommand,
					Command: installcfg.WatHookCommand(filepath.Join(project, "old", "wat"), cursor.Dialect, cursorPostToolUse),
				}),
				mustHandlerRaw(t, hostcursor.Handler{
					Type:    hostcursor.HandlerTypeCommand,
					Command: "echo keep-me",
				}),
			},
		},
	}
	body, err := json.MarshalIndent(seed, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cursorPath, append(body, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}

	deps := installTestDeps(project)
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Cursor: true},
		WatPath: watAbs,
		Modules: installTestModules(),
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
	if handler := parseHandler[hostcursor.Handler](t, staleHandlers[0]); handler.Command != "echo keep-me" {
		t.Fatalf("preserved command = %q, want echo keep-me", handler.Command)
	}
}

func TestInstallProject_removesStaleClaudeManagedEvents(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)

	watAbs := filepath.Join(project, "bin", "wat")
	claudePath := filepath.Join(project, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Dir(claudePath), 0o755); err != nil {
		t.Fatal(err)
	}
	seed := hostclaude.Settings{
		Hooks: map[string][]hostclaude.MatcherGroup{
			claudePostToolUse: {{
				Matcher: "Bash",
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, hostclaude.Handler{
						Type:    "command",
						Command: installcfg.WatHookCommand(filepath.Join(project, "old", "wat"), claude.Dialect, claudePostToolUse),
					}),
					mustHandlerRaw(t, hostclaude.Handler{
						Type:    "command",
						Command: "echo keep-claude",
					}),
				},
			}},
			claudeSessionEnd: {{
				Hooks: []json.RawMessage{
					mustHandlerRaw(t, hostclaude.Handler{
						Type:    "command",
						Command: installcfg.WatHookCommand(filepath.Join(project, "old", "wat"), claude.Dialect, claudeSessionEnd),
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

	deps := installTestDeps(project)
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true},
		WatPath: watAbs,
		Modules: installTestModules(),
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

// demoConfig is the .wat/demo.toml that enables every hook of the demo module.
const demoConfig = "[hooks." + claudePreHook + "]\nenabled = true\n[hooks." + copilotPreHook + "]\nenabled = true\n[hooks." + cursorPreHook + "]\nenabled = true\n"

// writeWatProjectFixture creates a project whose .wat/demo.toml holds config.
func writeWatProjectFixture(t *testing.T, project, config string) {
	t.Helper()
	watDir := filepath.Join(project, ".wat")
	if err := os.MkdirAll(watDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(watDir, "demo.toml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
}

// installTestDeps runs install from dir with no WAT_PROJECT_DIR override.
func installTestDeps(dir string) installcfg.Deps {
	deps := installcfg.DefaultDeps()
	deps.Getwd = func() (string, error) { return dir, nil }
	deps.Getenv = func(string) string { return "" }
	return deps
}

// Event names the tests seed and expect in the agents' native configs.
const (
	claudePreToolUse  = "PreToolUse"
	claudePostToolUse = "PostToolUse"
	claudeSessionEnd  = "SessionEnd"
	cursorPreToolUse  = "preToolUse"
	cursorPostToolUse = "postToolUse"
	cursorSessionEnd  = "sessionEnd"
)

// Names of the demo module's hooks; demo.toml enables all of them.
const (
	claudePreHook  = "claude-pre"
	copilotPreHook = "copilot-pre"
	cursorPreHook  = "cursor-pre"
)

func claudePreToolHook() module.Hook {
	return claudepre.Hook{Name: claudePreHook, Run: func(context.Context, module.Env, claudepre.Event) (claudepre.Output, error) {
		return nil, nil
	}}
}

func copilotPreToolHook() module.Hook {
	return copilotpre.Hook{Name: copilotPreHook, Run: func(context.Context, module.Env, copilotpre.Event) (copilotpre.Output, error) {
		return nil, nil
	}}
}

func cursorPreToolHook() module.Hook {
	return cursorpre.Hook{Name: cursorPreHook, Run: func(context.Context, module.Env, cursorpre.Event) (cursorpre.Output, error) {
		return nil, nil
	}}
}

func demoModule(hooks ...module.Hook) module.Module {
	return module.Module{Name: "demo", Hooks: hooks}
}

// installTestModules has a PreToolUse hook for every agent.
func installTestModules() []module.Module {
	return []module.Module{demoModule(claudePreToolHook(), copilotPreToolHook(), cursorPreToolHook())}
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

func countClaudeWatHandlers(t *testing.T, hooks []json.RawMessage, agent, event string) int {
	t.Helper()
	var n int
	for _, raw := range hooks {
		h := parseHandler[hostclaude.Handler](t, raw)
		if strings.Contains(h.Command, "hook --agent "+agent+" --event "+event) {
			n++
		}
	}
	return n
}

func useInstallDeps(t *testing.T, project string, mods []module.Module) {
	t.Helper()
	prev := watInstallDepsFn
	watInstallDepsFn = func() installDeps {
		return installDeps{Deps: installTestDeps(project), Modules: mods}
	}
	t.Cleanup(func() { watInstallDepsFn = prev })
}

func TestInstallProject_onlyEnabledModulesAreInstalled(t *testing.T) {
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".wat"), 0o755); err != nil {
		t.Fatal(err)
	}
	// Only "on" has a config file, so only its events are installed.
	if err := os.WriteFile(filepath.Join(project, ".wat", "on.toml"), []byte("[hooks."+claudePreHook+"]\nenabled = true\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	mods := []module.Module{
		{Name: "off", Hooks: []module.Hook{cursorPreToolHook()}},
		{Name: "on", Hooks: []module.Hook{claudePreToolHook()}},
	}

	watAbs := filepath.Join(project, "bin", "wat")
	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Cursor: true},
		WatPath: watAbs,
		Modules: mods,
	}, installTestDeps(project)); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(project, ".claude", "settings.json")); err != nil {
		t.Fatalf("the enabled module's claude hook was not installed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(project, ".cursor", "hooks.json")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a disabled module's cursor hook was installed (stat err = %v)", err)
	}
}

func TestInstallProject_onlyEnabledHooksAreInstalled(t *testing.T) {
	project := t.TempDir()
	// demo.toml enables the Claude hook, disables the Cursor hook and omits the Copilot one.
	writeWatProjectFixture(t, project, "[hooks."+claudePreHook+"]\nenabled = true\n[hooks."+cursorPreHook+"]\nenabled = false\n")

	if err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true, Copilot: true, Cursor: true},
		WatPath: filepath.Join(project, "bin", "wat"),
		Modules: installTestModules(),
	}, installTestDeps(project)); err != nil {
		t.Fatal(err)
	}

	if _, err := os.Stat(filepath.Join(project, ".claude", "settings.json")); err != nil {
		t.Fatalf("the enabled hook was not installed: %v", err)
	}
	for _, path := range []string{filepath.Join(project, ".github", "hooks", "wat.json"), filepath.Join(project, ".cursor", "hooks.json")} {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("%s was written for a hook that is not enabled (stat err = %v)", path, err)
		}
	}
}

func TestInstallProject_disablingAModuleRemovesItsEntries(t *testing.T) {
	project := t.TempDir()
	writeWatProjectFixture(t, project, demoConfig)
	watAbs := filepath.Join(project, "bin", "wat")
	cfg := installcfg.Config{Agents: installcfg.AgentPlan{Claude: true}, WatPath: watAbs, Modules: installTestModules()}
	if err := installcfg.Install(cfg, installTestDeps(project)); err != nil {
		t.Fatal(err)
	}

	if err := os.Remove(filepath.Join(project, ".wat", "demo.toml")); err != nil {
		t.Fatal(err)
	}
	if err := installcfg.Install(cfg, installTestDeps(project)); err != nil {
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
	project := t.TempDir()
	if err := os.MkdirAll(filepath.Join(project, ".wat"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".wat", "nosuch.toml"), nil, 0o600); err != nil {
		t.Fatal(err)
	}

	err := installcfg.Install(installcfg.Config{
		Agents:  installcfg.AgentPlan{Claude: true},
		WatPath: filepath.Join(project, "bin", "wat"),
		Modules: installTestModules(),
	}, installTestDeps(project))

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
		writeWatProjectFixture(t, project, demoConfig)
		_, errBuf := captureStreams(t)
		useInstallDeps(t, project, installTestModules())
		watAbs := filepath.Join(project, "bin", "wat")

		code := run([]string{"install", "--agent", "claude", "--wat-path", watAbs})

		if code != exitOK {
			t.Fatalf("exit = %d, stderr = %q", code, errBuf.String())
		}
		data, err := os.ReadFile(filepath.Join(project, ".claude", "settings.json"))
		if err != nil {
			t.Fatal(err)
		}
		// settings.json holds the command JSON-encoded, which escapes the quotes
		// and backslashes of a Windows path.
		want, err := json.Marshal(installcfg.WatHookCommand(watAbs, "claude", claudePreToolUse))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), string(want[1:len(want)-1])) {
			t.Fatalf("settings.json lacks %s:\n%s", want, data)
		}
	})

	t.Run("unknown agent", func(t *testing.T) {
		_, errBuf := captureStreams(t)
		if code := run([]string{"install", "--agent", "nosuch"}); code != exitUsage {
			t.Fatalf("exit = %d, want %d", code, exitUsage)
		}
		if !strings.Contains(errBuf.String(), "unknown agent") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	})

	t.Run("no project", func(t *testing.T) {
		_, errBuf := captureStreams(t)
		useInstallDeps(t, t.TempDir(), installTestModules())
		if code := run([]string{"install", "--wat-path", "wat"}); code != exitRuntimeFailure {
			t.Fatalf("exit = %d, want %d", code, exitRuntimeFailure)
		}
		if !strings.Contains(errBuf.String(), "no .wat/ directory found") {
			t.Fatalf("stderr = %q", errBuf.String())
		}
	})
}
