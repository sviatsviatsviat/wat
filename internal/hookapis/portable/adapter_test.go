package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

type stubHook struct {
	common.Hook
	built string
}

type unknownPortable struct{ adapt.Unresolved }

func TestAdapter_Adapt(t *testing.T) {
	adapter := portable.Adapter{
		PreTool:      func(pretool.Run) common.Hook { return stubHook{built: "pretool"} },
		SubagentStop: func(subagentstop.Run) common.Hook { return stubHook{built: "subagentstop"} },
		Stop:         func(stop.Run) common.Hook { return stubHook{built: "stop"} },
	}
	tests := []struct {
		hook common.Hook
		want string
	}{
		{pretool.Hook{}, "pretool"},
		{subagentstop.Hook{}, "subagentstop"},
		{stop.Hook{}, "stop"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			native, ok := adapter.Adapt(tt.hook)
			if got, isStub := native.(stubHook); !ok || !isStub || got.built != tt.want {
				t.Fatalf("Adapt(%T) = (%v, %t), want the %s constructor's hook", tt.hook, native, ok, tt.want)
			}
		})
	}
	if native, ok := adapter.Adapt(unknownPortable{}); native != nil || ok {
		t.Fatalf("Adapt(unknown) = (%v, %t), want (nil, false)", native, ok)
	}
}

func TestAdapter_Adapt_missingConstructor(t *testing.T) {
	native, ok := (portable.Adapter{}).Adapt(pretool.Hook{})
	if native != nil || ok {
		t.Fatalf("Adapt() = (%v, %t), want (nil, false)", native, ok)
	}
}
