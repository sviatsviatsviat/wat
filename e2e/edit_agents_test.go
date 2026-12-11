package e2e_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
)

const (
	goModName     = "go.mod"
	pathKey       = "path"
	agentCopilot  = "copilot"
	agentCursor   = "cursor"
	goExemptions  = `{"hooks": {"cite": "(AGENTS.md \"Exemptions\")", "code": ["*.go"], "inline": ["//\\s*nolint"]}}`
	goModRequire  = "go 1.24\n\nrequire github.com/google/uuid v1.6.0\n"
	nolintLine    = "run() //nolint\n"
	exemptionAsk  = "Exemption guard: an inline check exemption in a.go. Suppressing or weakening a check needs the user's consent. (AGENTS.md \"Exemptions\")"
	dependencyAsk = "Dependency guard: go.mod gains github.com/google/uuid. A new dependency needs the user's approval."
)

// editAnswer runs the PreToolUse hook of agent for the tool call in dir and
// returns its stdout, failing the test unless it exited 0 with an empty stderr.
func editAnswer(t *testing.T, binary, dir, agent, event string, fields map[string]any) string {
	t.Helper()
	fields[eventKey] = event
	fields["cwd"] = dir
	fields["session_id"] = "s1"
	fields["conversation_id"] = "c1"
	payload, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(string(payload)), cmdHook, flagAgent, agent, flagEvent, event)
	if code != 0 || stderr != "" {
		t.Fatalf("%s: exit = %d, stderr = %q, want 0 and empty\nstdout:\n%s", agent, code, stderr, stdout)
	}
	return stdout
}

// decisionOf returns the value of the string field of the JSON object in stdout.
func decisionOf(t *testing.T, stdout string, field ...string) string {
	t.Helper()
	var out map[string]any
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("stdout = %q: %v", stdout, err)
	}
	var value any = out
	for _, key := range field {
		object, ok := value.(map[string]any)
		if !ok {
			t.Fatalf("stdout = %q has no field %v", stdout, field)
		}
		value = object[key]
	}
	got, _ := value.(string)
	return got
}

// TestWatHook_copilotEditIsGuarded checks that the guards read Copilot's edit
// fields, old_str, new_str and file_text, and answer in Copilot's format.
func TestWatHook_copilotEditIsGuarded(t *testing.T) {
	binary, dir := guardedProject(t)
	tests := []struct {
		name  string
		tool  string
		input map[string]any
		want  string
	}{
		{name: "an inline exemption", tool: "edit", input: map[string]any{pathKey: filepath.Join(dir, "a.go"), "old_str": "run()", "new_str": nolintLine}, want: exemptionAsk},
		{name: "a new requirement", tool: "edit", input: map[string]any{pathKey: filepath.Join(dir, goModName), "old_str": "go 1.24\n", "new_str": goModRequire}, want: dependencyAsk},
		{name: "a new requirement in the whole file", tool: "str_replace_editor", input: map[string]any{pathKey: filepath.Join(dir, goModName), "file_text": goMod + "\n" + goModRequire}, want: dependencyAsk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := editAnswer(t, binary, dir, agentCopilot, hookPreTool, map[string]any{toolNameKey: tt.tool, toolInputKey: tt.input, "timestamp": "2026-01-02T03:04:05Z"})
			if got := decisionOf(t, stdout, "permission_decision"); got != decisionAsk {
				t.Fatalf("decision = %q, want %q\nstdout:\n%s", got, decisionAsk, stdout)
			}
			if got := decisionOf(t, stdout, "permission_decision_reason"); got != tt.want {
				t.Fatalf("reason = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestWatHook_cursorWriteIsGuarded checks that the guards read Cursor's Write
// input. Cursor's preToolUse takes an ask answer without enforcing it, so the
// guard only informs there.
func TestWatHook_cursorWriteIsGuarded(t *testing.T) {
	binary, dir := guardedProject(t)
	tests := []struct {
		name  string
		input map[string]any
		want  string
	}{
		{name: "an inline exemption", input: map[string]any{pathKey: filepath.Join(dir, "a.go"), "content": nolintLine}, want: exemptionAsk},
		{name: "a new requirement", input: map[string]any{pathKey: filepath.Join(dir, goModName), "content": goMod + "\n" + goModRequire}, want: dependencyAsk},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := editAnswer(t, binary, dir, agentCursor, "preToolUse", map[string]any{toolNameKey: "Write", toolInputKey: tt.input})
			if got := decisionOf(t, stdout, "permission"); got != decisionAsk {
				t.Fatalf("permission = %q, want %q\nstdout:\n%s", got, decisionAsk, stdout)
			}
			if got := decisionOf(t, stdout, "agent_message"); got != tt.want {
				t.Fatalf("agent_message = %q, want %q", got, tt.want)
			}
		})
	}
}

// guardedProject builds wat and returns it with a project that enables the
// exemptions and dependencies guards for Go, holding a.go and go.mod.
func guardedProject(t *testing.T) (binary, dir string) {
	t.Helper()
	binary = buildWat(t)
	dir = moduleProject(t, map[string]string{moduleExemptions: goExemptions, moduleDependencies: pnpmAndGoDependencies})
	writeTree(t, dir, map[string]string{"a.go": "run()\n", goModName: goMod})
	return binary, dir
}
