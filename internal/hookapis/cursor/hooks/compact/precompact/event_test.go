package precompact

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_PreCompact(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "pre_compact.json"))
	if err != nil {
		t.Fatal(err)
	}
	ev := hooktest.Decode[Event](t, Event{}.Target(), string(raw))

	if ev.EventName() != "preCompact" {
		t.Errorf("EventName = %q, want preCompact", ev.EventName())
	}
	if ev.ConversationID != "c1" {
		t.Errorf("ConversationID = %q, want c1", ev.ConversationID)
	}
	if ev.Trigger != "auto" {
		t.Errorf("Trigger = %q, want auto", ev.Trigger)
	}
}

func TestDecode_PreCompact_manualTrigger(t *testing.T) {
	ev := hooktest.Decode[Event](t, Event{}.Target(), `{"hook_event_name":"preCompact","conversation_id":"c1","trigger":"manual","context_usage_percent":10,"context_tokens":1000,"context_window_size":128000,"message_count":3,"messages_to_compact":2,"is_first_compaction":false}`)
	if ev.Trigger != "manual" {
		t.Errorf("Trigger = %q, want manual", ev.Trigger)
	}
}
