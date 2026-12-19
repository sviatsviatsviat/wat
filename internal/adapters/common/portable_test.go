package common_test

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/adapters/common"
)

func built(name string) func(hooks.Hook) []hooks.Hook {
	return func(hooks.Hook) []hooks.Hook {
		return []hooks.Hook{{Target: hooks.Target{Event: name}}}
	}
}

func TestPortable_To(t *testing.T) {
	adapter := common.Portable{
		PreTool:      built("pretool"),
		PostTool:     built("posttool"),
		SubagentStop: built("subagentstop"),
		Stop:         built("stop"),
	}.To("alpha")
	if adapter.From != portable.Dialect || adapter.To != "alpha" {
		t.Fatalf("To = from %q to %q, want from the portable model to alpha", adapter.From, adapter.To)
	}
	tests := []struct {
		name string
		hook hooks.Hook
		want string
	}{
		{name: "pretool", hook: portable.NewPreToolHook(nil), want: "pretool"},
		{name: "posttool", hook: portable.NewPostToolHook(nil), want: "posttool"},
		{name: "subagentstop", hook: portable.NewSubagentStopHook(nil), want: "subagentstop"},
		{name: "stop", hook: portable.NewStopHook(nil), want: "stop"},
		{name: "unknown portable event", hook: hooks.Hook{Target: hooks.Target{Agent: portable.Dialect, Event: "Other"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var events []string
			for _, h := range adapter.Adapt(tt.hook) {
				events = append(events, h.Target.Event)
			}
			got := strings.Join(events, ",")
			if got != tt.want {
				t.Fatalf("Adapt built %q, want %q", got, tt.want)
			}
		})
	}
}

func TestPortable_To_missingConstructor(t *testing.T) {
	if got := (common.Portable{}).To("alpha").Adapt(portable.NewPreToolHook(nil)); got != nil {
		t.Fatalf("Adapt() = %v, want none", got)
	}
}
