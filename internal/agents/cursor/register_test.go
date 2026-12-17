package cursor

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/agents/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/hooks/agent/stopevent"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/hooks/tool/beforereadfile"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor/hooks/tool/beforeshellexecution"
	"github.com/sviatsviatsviat/wat/internal/core/composition"
	"github.com/sviatsviatsviat/wat/internal/core/runner"
)

const onShell = "beforeShellExecution"

const shellPayload = `{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"ls"}`

const onRead = "beforeReadFile"

const readPayload = `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"a.txt"}`

const onStop = "stop"

const stopPayload = `{"hook_event_name":"stop","conversation_id":"c1","status":"completed","loop_count":0}`

func shellHook(out *event.PermissionOutput, err error) hooks.Hook {
	return hooks.NewHook(beforeshellexecution.Target(), func(context.Context, hooks.Env, beforeshellexecution.Event) (*event.PermissionOutput, error) {
		return out, err
	})
}

func readHook(out *event.PermissionOutput, err error) hooks.Hook {
	return hooks.NewHook(beforereadfile.Target(), func(context.Context, hooks.Env, beforereadfile.Event) (*event.PermissionOutput, error) {
		return out, err
	})
}

func ask(message string) hooks.Hook { return shellHook(event.AskPermission(message), nil) }

var wrongType = hooks.NewHook(beforeshellexecution.Target(), func(context.Context, hooks.Env, beforeshellexecution.Event) (any, error) {
	return "text", nil
})

var unregistered = hooks.Hook{Target: hooks.Target{Agent: "cursor", Event: "unregistered"}}

var broken = shellHook(nil, errors.New("boom"))

func followUp(text func(hooks.Env) string) hooks.Hook {
	return hooks.NewHook(stopevent.Target(), func(_ context.Context, env hooks.Env, _ stopevent.Event) (*stopevent.Output, error) {
		return stopevent.FollowUp(text(env)), nil
	})
}

func say(text string) hooks.Hook {
	return followUp(func(hooks.Env) string { return text })
}

var silent = hooks.NewHook(stopevent.Target(), func(context.Context, hooks.Env, stopevent.Event) (*stopevent.Output, error) {
	return nil, nil
})

type runnerCase struct {
	name, event, payload string
	hooks                []hooks.Hook
	failClosed           bool
	code                 int
	stdout, stderr       string
}

func checkRunner(t *testing.T, tests []runnerCase) {
	t.Helper()
	var r composition.Registry
	Register(&r)
	run, ok := r.Runner("cursor")
	if !ok {
		t.Fatal("Register added no cursor runner")
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			stdin := strings.NewReader(tt.payload)
			code := run(context.Background(), runner.Call{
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
			hooks:  []hooks.Hook{ask("first"), ask("second")},
			stdout: `{"agent_message":"first\n\nsecond","permission":"ask"}`,
		},
		{
			name: "a denial skips the later hooks", event: onRead, payload: readPayload,
			hooks:  []hooks.Hook{readHook(event.DenyPermissionUserMessage("no"), nil), readHook(nil, errors.New("boom"))},
			stdout: `{"permission":"deny","user_message":"no"}`,
		},
		{
			name: "only the hooks of the event run", event: onShell, payload: shellPayload,
			hooks:  []hooks.Hook{say("unused"), ask("asked")},
			stdout: `{"agent_message":"asked","permission":"ask"}`,
		},
		{
			name: "fail-closed keeps the code of a successful run", event: onShell, payload: shellPayload, failClosed: true,
			hooks:  []hooks.Hook{ask("asked")},
			stdout: `{"agent_message":"asked","permission":"ask"}`,
		},
		{
			name: "hooks get the repository", event: onStop, payload: stopPayload,
			hooks:  []hooks.Hook{followUp(func(env hooks.Env) string { return env.Root })},
			stdout: `{"followup_message":"/repo"}`,
		},
		{
			name: "a nil response writes nothing", event: onStop, payload: stopPayload,
			hooks: []hooks.Hook{silent},
		},
		{
			name: "a nil response is not merged", event: onStop, payload: stopPayload,
			hooks:  []hooks.Hook{silent, say("go on")},
			stdout: `{"followup_message":"go on"}`,
		},
	})
}

func TestRegister_runnerDiagnostics(t *testing.T) {
	checkRunner(t, []runnerCase{
		{
			name: "no hooks for the event", event: onStop, payload: stopPayload,
			stderr: `wat hook: warning: no handlers for "stop"`,
		},
		{
			name: "a response of another type fails", event: onShell, payload: shellPayload,
			hooks: []hooks.Hook{ask("first"), wrongType},
			code:  1, stderr: "wat hook: merge: ",
		},
		{
			name: "a hook of an event with no decoder", event: "unregistered", payload: shellPayload,
			hooks: []hooks.Hook{unregistered},
			code:  1, stderr: "wat hook: no decoder or responder for cursor unregistered",
		},
		{
			name: "a failed hook stops the rest", event: onShell, payload: shellPayload,
			hooks: []hooks.Hook{broken, ask("unused")},
			code:  1, stderr: "wat hook: boom",
		},
		{
			name: "undecodable payload", event: onShell, payload: "not json",
			hooks: []hooks.Hook{ask("first")},
			code:  1, stderr: "wat hook: decode: cursor: decode ",
		},
		{
			name: "empty payload", event: onShell,
			hooks: []hooks.Hook{ask("first")},
			code:  1, stderr: "wat hook: empty stdin",
		},
		{
			name: "fail-closed failure", event: onShell, failClosed: true,
			hooks: []hooks.Hook{ask("first")},
			code:  2, stderr: "wat hook: empty stdin",
		},
	})
}
