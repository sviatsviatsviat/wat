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

func TestWatHook_exemptionsAsksBeforeAnInlineExemption(t *testing.T) {
	binary := buildWat(t)
	dir := exemptionsRepo(t, jsExemptions)

	payload := claudePayload(t, dir, map[string]any{
		eventKey:      "PreToolUse",
		"tool_name":   "Edit",
		"tool_input":  map[string]any{"file_path": filepath.Join(dir, "src", "a.ts"), "old_string": "run();", "new_string": eslintLine},
		"tool_use_id": "t1",
	})
	stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, "PreToolUse")
	if code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stderr = %q, want 0 and empty\nstdout:\n%s", code, stderr, stdout)
	}
	var out struct {
		Output struct {
			Decision string `json:"permissionDecision"`
			Reason   string `json:"permissionDecisionReason"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil {
		t.Fatalf("stdout = %q: %v", stdout, err)
	}
	want := "Exemption guard: an inline check exemption in src/a.ts. Suppressing or weakening a check needs the user's consent. (AGENTS.md \"Exemptions\")"
	if out.Output.Decision != "ask" || out.Output.Reason != want {
		t.Fatalf("decision = %q, reason = %q, want an ask with %q", out.Output.Decision, out.Output.Reason, want)
	}

	harmless := claudePayload(t, dir, map[string]any{
		eventKey:     "PreToolUse",
		"tool_name":  "Edit",
		"tool_input": map[string]any{"file_path": filepath.Join(dir, "src", "a.ts"), "old_string": "run();", "new_string": "other();"},
	})
	stdout, stderr, code = runWatWithStdin(t, binary, dir, strings.NewReader(harmless), cmdHook, flagAgent, agentClaude, flagEvent, "PreToolUse")
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("a harmless edit: exit = %d, stdout = %q, stderr = %q, want a silent success", code, stdout, stderr)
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
