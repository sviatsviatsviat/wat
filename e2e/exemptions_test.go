package e2e_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	exemptionsTOML = "exemptions.toml"
	// jsExemptions holds the JavaScript patterns of the README, with the
	// defaults for everything else.
	jsExemptions = "[hooks]\ncite = '(AGENTS.md \"Exemptions\")'\ncode = [\"*.ts\"]\ninline = ['(//|/\\*)\\s*eslint-disable']\n"
	eslintLine   = "// eslint-disable-next-line\nrun();\n"
	weakFiles    = "[checks.size]\nenabled = false\n"
	hookStop     = "Stop"
	eventKey     = "hook_event_name"
	hookPreTool  = "PreToolUse"
	toolNameKey  = "tool_name"
	toolInputKey = "tool_input"
	toolEdit     = "Edit"
	filePathKey  = "file_path"
	oldStringKey = "old_string"
	newStringKey = "new_string"
)

// exemptionsRepo returns a git repository whose main branch holds a
// .wat/exemptions.toml with settings and a TypeScript file, and whose checkout
// is on a branch of its own. The environment keeps git from reading the
// developer's configuration.
func exemptionsRepo(t *testing.T, settings string) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := moduleProject(t, map[string]string{exemptionsTOML: settings})
	writeTree(t, dir, map[string]string{"src/a.ts": "run();\n"})
	gitRepo(t, dir, "init", "--quiet", "-b", "main")
	gitRepo(t, dir, "add", ".")
	gitRepo(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "init")
	gitRepo(t, dir, "switch", "--quiet", "-c", "work")
	return dir
}

// claudePayload returns the JSON of a Claude hook event in dir with the fields.
func claudePayload(t *testing.T, dir string, fields map[string]any) string {
	t.Helper()
	fields["session_id"] = "s1"
	fields["cwd"] = dir
	raw, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// preToolStdout runs the PreToolUse hook of the built wat in dir with the
// Claude tool call, requires a clean exit, and returns what it printed.
func preToolStdout(t *testing.T, binary, dir, tool string, input map[string]any) string {
	t.Helper()
	payload := claudePayload(t, dir, map[string]any{
		eventKey:      hookPreTool,
		toolNameKey:   tool,
		toolInputKey:  input,
		"tool_use_id": "t1",
	})
	stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, hookPreTool)
	if code != 0 || stderr != "" {
		t.Fatalf("%s: exit = %d, stderr = %q, want 0 and empty\nstdout:\n%s", tool, code, stderr, stdout)
	}
	return stdout
}

// permissionOf returns the permission decision and reason in the stdout of a
// PreToolUse hook.
func permissionOf(t *testing.T, stdout string) (decision, reason string) {
	t.Helper()
	var out struct {
		Output struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("stdout = %q: %v", stdout, err)
	}
	return out.Output.Decision, out.Output.Reason
}

func TestWatHook_exemptionsAsksBeforeAnInlineExemption(t *testing.T) {
	binary := buildWat(t)
	dir := exemptionsRepo(t, jsExemptions)
	file := filepath.Join(dir, "src", "a.ts")

	stdout := preToolStdout(t, binary, dir, toolEdit, map[string]any{filePathKey: file, oldStringKey: "run();", newStringKey: eslintLine})
	decision, reason := permissionOf(t, stdout)
	want := "Exemption guard: an inline check exemption in src/a.ts. Suppressing or weakening a check needs the user's consent. (AGENTS.md \"Exemptions\")"
	if decision != "ask" || reason != want {
		t.Fatalf("decision = %q, reason = %q, want an ask with %q", decision, reason, want)
	}

	if stdout := preToolStdout(t, binary, dir, toolEdit, map[string]any{filePathKey: file, oldStringKey: "run();", newStringKey: "other();"}); stdout != "" {
		t.Fatalf("a harmless edit: stdout = %q, want a silent success", stdout)
	}
}

func TestWatHook_exemptionsStopBlocksOnce(t *testing.T) {
	binary := buildWat(t)
	dir := exemptionsRepo(t, jsExemptions)
	writeTree(t, dir, map[string]string{
		"src/b.ts":        eslintLine,
		".wat/files.toml": weakFiles,
	})
	stop := func(active bool) (string, string, int) {
		payload := claudePayload(t, dir, map[string]any{eventKey: hookStop, "stop_hook_active": active})
		return runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, hookStop)
	}

	stdout, stderr, code := stop(false)
	if code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stderr = %q\nstdout:\n%s", code, stderr, stdout)
	}
	var out struct {
		Decision string `json:"decision"`
		Reason   string `json:"reason"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("stdout = %q: %v", stdout, err)
	}
	wantLines := []string{
		"Exemption check: since main, this branch has changes that need the user's consent:",
		"- a weakening value in .wat/files.toml: enabled = false",
		"- an inline check exemption in src/b.ts",
	}
	if out.Decision != "block" || !strings.HasPrefix(out.Reason, strings.Join(wantLines, "\n")+"\n") || !strings.HasSuffix(out.Reason, `(AGENTS.md "Exemptions")`) {
		t.Fatalf("decision = %q, reason = %q, want a block listing %q", out.Decision, out.Reason, wantLines)
	}

	if stdout, stderr, code = stop(false); code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("second stop: exit = %d, stdout = %q, stderr = %q, want a silent success", code, stdout, stderr)
	}

	writeTree(t, dir, map[string]string{"src/c.ts": eslintLine})
	if stdout, stderr, code = stop(true); code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("stop with stop_hook_active: exit = %d, stdout = %q, stderr = %q, want a silent success", code, stdout, stderr)
	}
}

func TestWatHook_exemptionsStopNeedsTheBase(t *testing.T) {
	binary := buildWat(t)
	dir := exemptionsRepo(t, "[hooks]\nbase = \"nosuch\"\n")
	payload := claudePayload(t, dir, map[string]any{eventKey: hookStop})

	stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, hookStop)
	if code != 1 || stdout != "" || !strings.Contains(stderr, `the branch "nosuch", which does not exist`) {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit 1 naming the missing base", code, stdout, stderr)
	}
}
