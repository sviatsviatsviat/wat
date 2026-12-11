package e2e_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	// jsExemptions holds the JavaScript patterns of the README, with the
	// defaults for everything else.
	jsExemptions = `{"hooks": {"cite": "(AGENTS.md \"Exemptions\")", "code": ["*.ts"], "inline": ["(//|/\\*)\\s*eslint-disable"]}}`
	eslintLine   = "// eslint-disable-next-line\nrun();\n"
	// filesSizeOn and filesSizeOff are the files module with its size check on
	// and off, on lines of their own so that the switch is one changed line.
	filesSizeOn   = "{\n\"size\": {\n\"enabled\": true\n}\n}"
	filesSizeOff  = "{\n\"size\": {\n\"enabled\": false\n}\n}"
	watConfigFile = ".wat.json"
	hookStop      = "Stop"
	toolEdit      = "Edit"
	filePathKey   = "file_path"
	toolNameKey   = "tool_name"
	newStringKey  = "new_string"
	oldStringKey  = "old_string"
	toolInputKey  = "tool_input"
	eventKey      = "hook_event_name"
	hookPreTool   = "PreToolUse"
	decisionAsk   = "ask"
	// stopActiveKey and decisionBlock are the Stop payload field and the
	// decision of the block that answers it.
	stopActiveKey = "stop_hook_active"
	decisionBlock = "block"
)

// exemptionsRepo returns a branchRepo for the exemptions module with a
// TypeScript file.
func exemptionsRepo(t *testing.T, settings string) string {
	t.Helper()
	return branchRepo(t, map[string]string{moduleExemptions: settings, moduleFiles: filesSizeOn}, map[string]string{"src/a.ts": "run();\n"})
}

// branchRepo returns a git repository whose main branch holds the project of
// moduleProject(modules) and the files, and whose checkout is on a branch of
// its own. The environment keeps git from reading the developer's
// configuration.
func branchRepo(t *testing.T, modules, files map[string]string) string {
	t.Helper()
	t.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	dir := moduleProject(t, modules)
	writeTree(t, dir, files)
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

// claudeHook runs the Claude hook for event in dir with the payload fields and
// returns its output and exit code.
func claudeHook(t *testing.T, binary, dir, event string, fields map[string]any) (stdout, stderr string, code int) {
	t.Helper()
	fields[eventKey] = event
	payload := claudePayload(t, dir, fields)
	return runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, event)
}

// permissionOf returns the decision and reason of the PreToolUse answer in
// stdout, and fails the test unless the hook exited 0 with an empty stderr.
func permissionOf(t *testing.T, stdout, stderr string, code int) (decision, reason string) {
	t.Helper()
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
	return out.Output.Decision, out.Output.Reason
}

// blockOf returns the decision and reason of the Stop answer in stdout, and
// fails the test unless the hook exited 0 with an empty stderr.
func blockOf(t *testing.T, stdout, stderr string, code int) (decision, reason string) {
	t.Helper()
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
	return out.Decision, out.Reason
}

// silent fails the test unless the hook succeeded without output.
func silent(t *testing.T, what, stdout, stderr string, code int) {
	t.Helper()
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("%s: exit = %d, stdout = %q, stderr = %q, want a silent success", what, code, stdout, stderr)
	}
}

func TestWatHook_exemptionsAsksBeforeAnInlineExemption(t *testing.T) {
	binary := buildWat(t)
	dir := exemptionsRepo(t, jsExemptions)

	stdout, stderr, code := claudeHook(t, binary, dir, hookPreTool, map[string]any{
		toolNameKey:   toolEdit,
		toolInputKey:  map[string]any{filePathKey: filepath.Join(dir, "src", "a.ts"), oldStringKey: "run();", newStringKey: eslintLine},
		"tool_use_id": "t1",
	})
	decision, reason := permissionOf(t, stdout, stderr, code)
	want := "Exemption guard: an inline check exemption in src/a.ts. Suppressing or weakening a check needs the user's consent. (AGENTS.md \"Exemptions\")"
	if decision != decisionAsk || reason != want {
		t.Fatalf("decision = %q, reason = %q, want an ask with %q", decision, reason, want)
	}

	stdout, stderr, code = claudeHook(t, binary, dir, hookPreTool, map[string]any{
		toolNameKey:  toolEdit,
		toolInputKey: map[string]any{filePathKey: filepath.Join(dir, "src", "a.ts"), oldStringKey: "run();", newStringKey: "other();"},
	})
	silent(t, "a harmless edit", stdout, stderr, code)
}

func TestWatHook_exemptionsStopBlocksOnce(t *testing.T) {
	binary := buildWat(t)
	dir := exemptionsRepo(t, jsExemptions)
	writeTree(t, dir, map[string]string{
		"src/b.ts":    eslintLine,
		watConfigFile: watConfig(t, map[string]string{moduleExemptions: jsExemptions, moduleFiles: filesSizeOff}),
	})
	stop := func(active bool) (string, string, int) {
		return claudeHook(t, binary, dir, hookStop, map[string]any{stopActiveKey: active})
	}

	stdout, stderr, code := stop(false)
	decision, reason := blockOf(t, stdout, stderr, code)
	wantLines := []string{
		"Exemption check: since main, this branch has changes that need the user's consent:",
		`- a weakening value in .wat.json: "enabled": false`,
		"- an inline check exemption in src/b.ts",
	}
	if decision != decisionBlock || !strings.HasPrefix(reason, strings.Join(wantLines, "\n")+"\n") || !strings.HasSuffix(reason, `(AGENTS.md "Exemptions")`) {
		t.Fatalf("decision = %q, reason = %q, want a block listing %q", decision, reason, wantLines)
	}

	stdout, stderr, code = stop(false)
	silent(t, "second stop", stdout, stderr, code)

	writeTree(t, dir, map[string]string{"src/c.ts": eslintLine})
	stdout, stderr, code = stop(true)
	silent(t, "stop with stop_hook_active", stdout, stderr, code)
}

func TestWatHook_exemptionsStopNeedsTheBase(t *testing.T) {
	binary := buildWat(t)
	dir := exemptionsRepo(t, `{"hooks": {"base": "nosuch"}}`)
	payload := claudePayload(t, dir, map[string]any{eventKey: hookStop})

	stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, hookStop)
	if code != 1 || stdout != "" || !strings.Contains(stderr, `the branch "nosuch", which does not exist`) {
		t.Fatalf("exit = %d, stdout = %q, stderr = %q, want exit 1 naming the missing base", code, stdout, stderr)
	}
}
