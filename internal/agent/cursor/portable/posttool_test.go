package portable

import (
	"encoding/json"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/agent/cursor/hooks/tool/afterfileedit"
	"github.com/sviatsviatsviat/wat/internal/portable/tools"
)

func TestMapAfterFileEdit(t *testing.T) {
	native, err := afterfileedit.Target().Decode([]byte(`{"hook_event_name":"afterFileEdit","file_path":"/w/main.go","edits":[{"old_string":"foo","new_string":"bar"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	ev := MapAfterFileEdit(native.(afterfileedit.Event))
	if ev.Tool == nil || ev.Tool.Name != tools.ToolEdit || ev.Tool.Native != afterfileedit.Target().Event {
		t.Fatalf("tool = %#v", ev.Tool)
	}
	var input map[string]any
	if err := json.Unmarshal(ev.Tool.Input.Raw(), &input); err != nil {
		t.Fatal(err)
	}
	if input["file_path"] != "/w/main.go" {
		t.Fatalf("file_path = %v", input["file_path"])
	}
	if ev.Result == nil || string(ev.Result.Raw) == "" {
		t.Fatalf("result = %#v", ev.Result)
	}
}
