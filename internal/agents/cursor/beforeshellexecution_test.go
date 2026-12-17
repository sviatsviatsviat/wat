package cursor

import (
	"encoding/json"
	"testing"
)

func TestBeforeShellExecutionEvent_wireFields(t *testing.T) {
	var got BeforeShellExecutionEvent
	err := json.Unmarshal([]byte(`{"command":"ls -la"}`), &got)
	if got.Command != "ls -la" || err != nil {
		t.Fatalf("BeforeShellExecutionEvent = %+v, %v", got, err)
	}
}
