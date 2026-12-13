package doctorcmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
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
	installTestRoot   = "/project"
)

var installTestExpected = []string{preToolUseEvent}

func alphaResults(body []byte) []result {
	deps := installTestConfig(body)
	return checkAgent(deps, testAgents, agentNamed("alpha"), installTestRoot, installTestWatAbs, installTestExpected)
}

func TestCheckAgent_results(t *testing.T) {
	t.Run("missing", func(t *testing.T) {
		results := alphaResults([]byte(`{"hooks":{}}`))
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
		results := alphaResults(body)
		if len(results) != 1 || results[0].status != pass {
			t.Fatalf("want single Pass, got %#v", results)
		}
	})

	t.Run("duplicate", func(t *testing.T) {
		body, err := alphaConfigJSON(installTestWatAbs, true)
		if err != nil {
			t.Fatal(err)
		}
		results := alphaResults(body)
		if !hasMessageContaining(results, "duplicate wat-managed entries") {
			t.Fatalf("expected duplicate message, got %#v", results)
		}
	})
}

func TestCheckAgent_commandMismatches(t *testing.T) {
	t.Run("invalid-command", func(t *testing.T) {
		results := alphaResults([]byte(`{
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
		results := alphaResults([]byte(`{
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
		results := alphaResults([]byte(`{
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

func TestWatCommands(t *testing.T) {
	file := hooktest.ParseConfig(t, `{"hooks":{"preToolUse":[{"command":"/usr/bin/wat hook --agent alpha --event preToolUse"},{"command":"echo other"}]}}`)
	cmds, err := watCommands(agentNamed("alpha").Config, file)
	if err != nil {
		t.Fatal(err)
	}
	if len(cmds) != 1 || cmds[0].Event != lowerPreToolUseEvent || !strings.Contains(cmds[0].Command, lowerPreToolUseEvent) {
		t.Fatalf("cmds = %#v", cmds)
	}
}

func TestCheckAgent_unreadableFile(t *testing.T) {
	for body, want := range map[string]string{`{"hooks":[]}`: "alpha/hooks.json: ", `{`: "parse "} {
		results := alphaResults([]byte(body))
		if len(results) != 1 || results[0].status != fail || !strings.Contains(results[0].message, want) {
			t.Errorf("%s: results = %#v, want one failure with %q", body, results, want)
		}
	}
}

func TestCheckAgent_inaccessibleFileIsNotReportedMissing(t *testing.T) {
	deps := installTestConfig(nil)
	deps.Stat = func(string) (os.FileInfo, error) { return nil, os.ErrPermission }

	results := checkAgent(deps, testAgents, agentNamed("alpha"), installTestRoot, installTestWatAbs, installTestExpected)

	if len(results) != 1 || results[0].status != fail {
		t.Fatalf("results = %#v, want only the stat failure", results)
	}
}

func TestCheckInstalledEntry_invalidCommand(t *testing.T) {
	for command, want := range map[string]string{
		"wat hook --agent alpha":                             "invalid wat hook command",
		"wat hook --agent nosuch --event " + preToolUseEvent: "invalid --agent",
	} {
		entry := common.InstalledCommand{Event: preToolUseEvent, Command: command}
		results := checkInstalledEntry(testAgents, "alpha", installTestWatAbs, installTestExpected, entry)
		if len(results) != 1 || results[0].status != fail || !strings.Contains(results[0].message, want) {
			t.Errorf("%q: results = %#v, want one failure with %q", command, results, want)
		}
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
	return Deps{
		Stat:     func(string) (os.FileInfo, error) { return nil, nil },
		ReadFile: func(string) ([]byte, error) { return body, nil },
	}
}
