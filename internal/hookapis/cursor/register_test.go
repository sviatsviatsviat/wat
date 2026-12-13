package cursor

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const onShell = "beforeShellExecution"

const shellPayload = `{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"ls"}`

const onStop = "stop"

const stopPayload = `{"hook_event_name":"stop","conversation_id":"c1","status":"completed","loop_count":0}`

func ask(message string) common.Hook {
	return beforeshellexecution.Hook{Run: func(context.Context, common.Env, beforeshellexecution.Event) (*beforeshellexecution.Output, error) {
		return event.AskPermission(message), nil
	}}
}

var deny = beforeshellexecution.Hook{Run: func(context.Context, common.Env, beforeshellexecution.Event) (*beforeshellexecution.Output, error) {
	return event.DenyPermissionUserMessage("no"), nil
}}

var broken = beforeshellexecution.Hook{Run: func(context.Context, common.Env, beforeshellexecution.Event) (*beforeshellexecution.Output, error) {
	return nil, errors.New("boom")
}}

var otherEventResponse = common.ResultHook[beforeshellexecution.Event, common.Output]{Run: func(context.Context, common.Env, beforeshellexecution.Event) (common.Output, error) {
	return stopevent.FollowUp("x"), nil
}}

func followUp(text func(common.Env) string) common.Hook {
	return common.ResultHook[stopevent.Event, *stopevent.Output]{Run: func(_ context.Context, env common.Env, _ stopevent.Event) (*stopevent.Output, error) {
		return stopevent.FollowUp(text(env)), nil
	}}
}

func say(text string) common.Hook {
	return followUp(func(common.Env) string { return text })
}

type runnerCase struct {
	name, event, payload string
	hooks                []common.Hook
	failClosed           bool
	code                 int
	stdout, stderr       string
}

func checkRunner(t *testing.T, tests []runnerCase) {
	t.Helper()
	var r common.Registry
	Register(&r)
	runner, ok := r.Runner("cursor")
	if !ok {
		t.Fatal("Register added no cursor runner")
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			stdin := strings.NewReader(tt.payload)
			code := runner.Run(context.Background(), common.HookCall{
				Root: "/repo", Hooks: tt.hooks, Event: tt.event, FailClosed: tt.failClosed,
				Stdin: stdin, Stdout: &stdout, Stderr: &stderr,
			})
			if code != tt.code || stdout.String() != tt.stdout || !strings.HasPrefix(stderr.String(), tt.stderr) || (tt.stderr == "") != (stderr.Len() == 0) {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, stdout.String(), stderr.String())
			}
			if stdin.Len() != 0 {
				t.Fatalf("stdin left %d bytes unread", stdin.Len())
			}
		})
	}
}

func TestRegister_runnerResponses(t *testing.T) {
	checkRunner(t, []runnerCase{
		{
			name: "responses are merged in hook order", event: onShell, payload: shellPayload,
			hooks:  []common.Hook{ask("first"), ask("second")},
			stdout: `{"agent_message":"first\n\nsecond","permission":"ask"}`,
		},
		{
			name: "a denial skips the later hooks", event: onShell, payload: shellPayload,
			hooks:  []common.Hook{deny, broken},
			stdout: `{"permission":"deny","user_message":"no"}`,
		},
		{
			name: "only the hooks of the event run", event: onShell, payload: shellPayload,
			hooks:  []common.Hook{say("unused"), common.Group{say("unused"), ask("asked")}},
			stdout: `{"agent_message":"asked","permission":"ask"}`,
		},
		{
			name: "fail-closed keeps the code of a successful run", event: onShell, payload: shellPayload, failClosed: true,
			hooks:  []common.Hook{ask("asked")},
			stdout: `{"agent_message":"asked","permission":"ask"}`,
		},
		{
			name: "hooks get the repository", event: onStop, payload: stopPayload,
			hooks:  []common.Hook{followUp(common.Env.Root)},
			stdout: `{"followup_message":"/repo"}`,
		},
		{
			name: "an empty response writes nothing", event: onStop, payload: stopPayload,
			hooks: []common.Hook{say("")},
		},
		{
			name: "an empty response is not merged", event: onStop, payload: stopPayload,
			hooks:  []common.Hook{say(""), say("go on")},
			stdout: `{"followup_message":"go on"}`,
		},
	})
}

func TestRegister_runnerDiagnostics(t *testing.T) {
	checkRunner(t, []runnerCase{
		{
			name: "no hooks for the event", event: onStop, payload: stopPayload,
			stderr: `wat hook: cursor: warning: no handlers for "stop"`,
		},
		{
			name: "responses that cannot be merged", event: onShell, payload: shellPayload,
			hooks: []common.Hook{ask("first"), otherEventResponse},
			code:  1, stderr: "wat hook: cursor: merge: ",
		},
		{
			name: "a failed hook stops the rest", event: onShell, payload: shellPayload,
			hooks: []common.Hook{broken, otherEventResponse},
			code:  1, stderr: "wat hook: cursor: boom",
		},
		{
			name: "undecodable payload", event: onShell, payload: "not json",
			hooks: []common.Hook{ask("first")},
			code:  1, stderr: "wat hook: cursor: decode: ",
		},
		{
			name: "empty payload", event: onShell,
			hooks: []common.Hook{ask("first")},
			code:  1, stderr: "wat hook: empty stdin",
		},
		{
			name: "fail-closed failure", event: onShell, failClosed: true,
			hooks: []common.Hook{ask("first")},
			code:  2, stderr: "wat hook: empty stdin",
		},
	})
}
