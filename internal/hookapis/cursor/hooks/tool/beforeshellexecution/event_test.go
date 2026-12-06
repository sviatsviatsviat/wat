package beforeshellexecution

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
)

const cursorShell = `{
  "conversation_id": "c1",
  "generation_id": "g1",
  "model": "some-model",
  "hook_event_name": "beforeShellExecution",
  "cursor_version": "1.7.2",
  "workspace_roots": ["/w"],
  "user_email": null,
  "transcript_path": null,
  "command": "git push --force",
  "cwd": "/w",
  "sandbox": false
}`

func TestDecodeEncode_BeforeShellDeny(t *testing.T) {
	ev, err := Target().Decode([]byte(cursorShell))
	if err != nil {
		t.Fatal(err)
	}
	shell, ok := ev.(Event)
	if !ok {
		t.Fatalf("want BeforeShellExecution, got %T", ev)
	}
	if shell.Command != "git push --force" || shell.ConversationID != "c1" {
		t.Fatalf("bad event: %+v", shell)
	}

	out := hooktest.Encode(t, cursor.DenyPermission("force push blocked"), event.PermissionDenyExit)
	got := hooktest.Object(t, out)
	if got["permission"] != "deny" || got["agent_message"] != "force push blocked" {
		t.Fatalf("bad output: %s", out)
	}
}

func TestEncode_BeforeShellAsk_enforcedPermission(t *testing.T) {
	out := hooktest.Encode(t, cursor.AskPermission("confirm force push"), 0)
	got := hooktest.Object(t, out)
	if got["permission"] != "ask" {
		t.Fatalf("permission = %v, want ask (enforced on beforeShellExecution)", got["permission"])
	}
	if got["agent_message"] != "confirm force push" {
		t.Fatalf("agent_message = %v, want confirm force push", got["agent_message"])
	}
	if _, ok := got["user_message"]; ok {
		t.Fatalf("Ask default must not set user_message: %s", out)
	}
}

func TestEncode_Noop(t *testing.T) {
	hooktest.AssertNoop(t, cursor.NoopPermission())
}
