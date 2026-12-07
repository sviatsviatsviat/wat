package beforesubmitprompt

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_BeforeSubmitPrompt(t *testing.T) {
	e := hooktest.Decode[Event](t, Event{}.Target(), `{
		"hook_event_name":"beforeSubmitPrompt",
		"conversation_id":"c1",
		"generation_id":"g1",
		"model":"gpt-5",
		"model_id":"gpt-5-high",
		"model_params":[{"id":"effort","value":"high"}],
		"cursor_version":"1.7.2",
		"workspace_roots":["/w"],
		"prompt":"hello",
		"attachments":[{"type":"file","file_path":"/w/a.go"}]
	}`)
	if e.Prompt != "hello" {
		t.Fatalf("Prompt = %q, want hello", e.Prompt)
	}
}
