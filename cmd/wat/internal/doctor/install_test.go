package doctor

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/installcfg"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	commandType          = "command"
	hooksKey             = "hooks"
	lowerPreToolUseEvent = "preToolUse"
	preToolUseEvent      = "PreToolUse"
	typeKey              = "type"
)

const (
	installTestWatAbs     = "/usr/bin/wat"
	installTestClaudePath = "/project/.claude/settings.json"
)

var installTestExpected = []string{preToolUseEvent}

// claudeInstallResults runs agentInstall for Claude against a config holding body.
func claudeInstallResults(body []byte) []Result {
	return agentInstall(installTestConfig(body), "claude", installTestClaudePath, installTestWatAbs, installTestExpected)
}

func TestAgentInstall_results(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		results := claudeInstallResults([]byte(`{"hooks":{}}`))
		if statusCount(results, Warn) == 0 {
			t.Fatalf("expected missing Warn results, got %#v", results)
		}
		if statusCount(results, Fail) != 0 {
			t.Fatalf("missing entries must not Fail, got %#v", results)
		}
		if !hasMessageContaining(results, "missing hook entry") {
			t.Fatalf("expected missing message, got %#v", results)
		}
	})

	t.Run("single", func(t *testing.T) {
		body, err := claudeConfigJSON(installTestWatAbs, false)
		if err != nil {
			t.Fatal(err)
		}
		results := claudeInstallResults(body)
		if len(results) != 1 || results[0].Status != Pass {
			t.Fatalf("want single Pass, got %#v", results)
		}
	})

	t.Run("duplicate", func(t *testing.T) {
		body, err := claudeConfigJSON(installTestWatAbs, true)
		if err != nil {
			t.Fatal(err)
		}
		results := claudeInstallResults(body)
		if !hasMessageContaining(results, "duplicate wat-managed entries") {
			t.Fatalf("expected duplicate message, got %#v", results)
		}
	})
}

func TestAgentInstall_commandMismatches(t *testing.T) {
	t.Run("invalid-command", func(t *testing.T) {
		results := claudeInstallResults([]byte(`{
			"hooks": {
				"PreToolUse": [{
					"hooks": [{"type":"command","command":"/usr/bin/wat hook --agent claude --event NotARealEvent"}]
				}]
			}
		}`))
		if !hasMessageContaining(results, "unregistered --event") {
			t.Fatalf("expected unregistered event message, got %#v", results)
		}
		if !hasMessageContaining(results, `hooks["PreToolUse"] has --event "NotARealEvent"`) {
			t.Fatalf("expected slot mismatch Warn, got %#v", results)
		}
	})

	t.Run("event-slot-mismatch", func(t *testing.T) {
		results := claudeInstallResults([]byte(`{
			"hooks": {
				"SessionStart": [{
					"hooks": [{"type":"command","command":"/usr/bin/wat hook --agent claude --event PreToolUse"}]
				}]
			}
		}`))
		if !hasMessageContaining(results, `hooks["SessionStart"] has --event "PreToolUse"`) {
			t.Fatalf("expected event slot Warn, got %#v", results)
		}
		if statusCount(results, Fail) != 0 {
			t.Fatalf("slot mismatch must not Fail when event is registered, got %#v", results)
		}
	})

	t.Run("agent-slot-mismatch", func(t *testing.T) {
		results := claudeInstallResults([]byte(`{
			"hooks": {
				"PreToolUse": [{
					"hooks": [{"type":"command","command":"/usr/bin/wat hook --agent cursor --event PreToolUse"}]
				}]
			}
		}`))
		if !hasMessageContaining(results, `hooks["PreToolUse"] has --agent "cursor"`) {
			t.Fatalf("expected agent slot Warn, got %#v", results)
		}
		if statusCount(results, Fail) != 0 {
			t.Fatalf("agent slot mismatch must not Fail, got %#v", results)
		}
	})
}

func TestCollectWatCommands_claude(t *testing.T) {
	t.Run("claude", func(t *testing.T) {
		body := []byte(`{
			"hooks": {
				"PreToolUse": [{
					"hooks": [
						{"type":"command","command":"/usr/bin/wat hook --agent claude --event PreToolUse"},
						{"type":"prompt","prompt":"skip"},
						{"type":"command","command":"echo other"}
					]
				}]
			}
		}`)
		deps := installTestConfig(body)
		cmds, err := collectWatCommands(deps, "claude", "settings.json")
		if err != nil {
			t.Fatal(err)
		}
		if len(cmds) != 1 || cmds[0].configEvent != preToolUseEvent || !strings.Contains(cmds[0].command, preToolUseEvent) {
			t.Fatalf("cmds = %#v", cmds)
		}
	})

	t.Run("claude malformed", func(t *testing.T) {
		body := []byte(`{"hooks":{"PreToolUse":[{"hooks":["not-an-object"]}]}}`)
		deps := installTestConfig(body)
		_, err := collectWatCommands(deps, "claude", "settings.json")
		if err == nil || !strings.Contains(err.Error(), "malformed hook entry") {
			t.Fatalf("got err %v, want malformed hook entry", err)
		}
	})
}

func TestCollectWatCommands_flatAgents(t *testing.T) {
	t.Run("copilot", func(t *testing.T) {
		body := []byte(`{
			"version": 1,
			"hooks": {
				"preToolUse": [
					{"type":"command","command":"/usr/bin/wat hook --agent copilot --event preToolUse"},
					{"type":"prompt","prompt":"skip"}
				]
			}
		}`)
		deps := installTestConfig(body)
		cmds, err := collectWatCommands(deps, "copilot", "wat.json")
		if err != nil {
			t.Fatal(err)
		}
		if len(cmds) != 1 || cmds[0].configEvent != lowerPreToolUseEvent {
			t.Fatalf("cmds = %#v", cmds)
		}
	})

	t.Run("cursor", func(t *testing.T) {
		body := []byte(`{
			"version": 1,
			"hooks": {
				"preToolUse": [
					{"command":"/usr/bin/wat hook --agent cursor --event preToolUse"},
					{"type":"prompt","prompt":"skip"}
				]
			}
		}`)
		deps := installTestConfig(body)
		cmds, err := collectWatCommands(deps, "cursor", "hooks.json")
		if err != nil {
			t.Fatal(err)
		}
		if len(cmds) != 1 || cmds[0].configEvent != lowerPreToolUseEvent {
			t.Fatalf("cmds = %#v", cmds)
		}
	})
}

func TestFlatWatCommands_filters(t *testing.T) {
	hooks := map[string][]json.RawMessage{
		lowerPreToolUseEvent: {
			json.RawMessage(`{"type":"command","command":"wat hook --agent copilot --event preToolUse"}`),
			json.RawMessage(`{"type":"command","command":"echo hi"}`),
			json.RawMessage(`{"type":"prompt","prompt":"x"}`),
			json.RawMessage(`not-json`),
		},
	}
	cmds, err := flatWatCommands(hooks, func(raw json.RawMessage) (string, bool) {
		var h struct {
			Type    string `json:"type"`
			Command string `json:"command"`
		}
		if json.Unmarshal(raw, &h) != nil {
			return "", false
		}
		if h.Type != "" && h.Type != commandType {
			return "", false
		}
		return h.Command, true
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 1 || cmds[0].configEvent != lowerPreToolUseEvent || cmds[0].command != "wat hook --agent copilot --event preToolUse" {
		t.Fatalf("cmds = %#v", cmds)
	}
}

func TestValidateWatCommand(t *testing.T) {
	tests := []struct {
		name    string
		command string
		ok      bool
		wantSub string
	}{
		{name: "valid", command: "wat hook --agent claude --event PreToolUse", ok: true},
		{name: "malformed flags", command: "wat hook --agent claude", ok: false, wantSub: "invalid wat hook command"},
		{name: "invalid agent", command: "wat hook --agent nosuch --event PreToolUse", ok: false, wantSub: "invalid --agent"},
		{name: "unregistered event is syntactically valid", command: "wat hook --agent claude --event NotReal", ok: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, ok := validateWatCommand(tt.command)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v (msg %q)", ok, tt.ok, msg)
			}
			if !tt.ok && !strings.Contains(msg, tt.wantSub) {
				t.Fatalf("msg = %q, want substring %q", msg, tt.wantSub)
			}
		})
	}
}

func TestInstall_reusesCachedStats(t *testing.T) {
	root := t.TempDir()
	watDir := filepath.Join(root, ".wat")
	claudePath := filepath.Join(root, ".claude", "settings.json")
	if err := os.MkdirAll(filepath.Join(root, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	body, err := claudeConfigJSON("/usr/bin/wat", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(claudePath, body, 0o644); err != nil {
		t.Fatal(err)
	}

	statCalls := map[string]int{}
	deps := DefaultDeps()
	deps.LookPath = func(string) (string, error) { return "/usr/bin/wat", nil }
	baseStat := deps.Stat
	deps.Stat = func(path string) (os.FileInfo, error) {
		statCalls[path]++
		return baseStat(path)
	}
	deps.ReadFile = func(path string) ([]byte, error) {
		if path == claudePath {
			return body, nil
		}
		return nil, os.ErrNotExist
	}

	_ = Install(deps, Context{WatDir: watDir, Config: configForEvents("claude", preToolUseEvent)})
	// One Stat from the presence scan, one from disableAllHooks — not a third from the install loop.
	if n := statCalls[claudePath]; n != 2 {
		t.Fatalf("stat(%s) called %d times, want 2", claudePath, n)
	}
}

func claudeConfigJSON(watAbs string, duplicate bool) ([]byte, error) {
	events := []string{preToolUseEvent}
	hooks := map[string][]map[string]any{}
	for _, event := range events {
		cmd := installcfg.WatHookCommand(watAbs, "claude", event)
		entries := []map[string]any{{
			typeKey:     commandType,
			commandType: cmd,
		}}
		if duplicate && event == events[0] {
			entries = append(entries, map[string]any{
				typeKey:     commandType,
				commandType: cmd,
			})
		}
		hooks[event] = []map[string]any{{
			hooksKey: entries,
		}}
	}
	return json.Marshal(map[string]any{hooksKey: hooks})
}

// configForEvents returns a Config whose one enabled hook targets the given
// events of agent.
func configForEvents(agent string, events ...string) *config.Config {
	targets := make([]common.Target, len(events))
	for i, event := range events {
		targets[i] = common.Target{Agent: agent, Event: event}
	}
	return &config.Config{Modules: []config.Enabled{{
		Module: modules.Module{Name: "demo", Hooks: []common.Hook{targetsHook{targets}}},
	}}}
}

// targetsHook is a common.Hook with fixed targets.
type targetsHook struct{ targets []common.Target }

func (h targetsHook) Targets() []common.Target { return h.targets }
func (targetsHook) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, nil
}

func statusCount(results []Result, status Status) int {
	n := 0
	for _, r := range results {
		if r.Status == status {
			n++
		}
	}
	return n
}

func hasMessageContaining(results []Result, sub string) bool {
	for _, r := range results {
		if strings.Contains(r.Message, sub) {
			return true
		}
	}
	return false
}

func installTestConfig(body []byte) Deps {
	return Deps{ReadFile: func(string) ([]byte, error) { return body, nil }}
}
