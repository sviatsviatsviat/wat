package common_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func TestPostToolEvent(t *testing.T) {
	env := portable.Envelope{Agent: "omega", Name: "after", Session: "s1"}
	call := &portable.ToolCall{Name: portable.ToolBash}

	got := common.PostToolEvent(env, call)

	if want := (&portable.PostToolEvent{Envelope: env, Tool: call}); !reflect.DeepEqual(got, want) {
		t.Fatalf("PostToolEvent = %+v, want %+v", got, want)
	}
}

func TestNativePostTool(t *testing.T) {
	target := hooks.Target{Agent: "omega", Event: "after"}
	toEvent := func(string) *portable.PostToolEvent { return &portable.PostToolEvent{} }
	tests := []struct {
		name, message, want string
	}{
		{name: "a message is built", message: "look", want: "native look"},
		{name: "an empty message has no opinion"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			native := common.NativePostTool(target, toEvent, func(m string) string { return "native " + m })
			inform := portable.NewPostToolHook(func(context.Context, hooks.Env, portable.PostToolEvent) (*portable.PostToolResult, error) {
				return portable.Inform(tt.message), nil
			})

			built := native(inform)
			if len(built) != 1 || built[0].Target != target {
				t.Fatalf("built = %+v, want one hook of %v", built, target)
			}
			out, err := built[0].Run(context.Background(), hooks.Env{}, "payload")
			if got, _ := out.(string); got != tt.want || err != nil {
				t.Fatalf("run = %v, %v, want %q", out, err, tt.want)
			}
		})
	}
}
