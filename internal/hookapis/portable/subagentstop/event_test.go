package subagentstop_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

func TestEvent_Target(t *testing.T) {
	got := subagentstop.Event{}.Target()
	if got.Agent != "portable" || got.Event != "SubagentStop" || got.Decode != nil {
		t.Fatalf("Target = %+v", got)
	}
}
