package postcompact

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_PostCompact(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{
		"session_id":"s",
		"hook_event_name":"PostCompact",
		"trigger":"manual",
		"compact_summary":"Summary of the compacted conversation..."
	}`)
	if ev.Trigger != "manual" {
		t.Fatalf("Trigger = %q", ev.Trigger)
	}
	if ev.CompactSummary != "Summary of the compacted conversation..." {
		t.Fatalf("CompactSummary = %q", ev.CompactSummary)
	}
}
