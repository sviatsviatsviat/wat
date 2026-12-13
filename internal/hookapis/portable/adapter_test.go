package portable_test

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

func built(name string) func(common.Hook) []common.Hook {
	return func(common.Hook) []common.Hook {
		return []common.Hook{{Target: common.Target{Event: name}}}
	}
}

func TestAdapter_Adapt(t *testing.T) {
	adapter := portable.Adapter{
		PreTool:      built("pretool"),
		SubagentStop: built("subagentstop"),
		Stop:         built("stop"),
	}
	tests := []struct {
		name string
		hook common.Hook
		want string
	}{
		{name: "pretool", hook: pretool.NewHook(nil), want: "pretool"},
		{name: "subagentstop", hook: subagentstop.NewHook(nil), want: "subagentstop"},
		{name: "stop", hook: stop.NewHook(nil), want: "stop"},
		{name: "unknown portable event", hook: common.Hook{Target: common.Target{Agent: "portable", Event: "Other"}}},
		{name: "native hook", hook: common.Hook{Target: common.Target{Agent: "claude", Event: "Stop"}}},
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

func TestAdapter_Adapt_missingConstructor(t *testing.T) {
	if got := (portable.Adapter{}).Adapt(pretool.NewHook(nil)); got != nil {
		t.Fatalf("Adapt() = %v, want none", got)
	}
}
