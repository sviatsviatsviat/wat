package cursor

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

const onShell = "beforeShellExecution"

const shellPayload = `{"hook_event_name":"beforeShellExecution","conversation_id":"c1","command":"ls"}`

const onRead = "beforeReadFile"

const readPayload = `{"hook_event_name":"beforeReadFile","conversation_id":"c1","file_path":"a.txt"}`

const onStop = "stop"

const stopPayload = `{"hook_event_name":"stop","conversation_id":"c1","status":"completed","loop_count":0}`

func preTool(result *pretool.Result, err error) common.Hook {
	return pretool.NewHook(func(context.Context, common.Env, pretool.Event) (*pretool.Result, error) {
		return result, err
	})
}

func ask(message string) common.Hook { return preTool(pretool.Ask(message), nil) }

var broken = preTool(nil, errors.New("boom"))

func followUp(text func(common.Env) string) common.Hook {
	return stop.NewHook(func(_ context.Context, env common.Env, _ stop.Event) (*stop.Result, error) {
		return stop.FollowUp(text(env)), nil
	})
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
	adapt := r.Adapters()["cursor"]
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var native []common.Hook
			for _, h := range tt.hooks {
				native = append(native, adapt(h)...)
			}
			var stdout, stderr bytes.Buffer
			stdin := strings.NewReader(tt.payload)
			code := runner(context.Background(), common.HookCall{
				Root: "/repo", Hooks: native, Event: tt.event, FailClosed: tt.failClosed,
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
			name: "a denial skips the later hooks", event: onRead, payload: readPayload,
			hooks:  []common.Hook{ask("no"), broken},
			stdout: `{"permission":"deny","user_message":"no"}`,
		},
		{
			name: "only the hooks of the event run", event: onShell, payload: shellPayload,
			hooks:  []common.Hook{say("unused"), ask("asked")},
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
			stderr: `wat hook: warning: no handlers for "stop"`,
		},
		{
			name: "a failed hook stops the rest", event: onShell, payload: shellPayload,
			hooks: []common.Hook{broken, ask("unused")},
			code:  1, stderr: "wat hook: boom",
		},
		{
			name: "undecodable payload", event: onShell, payload: "not json",
			hooks: []common.Hook{ask("first")},
			code:  1, stderr: "wat hook: decode: ",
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
