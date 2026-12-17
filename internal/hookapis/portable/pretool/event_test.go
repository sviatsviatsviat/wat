package pretool_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
)

func TestEvent_Target(t *testing.T) {
	got := pretool.Target()
	if got.Agent != "portable" || got.Event != "PreTool" {
		t.Fatalf("Target = %+v", got)
	}
}
