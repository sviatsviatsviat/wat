package e2e_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const (
	jsGuard       = `{"hooks": {"cite": "(AGENTS.md \"Exemptions\")", "code": ["*.ts"], "inline": ["(//|/\\*)\\s*eslint-disable"]}}`
	eslintLine    = "// eslint-disable-next-line\nrun();\n"
	filesSizeOn   = "{\n\"size\": {\n\"enabled\": true\n}\n}"
	filesSizeOff  = "{\n\"size\": {\n\"enabled\": false\n}\n}"
	watConfigFile = ".wat.json"
	srcB          = "src/b.ts"
	hookStop      = "Stop"
	toolEdit      = "Edit"
	filePathKey   = "file_path"
	contentKey    = "content"
	toolNameKey   = "tool_name"
	newStringKey  = "new_string"
	oldStringKey  = "old_string"
	toolInputKey  = "tool_input"
	eventKey      = "hook_event_name"
	hookPreTool   = "PreToolUse"
	hookPostTool  = "PostToolUse"
	decisionAsk   = "ask"
	stopActiveKey = "stop_hook_active"
	decisionBlock = "block"
	toolBash      = "Bash"
	commandKey    = "command"
	gitignoreFile = ".gitignore"
	binLine       = "bin\n"
)

func guardRepo(t *testing.T, settings string) string {
	t.Helper()
	return branchRepo(t, map[string]string{moduleGuard: settings, moduleFiles: filesSizeOn}, map[string]string{"src/a.ts": "run();\n"})
}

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

func claudeHook(t *testing.T, binary, dir, event string, fields map[string]any) (stdout, stderr string, code int) {
	t.Helper()
	fields[eventKey] = event
	payload := claudePayload(t, dir, fields)
	return runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, event)
}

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

func silent(t *testing.T, what, stdout, stderr string, code int) {
	t.Helper()
	if code != 0 || stdout != "" || stderr != "" {
		t.Fatalf("%s: exit = %d, stdout = %q, stderr = %q, want a silent success", what, code, stdout, stderr)
	}
}

func TestWatHook_guardAsksBeforeAnInlineExemption(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, jsGuard)

	stdout, stderr, code := claudeHook(t, binary, dir, hookPreTool, map[string]any{
		toolNameKey:   toolEdit,
		toolInputKey:  map[string]any{filePathKey: filepath.Join(dir, "src", "a.ts"), oldStringKey: "run();", newStringKey: eslintLine},
		"tool_use_id": "t1",
	})
	decision, reason := permissionOf(t, stdout, stderr, code)
	want := "Guard: an inline check exemption in src/a.ts. Suppressing or weakening a check needs the user's consent. (AGENTS.md \"Exemptions\")"
	if decision != decisionAsk || reason != want {
		t.Fatalf("decision = %q, reason = %q, want an ask with %q", decision, reason, want)
	}

	stdout, stderr, code = claudeHook(t, binary, dir, hookPreTool, map[string]any{
		toolNameKey:  toolEdit,
		toolInputKey: map[string]any{filePathKey: filepath.Join(dir, "src", "a.ts"), oldStringKey: "run();", newStringKey: "other();"},
	})
	silent(t, "a harmless edit", stdout, stderr, code)
}

func TestWatHook_guardStopBlocksOnce(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, jsGuard)
	writeTree(t, dir, map[string]string{
		srcB:          eslintLine,
		watConfigFile: watConfig(t, map[string]string{moduleGuard: jsGuard, moduleFiles: filesSizeOff}),
	})
	stop := func(active bool) (string, string, int) {
		return claudeHook(t, binary, dir, hookStop, map[string]any{stopActiveKey: active})
	}

	stdout, stderr, code := stop(false)
	decision, reason := blockOf(t, stdout, stderr, code)
	wantLines := []string{
		"Guard check: the work tree has uncommitted changes that need the user's consent:",
		`- a weakening value in .wat.json: "enabled": false`,
		"- an inline check exemption in " + srcB,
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

func TestWatHook_guardBlockASubagentStop(t *testing.T) {
	const blocked = `"decision":"block"`
	binary := buildWat(t)
	tests := []struct {
		name, agent, event, payload, want string
	}{
		{
			name: "claude subagent", agent: agentClaude, event: "SubagentStop", want: blocked,
			payload: `{"hook_event_name":"SubagentStop","session_id":"s1","agent_id":"a1","agent_type":"Explore"}`,
		},
		{
			name: "copilot subagent", agent: agentCopilot, event: "SubagentStop", want: blocked,
			payload: `{"hook_event_name":"SubagentStop","session_id":"s1","timestamp":"2026-01-01T00:00:00Z","agent_name":"task","stop_reason":"end_turn"}`,
		},
		{
			name: "copilot stop of a subagent", agent: agentCopilot, event: hookStop, want: blocked,
			payload: `{"hook_event_name":"Stop","session_id":"s1","timestamp":"2026-01-01T00:00:00Z","agent_name":"task","stop_reason":"end_turn"}`,
		},
		{
			name: "cursor subagent", agent: agentCursor, event: "subagentStop", want: `"followup_message":`,
			payload: `{"hook_event_name":"subagentStop","conversation_id":"c1","status":"completed","subagent_type":"explore"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := guardRepo(t, jsGuard)
			writeTree(t, dir, map[string]string{srcB: eslintLine})

			stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(tt.payload), cmdHook, flagAgent, tt.agent, flagEvent, tt.event)

			if code != 0 || stderr != "" || !strings.Contains(stdout, tt.want) || !strings.Contains(stdout, "src/b.ts") {
				t.Fatalf("exit = %d, stderr = %q, stdout = %q, want %s listing src/b.ts", code, stderr, stdout, tt.want)
			}
		})
	}
}

func TestWatHook_guardStopJudgesTheWorkTreeAgainstHead(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, jsGuard)
	writeTree(t, dir, map[string]string{srcB: eslintLine})
	gitRepo(t, dir, "add", ".")
	gitRepo(t, dir, "-c", "user.name=t", "-c", "user.email=t@t", "commit", "--quiet", "-m", "exemption")

	stdout, stderr, code := claudeHook(t, binary, dir, hookStop, map[string]any{stopActiveKey: false})
	silent(t, "stop after the commit", stdout, stderr, code)
}

func TestWatHook_guardStopReportsAChangedProtectedFileAgain(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, `{"hooks": {"protectedFiles": ["`+gitignoreFile+`"]}}`)
	stop := func() (string, string, int) {
		return claudeHook(t, binary, dir, hookStop, map[string]any{stopActiveKey: false})
	}
	const want = "- a change to .gitignore, a protected file"

	writeTree(t, dir, map[string]string{gitignoreFile: "bin\n"})
	stdout, stderr, code := stop()
	if _, reason := blockOf(t, stdout, stderr, code); !strings.Contains(reason, want) {
		t.Fatalf("reason = %q, want it to contain %q", reason, want)
	}
	stdout, stderr, code = stop()
	silent(t, "stop of the same content", stdout, stderr, code)

	writeTree(t, dir, map[string]string{gitignoreFile: "bin\nobj\n"})
	stdout, stderr, code = stop()
	if _, reason := blockOf(t, stdout, stderr, code); !strings.Contains(reason, want) {
		t.Fatalf("reason = %q, want it to contain %q again for the new content", reason, want)
	}
}

func TestWatHook_guardAsksBeforeACommit(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, jsGuard)
	bash := func(command string) (string, string, int) {
		return claudeHook(t, binary, dir, hookPreTool, map[string]any{toolNameKey: toolBash, toolInputKey: map[string]any{commandKey: command}})
	}

	stdout, stderr, code := bash("git commit -m x")
	silent(t, "a commit of a clean tree", stdout, stderr, code)

	writeTree(t, dir, map[string]string{srcB: eslintLine})
	want := "Guard: committing changes that need the user's consent: an inline check exemption in src/b.ts. (AGENTS.md \"Exemptions\")"
	for _, attempt := range []string{"first", "retried"} {
		stdout, stderr, code = bash("git add . && git commit -m x")
		if decision, reason := permissionOf(t, stdout, stderr, code); decision != decisionAsk || reason != want {
			t.Fatalf("%s commit: decision = %q, reason = %q, want an ask with %q", attempt, decision, reason, want)
		}
	}

	stdout, stderr, code = bash("git status")
	silent(t, "another command", stdout, stderr, code)
}

func TestWatHook_stopScansTheWorktreeOfTheCwd(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, jsGuard)
	worktree := filepath.Join(t.TempDir(), "linked")
	gitRepo(t, dir, "worktree", "add", "--quiet", "-b", "other", worktree)
	writeTree(t, worktree, map[string]string{srcB: eslintLine})

	// The installed command starts wat in the main checkout, as a worktree's
	// CLAUDE_PROJECT_DIR does, while the payload's cwd is the worktree.
	payload := claudePayload(t, filepath.Join(worktree, "src"), map[string]any{eventKey: hookStop})
	stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, hookStop)

	decision, reason := blockOf(t, stdout, stderr, code)
	if decision != decisionBlock || !strings.Contains(reason, "- an inline check exemption in "+srcB) {
		t.Fatalf("decision = %q, reason = %q, want a block for src/b.ts of the worktree", decision, reason)
	}
}

func TestWatHook_preToolJudgesAFileAgainstTheWorkTreeThatHoldsIt(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, `{"hooks": {"protectedFiles": ["`+gitignoreFile+`"]}}`)
	writeTree(t, dir, map[string]string{gitignoreFile: "bin\n"})
	worktree := filepath.Join(t.TempDir(), "linked")
	gitRepo(t, dir, "worktree", "add", "--quiet", "-b", "other", worktree)

	// The agent works in the worktree and edits a file of the main checkout.
	payload := claudePayload(t, worktree, map[string]any{
		eventKey:     hookPreTool,
		toolNameKey:  toolEdit,
		toolInputKey: map[string]any{filePathKey: filepath.Join(dir, gitignoreFile), oldStringKey: "bin", newStringKey: "obj"},
	})
	stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(payload), cmdHook, flagAgent, agentClaude, flagEvent, hookPreTool)

	decision, reason := permissionOf(t, stdout, stderr, code)
	if decision != decisionAsk || !strings.Contains(reason, "a change to .gitignore, a protected file") {
		t.Fatalf("decision = %q, reason = %q, want an ask for .gitignore of the main checkout", decision, reason)
	}
}

func TestWatHook_guardReportsAfterABashCommandThatChangedAProtectedFile(t *testing.T) {
	binary := buildWat(t)
	dir := guardRepo(t, `{"hooks": {"protectedFiles": ["`+gitignoreFile+`"]}}`)
	postTool := func(tool string) (string, string, int) {
		return claudeHook(t, binary, dir, hookPostTool, map[string]any{toolNameKey: tool, toolInputKey: map[string]any{commandKey: "echo bin >> .gitignore"}})
	}
	const listed = "- a change to .gitignore, a protected file\n"

	stdout, stderr, code := postTool(toolBash)
	silent(t, "a command that changed nothing", stdout, stderr, code)

	writeTree(t, dir, map[string]string{gitignoreFile: binLine})
	stdout, stderr, code = postTool("Read")
	silent(t, "a tool that is not a shell", stdout, stderr, code)

	stdout, stderr, code = postTool(toolBash)
	var out struct {
		Output struct {
			Name    string `json:"hookEventName"`
			Context string `json:"additionalContext"`
		} `json:"hookSpecificOutput"`
	}
	if err := json.Unmarshal([]byte(stdout), &out); err != nil || code != 0 || stderr != "" {
		t.Fatalf("exit = %d, stderr = %q, stdout = %q: %v", code, stderr, stdout, err)
	}
	if out.Output.Name != hookPostTool || !strings.Contains(out.Output.Context, listed) {
		t.Fatalf("output = %+v, want a message that lists .gitignore", out.Output)
	}

	stdout, stderr, code = postTool(toolBash)
	silent(t, "the same content again", stdout, stderr, code)

	// The PostTool message blocks nothing, so Stop still asks for the report.
	stdout, stderr, code = claudeHook(t, binary, dir, hookStop, map[string]any{stopActiveKey: false})
	if _, reason := blockOf(t, stdout, stderr, code); !strings.Contains(reason, listed) {
		t.Fatalf("stop reason = %q, want it to list .gitignore", reason)
	}
}

func TestWatHook_guardPostToolAnswersEveryAgent(t *testing.T) {
	binary := buildWat(t)
	tests := []struct {
		name, agent, event, payload, field string
	}{
		{
			name: agentCopilot, agent: agentCopilot, event: hookPostTool, field: "additionalContext",
			payload: `{"hook_event_name":"PostToolUse","session_id":"s1","timestamp":"2026-01-01T00:00:00Z","tool_name":"bash","tool_input":{"command":"ls"}}`,
		},
		{
			name: agentCursor, agent: agentCursor, event: "postToolUse", field: "additional_context",
			payload: `{"hook_event_name":"postToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := guardRepo(t, `{"hooks": {"protectedFiles": ["`+gitignoreFile+`"]}}`)
			writeTree(t, dir, map[string]string{gitignoreFile: binLine})

			stdout, stderr, code := runWatWithStdin(t, binary, dir, strings.NewReader(tt.payload), cmdHook, flagAgent, tt.agent, flagEvent, tt.event)

			var out map[string]string
			if err := json.Unmarshal([]byte(stdout), &out); err != nil || code != 0 || stderr != "" || !strings.Contains(out[tt.field], "a change to .gitignore, a protected file") {
				t.Fatalf("exit = %d, stderr = %q, stdout = %q, want %s listing .gitignore: %v", code, stderr, stdout, tt.field, err)
			}
		})
	}
}
