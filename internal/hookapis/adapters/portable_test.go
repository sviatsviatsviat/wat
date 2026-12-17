package adapters_test

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/adapters"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

func built(name string) func(common.Hook) []common.Hook {
	return func(common.Hook) []common.Hook {
		return []common.Hook{{Target: common.Target{Event: name}}}
	}
}

func TestPortable_To(t *testing.T) {
	adapter := adapters.Portable{
		PreTool:      built("pretool"),
		SubagentStop: built("subagentstop"),
		Stop:         built("stop"),
	}.To("alpha")
	if adapter.From != model.Dialect || adapter.To != "alpha" {
		t.Fatalf("To = from %q to %q, want from the portable model to alpha", adapter.From, adapter.To)
	}
	tests := []struct {
		name string
		hook common.Hook
		want string
	}{
		{name: "pretool", hook: pretool.NewHook(nil), want: "pretool"},
		{name: "subagentstop", hook: subagentstop.NewHook(nil), want: "subagentstop"},
		{name: "stop", hook: stop.NewHook(nil), want: "stop"},
		{name: "unknown portable event", hook: common.Hook{Target: common.Target{Agent: model.Dialect, Event: "Other"}}},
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
	if got := (adapters.Portable{}).To("alpha").Adapt(pretool.NewHook(nil)); got != nil {
		t.Fatalf("Adapt() = %v, want none", got)
	}
}
