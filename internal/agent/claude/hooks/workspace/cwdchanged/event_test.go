package cwdchanged

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_CwdChanged(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"CwdChanged","new_cwd":"/new","old_cwd":"/old"}`)
	if ev.NewCwd != "/new" || ev.OldCwd != "/old" {
		t.Fatalf("cwd fields = %+v", ev)
	}
}
