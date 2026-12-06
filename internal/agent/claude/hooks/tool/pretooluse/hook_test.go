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

func TestBuilders_MatchResults(t *testing.T) {
	tests := []struct {
		name      string
		got, want Output
	}{
		{"Allow", Allow(), results{}.Allow()},
		{"Deny", Deny("no"), results{}.Deny("no")},
		{"Ask", Ask("sure?"), results{}.Ask("sure?")},
		{"Defer", Defer(), results{}.Defer()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !reflect.DeepEqual(tt.got, tt.want) {
				t.Fatalf("got %#v, want %#v", tt.got, tt.want)
			}
		})
	}
}
