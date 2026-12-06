package filechanged

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestDecode_FileChanged(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"FileChanged","file_path":"/Users/my-project/.envrc","event":"change"}`)
	if ev.FilePath != "/Users/my-project/.envrc" {
		t.Fatalf("FilePath = %q", ev.FilePath)
	}
	if ev.Change != "change" {
		t.Fatalf("Change = %q", ev.Change)
	}
}
