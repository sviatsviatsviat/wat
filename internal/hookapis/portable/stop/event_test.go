package stop_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

func TestEvent_Target(t *testing.T) {
	got := stop.Event{}.Target()
	if got.Agent != "portable" || got.Event != "Stop" || got.Decode != nil {
		t.Fatalf("Target = %+v", got)
	}
}
