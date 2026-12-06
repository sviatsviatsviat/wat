package pretool_test

import (
	"context"
	"testing"

	claudepre "github.com/sviatsviatsviat/wat/internal/agent/claude/hooks/tool/pretooluse"
	copilotpre "github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/pretooluse"
	cursormcp "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforemcpexecution"
	cursorread "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforereadfile"
	cursorshell "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/beforeshellexecution"
	cursorpre "github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/portable/pretool"
)

var cases = []hooktest.Case{
	{Target: claudepre.Target(), Payload: `{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"},"tool_use_id":"t1"}`},
	{Target: copilotpre.Target(), Payload: `{"hook_event_name":"PreToolUse","timestamp":"2026-01-02T03:04:05Z","session_id":"s1","tool_name":"bash","tool_input":{"command":"ls"}}`},
	{Target: cursorpre.Target(), Payload: `{"hook_event_name":"preToolUse","conversation_id":"c1","tool_name":"Shell","tool_input":{"command":"ls"},"tool_use_id":"t1"}`},
	{Target: cursorshell.Target(), Payload: `{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"ls"}`},
	{Target: cursormcp.Target(), Payload: `{"hook_event_name":"beforeMCPExecution","conversation_id":"c1","tool_name":"mcp_tool","tool_input":{"a":1}}`},
	{Target: cursorread.Target(), Payload: `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"/w/a.go","content":"x"}`},
}

func hookReturning(res *pretool.Result) module.Hook {
	return newHook(func(context.Context, module.Env, pretool.Event) (*pretool.Result, error) {
		return res, nil
	})
}

func TestHook_Targets(t *testing.T) {
	hooktest.RequireTargets(t, newHook(nil), "claude/PreToolUse", "copilot/PreToolUse", "cursor/preToolUse", "cursor/beforeShellExecution", "cursor/beforeMCPExecution", "cursor/beforeReadFile")
}

func TestHook_Contract(t *testing.T) {
	hooktest.CheckContract(t, cases, hooktest.ObserveResult(newHook), func(e pretool.Event) hooktest.Observed {
		return hooktest.Observed{Agent: e.Agent, Name: e.Name}
	})
}

func TestHook_InvokeResults(t *testing.T) {
	input := map[string]any{"command": "ls -la"}
	results := []hooktest.ResultCase[*pretool.Result]{
		{Name: "allow", Result: pretool.Allow()},
		{Name: "deny", Result: pretool.Deny("no")},
		{Name: "ask", Result: pretool.Ask("sure?")},
		{Name: "allow with updated input", Result: pretool.Allow().WithUpdatedInput(input)},
		{Name: "deny with updated input", Result: pretool.Deny("no").WithUpdatedInput(input)},
		{Name: "ask with updated input", Result: pretool.Ask("sure?").WithUpdatedInput(input)},
	}
	// The response each result produces for each case, by "result/agent/event".
	wantResponses := map[string]hooktest.Response{
		"allow/claude/PreToolUse":                              {Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}`},
		"allow/copilot/PreToolUse":                             {Stdout: `{"permission_decision":"allow"}`},
		"allow/cursor/preToolUse":                              {Stdout: `{"permission":"allow"}`},
		"allow/cursor/beforeShellExecution":                    {Stdout: `{"permission":"allow"}`},
		"allow/cursor/beforeMCPExecution":                      {Stdout: `{"permission":"allow"}`},
		"allow/cursor/beforeReadFile":                          {Stdout: `{"permission":"allow"}`},
		"deny/claude/PreToolUse":                               {Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"no"}}`},
		"deny/copilot/PreToolUse":                              {Stdout: `{"permission_decision":"deny","permission_decision_reason":"no"}`},
		"deny/cursor/preToolUse":                               {Stdout: `{"agent_message":"no","permission":"deny"}`, Exit: 2},
		"deny/cursor/beforeShellExecution":                     {Stdout: `{"agent_message":"no","permission":"deny"}`, Exit: 2},
		"deny/cursor/beforeMCPExecution":                       {Stdout: `{"agent_message":"no","permission":"deny"}`, Exit: 2},
		"deny/cursor/beforeReadFile":                           {Stdout: `{"permission":"deny","user_message":"no"}`},
		"ask/claude/PreToolUse":                                {Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`},
		"ask/copilot/PreToolUse":                               {Stdout: `{"permission_decision":"ask","permission_decision_reason":"sure?"}`},
		"ask/cursor/preToolUse":                                {Stdout: `{"agent_message":"sure?","permission":"ask"}`},
		"ask/cursor/beforeShellExecution":                      {Stdout: `{"agent_message":"sure?","permission":"ask"}`},
		"ask/cursor/beforeMCPExecution":                        {Stdout: `{"agent_message":"sure?","permission":"ask"}`},
		"ask/cursor/beforeReadFile":                            {Stdout: `{"permission":"deny","user_message":"sure?"}`},
		"allow with updated input/claude/PreToolUse":           {Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow","updatedInput":{"command":"ls -la"}}}`},
		"allow with updated input/copilot/PreToolUse":          {Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"allow"}`},
		"allow with updated input/cursor/preToolUse":           {Stdout: `{"permission":"allow","updated_input":{"command":"ls -la"}}`},
		"allow with updated input/cursor/beforeShellExecution": {Stdout: `{"permission":"allow","updated_input":{"command":"ls -la"}}`},
		"allow with updated input/cursor/beforeMCPExecution":   {Stdout: `{"permission":"allow","updated_input":{"command":"ls -la"}}`},
		"allow with updated input/cursor/beforeReadFile":       {Stdout: `{"permission":"allow","updated_input":{"command":"ls -la"}}`},
		"deny with updated input/claude/PreToolUse":            {Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"no","updatedInput":{"command":"ls -la"}}}`},
		"deny with updated input/copilot/PreToolUse":           {Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"deny","permission_decision_reason":"no"}`},
		"deny with updated input/cursor/preToolUse":            {Stdout: `{"agent_message":"no","permission":"deny","updated_input":{"command":"ls -la"}}`, Exit: 2},
		"deny with updated input/cursor/beforeShellExecution":  {Stdout: `{"agent_message":"no","permission":"deny","updated_input":{"command":"ls -la"}}`, Exit: 2},
		"deny with updated input/cursor/beforeMCPExecution":    {Stdout: `{"agent_message":"no","permission":"deny","updated_input":{"command":"ls -la"}}`, Exit: 2},
		"deny with updated input/cursor/beforeReadFile":        {Stdout: `{"permission":"deny","user_message":"no"}`},
		"ask with updated input/claude/PreToolUse":             {Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?","updatedInput":{"command":"ls -la"}}}`},
		"ask with updated input/copilot/PreToolUse":            {Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"ask","permission_decision_reason":"sure?"}`},
		"ask with updated input/cursor/preToolUse":             {Stdout: `{"agent_message":"sure?","permission":"ask","updated_input":{"command":"ls -la"}}`},
		"ask with updated input/cursor/beforeShellExecution":   {Stdout: `{"agent_message":"sure?","permission":"ask","updated_input":{"command":"ls -la"}}`},
		"ask with updated input/cursor/beforeMCPExecution":     {Stdout: `{"agent_message":"sure?","permission":"ask","updated_input":{"command":"ls -la"}}`},
		"ask with updated input/cursor/beforeReadFile":         {Stdout: `{"permission":"deny","user_message":"sure?"}`},
	}
	hooktest.CheckResults(t, cases, results, hookReturning, wantResponses)
}

func TestHook_InvokeOutput(t *testing.T) {
	input := map[string]any{"command": "ls -la"}
	deny := pretool.Deny("no").WithUpdatedInput(input)
	ask := pretool.Ask("sure?")
	tests := []hooktest.OutputCase[*pretool.Result]{
		{Name: "claude deny with updated input", Result: deny, Case: cases[0], Want: hooktest.Response{Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"no","updatedInput":{"command":"ls -la"}}}`}},
		{Name: "copilot deny with updated input", Result: deny, Case: cases[1], Want: hooktest.Response{Stdout: `{"modified_args":{"command":"ls -la"},"permission_decision":"deny","permission_decision_reason":"no"}`}},
		{Name: "cursor preToolUse deny with updated input", Result: deny, Case: cases[2], Want: hooktest.Response{Stdout: `{"agent_message":"no","permission":"deny","updated_input":{"command":"ls -la"}}`, Exit: 2}},
		{Name: "cursor preToolUse ask is encoded though not enforced", Result: ask, Case: cases[2], Want: hooktest.Response{Stdout: `{"agent_message":"sure?","permission":"ask"}`}},
		{Name: "cursor beforeShellExecution ask", Result: ask, Case: cases[3], Want: hooktest.Response{Stdout: `{"agent_message":"sure?","permission":"ask"}`}},
		{Name: "cursor beforeReadFile deny drops updated input", Result: deny, Case: cases[5], Want: hooktest.Response{Stdout: `{"permission":"deny","user_message":"no"}`}},
		{Name: "cursor beforeReadFile ask is a denial", Result: ask, Case: cases[5], Want: hooktest.Response{Stdout: `{"permission":"deny","user_message":"sure?"}`}},
		{Name: "claude allow", Result: pretool.Allow(), Case: cases[0], Want: hooktest.Response{Stdout: `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}`}},
	}
	hooktest.CheckOutputs(t, tests, hookReturning)
}

func TestHook_InvalidDecision(t *testing.T) {
	for _, res := range []*pretool.Result{{}, {Decision: "maybe"}, {UpdatedInput: map[string]any{"a": 1}}} {
		for _, c := range cases {
			out, err := hookReturning(res).Invoke(context.Background(), nil, c.Target, hooktest.Decode(t, c))
			if err == nil || out != nil {
				t.Fatalf("%s %+v: Invoke = (%v, %v), want an error", c.Name(), res, out, err)
			}
		}
	}
}

func TestResult_WithUpdatedInputDoesNotMutate(t *testing.T) {
	base := pretool.Deny("no")
	input := map[string]any{"a": 1}
	got := base.WithUpdatedInput(input)
	if base.UpdatedInput != nil {
		t.Fatalf("receiver mutated: %+v", base)
	}
	if got == base || got.Decision != pretool.DecisionDeny || got.Reason != "no" || got.UpdatedInput["a"] != 1 {
		t.Fatalf("copy = %+v", got)
	}
	if len(input) != 1 {
		t.Fatalf("input mutated: %v", input)
	}
}

// newHook is the hook of the portable event as wat resolves it with the manifest
// of every agent.
func newHook(run pretool.Run) module.Hook {
	return hooktest.Resolve(pretool.Hook{Run: run})
}
