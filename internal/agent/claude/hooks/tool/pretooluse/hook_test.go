package pretooluse

import (
	"context"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
)

type fakeEnv struct{}

func (fakeEnv) Root() string { return "/repo" }

func (fakeEnv) Checks(context.Context) ([]module.Finding, error) { return nil, nil }

func TestHook_InvokeDecodedEvent(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"PreToolUse","session_id":"s1","tool_name":"Bash","tool_input":{"command":"ls"}}`))
	if err != nil {
		t.Fatal(err)
	}
	var got Event
	h := Hook{Name: "guard", Run: func(_ context.Context, _ module.Env, e Event) (Output, error) {
		got = e
		return Deny("no"), nil
	}}
	out, err := h.Invoke(context.Background(), fakeEnv{}, Target(), ev)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, ev) {
		t.Fatalf("Run got %+v, want %+v", got, ev)
	}
	if !reflect.DeepEqual(out, hookkit.Output(Deny("no"))) {
		t.Fatalf("output = %#v", out)
	}
}

func TestBuilders_Encode(t *testing.T) {
	tests := []struct {
		name     string
		out      Output
		wantBody string
		wantExit int
	}{
		{"Allow", Allow(), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"allow"}}`, 0},
		{"Deny", Deny("no"), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"deny","permissionDecisionReason":"no"}}`, 0},
		{"Ask", Ask("sure?"), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"ask","permissionDecisionReason":"sure?"}}`, 0},
		{"Defer", Defer(), `{"hookSpecificOutput":{"hookEventName":"PreToolUse","permissionDecision":"defer"}}`, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, exit, err := tt.out.Encode()
			if err != nil {
				t.Fatal(err)
			}
			if string(body) != tt.wantBody || exit != tt.wantExit {
				t.Fatalf("Encode = (%s, %d), want (%s, %d)", body, exit, tt.wantBody, tt.wantExit)
			}
		})
	}
}
