package precompact

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_PreCompact(t *testing.T) {
	hooktest.Decode[Event](t, Event{}.Target(), `{"session_id":"s","hook_event_name":"PreCompact","trigger":"manual","custom_instructions":"keep tests"}`)
}
