package stop_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

func TestEvent_Target(t *testing.T) {
	got := stop.Target()
	if got.Agent != "portable" || got.Event != "Stop" {
		t.Fatalf("Target = %+v", got)
	}
}
