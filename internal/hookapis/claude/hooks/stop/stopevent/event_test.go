package stopevent

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestEncode_StopBlock(t *testing.T) {
	out, _, err := FollowUp("run the tests").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"decision":"block"`) || !strings.Contains(string(out), "run the tests") {
		t.Fatalf("bad output: %s", out)
	}
}

func TestStop_FollowUpKeepsTheChainOnlyContinueFalseEndsIt(t *testing.T) {
	hooktest.AssertStops(t, FollowUp("more"), false)

}

func TestMerge_StopFollowUpsJoin(t *testing.T) {
	hooktest.AssertFollowUpsJoin(t, FollowUp, "reason", `"decision":"block"`)
}

func TestDecode_Stop(t *testing.T) {
	ev := hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"Stop","stop_hook_active":false,"last_assistant_message":"bye"}`)
	if ev.StopHookActive {
		t.Fatal("StopHookActive = true, want false")
	}
	if ev.LastAssistantMessage != "bye" {
		t.Fatalf("LastAssistantMessage = %q, want bye", ev.LastAssistantMessage)
	}
}

// stopBackgroundPayload is a Stop payload with one background task of each
// type and two session crons, one recurring and one one-shot.
func TestDecode_StopHookActive(t *testing.T) {
	ev := hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"Stop","stop_hook_active":true}`)
	if !ev.StopHookActive {
		t.Fatal("StopHookActive = false, want true")
	}
}
