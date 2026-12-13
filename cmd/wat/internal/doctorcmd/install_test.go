package doctorcmd

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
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
	installTestWatAbs = "/usr/bin/wat"
	installTestPath   = "/project/alpha/hooks.json"
)

var installTestExpected = []string{preToolUseEvent}

func alphaInstallResults(body []byte) []result {
	cfg := agentConfig{agent: agentNamed("alpha"), path: installTestPath}
	return agentInstall(installTestConfig(body), testAgents, cfg, installTestWatAbs, installTestExpected)
}

func TestAgentInstall_results(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		results := alphaInstallResults([]byte(`{"hooks":{}}`))
		if statusCount(results, warn) == 0 {
			t.Fatalf("expected missing Warn results, got %#v", results)
		}
		if statusCount(results, fail) != 0 {
			t.Fatalf("missing entries must not Fail, got %#v", results)
		}
		if !hasMessageContaining(results, "missing hook entry") {
			t.Fatalf("expected missing message, got %#v", results)
		}
	})

	t.Run("single", func(t *testing.T) {
		body, err := alphaConfigJSON(installTestWatAbs, false)
		if err != nil {
			t.Fatal(err)
		}
		results := alphaInstallResults(body)
		if len(results) != 1 || results[0].status != pass {
			t.Fatalf("want single Pass, got %#v", results)
		}
	})

	t.Run("duplicate", func(t *testing.T) {
		body, err := alphaConfigJSON(installTestWatAbs, true)
		if err != nil {
			t.Fatal(err)
		}
		results := alphaInstallResults(body)
		if !hasMessageContaining(results, "duplicate wat-managed entries") {
			t.Fatalf("expected duplicate message, got %#v", results)
		}
	})
}

func TestAgentInstall_commandMismatches(t *testing.T) {
	t.Run("invalid-command", func(t *testing.T) {
		results := alphaInstallResults([]byte(`{
			"hooks": {
				"PreToolUse": [{"type":"command","command":"/usr/bin/wat hook --agent alpha --event NotARealEvent"}]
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
		results := alphaInstallResults([]byte(`{
			"hooks": {
				"SessionStart": [{"type":"command","command":"/usr/bin/wat hook --agent alpha --event PreToolUse"}]
			}
		}`))
		if !hasMessageContaining(results, `hooks["SessionStart"] has --event "PreToolUse"`) {
			t.Fatalf("expected event slot Warn, got %#v", results)
		}
		if statusCount(results, fail) != 0 {
			t.Fatalf("slot mismatch must not Fail when event is registered, got %#v", results)
		}
	})

	t.Run("agent-slot-mismatch", func(t *testing.T) {
		results := alphaInstallResults([]byte(`{
			"hooks": {
				"PreToolUse": [{"type":"command","command":"/usr/bin/wat hook --agent beta --event PreToolUse"}]
			}
		}`))
		if !hasMessageContaining(results, `hooks["PreToolUse"] has --agent "beta"`) {
			t.Fatalf("expected agent slot Warn, got %#v", results)
		}
		if statusCount(results, fail) != 0 {
			t.Fatalf("agent slot mismatch must not Fail, got %#v", results)
		}
	})
}

func TestCollectWatCommands(t *testing.T) {
	config := agentNamed("alpha").Config

	t.Run("wat commands only", func(t *testing.T) {
		deps := installTestConfig([]byte(`{"hooks":{"preToolUse":[{"command":"/usr/bin/wat hook --agent alpha --event preToolUse"},{"command":"echo other"}]}}`))
		cmds, err := collectWatCommands(deps, config, "hooks.json")
		if err != nil {
			t.Fatal(err)
		}
		if len(cmds) != 1 || cmds[0].Event != lowerPreToolUseEvent || !strings.Contains(cmds[0].Command, lowerPreToolUseEvent) {
			t.Fatalf("cmds = %#v", cmds)
		}
	})

	t.Run("malformed", func(t *testing.T) {
		_, err := collectWatCommands(installTestConfig([]byte(`{"hooks":[]}`)), config, "hooks.json")
		if err == nil || !strings.Contains(err.Error(), "hooks.json: ") {
			t.Fatalf("err = %v, want one that names the file", err)
		}
	})
}

func TestValidateWatCommand(t *testing.T) {
	tests := []struct {
		name    string
		command string
		ok      bool
		wantSub string
	}{
		{name: "valid", command: "wat hook --agent alpha --event PreToolUse", ok: true},
		{name: "malformed flags", command: "wat hook --agent alpha", ok: false, wantSub: "invalid wat hook command"},
		{name: "invalid agent", command: "wat hook --agent nosuch --event PreToolUse", ok: false, wantSub: "invalid --agent"},
		{name: "unregistered event is syntactically valid", command: "wat hook --agent alpha --event NotReal", ok: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg, ok := validateWatCommand(testAgents, tt.command)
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
	alphaPath := filepath.Join(root, "alpha", "hooks.json")
	if err := os.MkdirAll(filepath.Join(root, "alpha"), 0o755); err != nil {
		t.Fatal(err)
	}
	body, err := alphaConfigJSON("/usr/bin/wat", false)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alphaPath, body, 0o644); err != nil {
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
		if path == alphaPath {
			return body, nil
		}
		return nil, os.ErrNotExist
	}

	_ = install(deps, testAgents, shared.Project{Root: root, Hooks: hooksForEvents("alpha", preToolUseEvent)})
	// Only the presence scan stats a config.
	if n := statCalls[alphaPath]; n != 1 {
		t.Fatalf("stat(%s) called %d times, want 1", alphaPath, n)
	}
}

func alphaConfigJSON(watAbs string, duplicate bool) ([]byte, error) {
	entry := map[string]any{typeKey: commandType, commandType: fmt.Sprintf("%s hook --agent alpha --event %s", watAbs, preToolUseEvent)}
	entries := []map[string]any{entry}
	if duplicate {
		entries = append(entries, entry)
	}
	return json.Marshal(map[string]any{hooksKey: map[string]any{preToolUseEvent: entries}})
}

func hooksForEvents(agent string, events ...string) []common.Hook {
	targets := make([]common.Target, len(events))
	for i, event := range events {
		targets[i] = common.Target{Agent: agent, Event: event}
	}
	return []common.Hook{targetsHook{targets}}
}

func statusCount(results []result, want status) int {
	n := 0
	for _, r := range results {
		if r.status == want {
			n++
		}
	}
	return n
}

func hasMessageContaining(results []result, sub string) bool {
	for _, r := range results {
		if strings.Contains(r.message, sub) {
			return true
		}
	}
	return false
}

func agentNamed(name string) common.Agent {
	agent, err := shared.FindAgent(testAgents, name)
	if err != nil {
		panic(err)
	}
	return agent
}

func installTestConfig(body []byte) Deps {
	return Deps{ReadFile: func(string) ([]byte, error) { return body, nil }}
}
