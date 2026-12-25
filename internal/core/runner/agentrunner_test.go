package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

const pingEvent = "Ping"

var ping = hooks.Target{Agent: "demo", Event: pingEvent}

func say(out string) hooks.Hook {
	return hooks.NewHook(ping, func(context.Context, string) (*string, error) { return &out, nil })
}

var silent = hooks.NewHook(ping, func(context.Context, string) (*string, error) { return nil, nil })

var broken = hooks.NewHook(ping, func(context.Context, string) (*string, error) { return nil, errors.New("boom") })

var wrongType = hooks.NewHook(ping, func(context.Context, string) (any, error) { return 1, nil })

func demoRunner() Runner {
	decode := func(raw []byte) (any, error) {
		if string(raw) == "bad" {
			return nil, errors.New("demo: bad payload")
		}
		return string(raw), nil
	}
	join := func(acc, out *string) *string {
		joined := fmt.Sprintf("%s+%s", *acc, *out)
		return &joined
	}
	encode := func(out *string) ([]byte, int, error) { return []byte(*out), 3, nil }
	return New(map[hooks.Target]hooks.Decoder{ping: decode}, map[hooks.Target]hooks.Responder{ping: hooks.NewResponder(join, encode)})
}

func TestAgentRunner_Run(t *testing.T) {
	const payload = "{}"
	other := hooks.Hook{Target: hooks.Target{Agent: "demo", Event: "Other"}}
	tests := []struct {
		name, event, payload string
		hooks                []hooks.Hook
		code                 int
		stdout, stderr       string
	}{
		{name: "responses are merged in hook order", payload: payload, hooks: []hooks.Hook{say("a"), silent, say("b")}, code: 3, stdout: "a+b"},
		{name: "only the hooks of the event run", payload: payload, hooks: []hooks.Hook{other, say("a")}, code: 3, stdout: "a"},
		{name: "a nil response writes nothing", payload: payload, hooks: []hooks.Hook{silent}},
		{name: "no hooks for the event", payload: payload, hooks: []hooks.Hook{other}, stderr: "wat hook: warning: no handlers for \"Ping\"\n"},
		{name: "a hook of an event with no decoder", event: "Other", payload: payload, hooks: []hooks.Hook{other}, code: 1, stderr: "wat hook: no decoder or responder for demo Other\n"},
		{name: "a failed hook stops the rest", payload: payload, hooks: []hooks.Hook{broken, say("a")}, code: 1, stderr: "wat hook: boom\n"},
		{name: "a response of another type", payload: payload, hooks: []hooks.Hook{say("a"), wrongType}, code: 1, stderr: "wat hook: merge: merge type mismatch: want *string, got int\n"},
		{name: "an undecodable payload", payload: "bad", hooks: []hooks.Hook{say("a")}, code: 1, stderr: "wat hook: decode: demo: bad payload\n"},
		{name: "an empty payload", hooks: []hooks.Hook{say("a")}, code: 1, stderr: "wat hook: empty stdin\n"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event := tt.event
			if event == "" {
				event = pingEvent
			}
			var stdout, stderr bytes.Buffer
			stdin := strings.NewReader(tt.payload)

			code := demoRunner()(context.Background(), Call{Hooks: tt.hooks, Event: event, Stdin: stdin, Stdout: &stdout, Stderr: &stderr})

			if code != tt.code || stdout.String() != tt.stdout || stderr.String() != tt.stderr {
				t.Fatalf("exit = %d, stdout = %q, stderr = %q, want %d, %q, %q", code, stdout.String(), stderr.String(), tt.code, tt.stdout, tt.stderr)
			}
			if stdin.Len() != 0 {
				t.Fatalf("stdin left %d bytes unread", stdin.Len())
			}
		})
	}
}
