package permissionrequest

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
)

const (
	bashTool          = "Bash"
	extraDir          = "/tmp/extra"
	ruleRmNodeModules = "rm -rf node_modules"
)

func TestEncode_PermissionRequestInterrupt(t *testing.T) {
	out, _, err := Deny("policy").WithInterrupt(true).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(out), `"continue":false`) {
		t.Fatalf("interrupt must not set top-level continue: %s", out)
	}
	if !strings.Contains(string(out), `"interrupt":true`) {
		t.Fatalf("bad output: %s", out)
	}
}

func TestEncode_PermissionRequestUpdatedPermissions(t *testing.T) {
	updates := []event.PermissionUpdate{{
		Type:        event.PermissionUpdateAddRules,
		Behavior:    event.DecisionAllow,
		Destination: event.PermissionDestinationLocalSettings,
		Rules: []event.PermissionRule{{
			ToolName:    bashTool,
			RuleContent: ruleRmNodeModules,
		}},
	}}
	top := hooktest.EncodedObject(t, Allow().WithUpdatedPermissions(updates), event.SuccessExit)
	hso, _ := top["hookSpecificOutput"].(map[string]any)
	dec, _ := hso["decision"].(map[string]any)
	got, ok := dec["updatedPermissions"].([]any)
	if !ok || len(got) != 1 {
		t.Fatalf("updatedPermissions = %v", dec["updatedPermissions"])
	}
	entry, _ := got[0].(map[string]any)
	if entry["type"] != "addRules" || entry["behavior"] != "allow" || entry["destination"] != "localSettings" {
		t.Fatalf("entry = %v", entry)
	}
	// Deny must not emit updatedPermissions even if set.
	denied, _, err := Deny("no").WithUpdatedPermissions(updates).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(denied), "updatedPermissions") {
		t.Fatalf("deny must not emit updatedPermissions: %s", denied)
	}
}

func TestDecode_PermissionRequest(t *testing.T) {
	hooktest.Decode[Event](t, Target(), `{"session_id":"s","hook_event_name":"PermissionRequest","tool_name":"Write","tool_use_id":"t2"}`)
}

const permissionRequestPayload = `{
  "session_id": "abc123",
  "transcript_path": "/tmp/t.jsonl",
  "cwd": "/Users/...",
  "permission_mode": "default",
  "hook_event_name": "PermissionRequest",
  "tool_name": "Bash",
  "tool_input": {
    "command": "rm -rf node_modules",
    "description": "Remove node_modules directory"
  },
  "permission_suggestions": [
    {
      "type": "addRules",
      "rules": [{ "toolName": "Bash", "ruleContent": "rm -rf node_modules" }],
      "behavior": "allow",
      "destination": "localSettings"
    }
  ]
}`

func TestDecode_PermissionRequestSuggestions(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), permissionRequestPayload)
	if ev.ToolName != bashTool || ev.SessionID != "abc123" {
		t.Fatalf("bad event: %+v", ev)
	}
	if len(ev.PermissionSuggestions) != 1 {
		t.Fatalf("suggestions = %+v", ev.PermissionSuggestions)
	}
	s := ev.PermissionSuggestions[0]
	if s.Type != event.PermissionUpdateAddRules ||
		s.Behavior != event.DecisionAllow ||
		s.Destination != event.PermissionDestinationLocalSettings {
		t.Fatalf("suggestion = %+v", s)
	}
	if len(s.Rules) != 1 || s.Rules[0].ToolName != bashTool || s.Rules[0].RuleContent != ruleRmNodeModules {
		t.Fatalf("rules = %+v", s.Rules)
	}
	bash, ok := ev.ToolInput.AsBash()
	if !ok || bash.Command != ruleRmNodeModules {
		t.Fatalf("tool input = %+v ok=%v", bash, ok)
	}
}

func TestMerge_PermissionRequest_equalRankMessagesJoin(t *testing.T) {
	tests := []struct {
		name string
		a, b Output
		want string
	}{
		{"denies join", Deny("first"), Deny("second"), "first\n\nsecond"},
		{"identical messages are not repeated", Deny("same"), Deny("same"), "same"},
		{"allow then deny keeps the deny message", Allow(), Deny("second"), "second"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := hooktest.Merge(t, tt.a, tt.b).(output)
			if out.Fields.behavior != "deny" || out.Fields.message != tt.want {
				t.Fatalf("got behavior=%q message=%q, want deny %q", out.Fields.behavior, out.Fields.message, tt.want)
			}
		})
	}
}

func TestMerge_PermissionRequest_updatedPermissionsOverwriteWarns(t *testing.T) {
	first := []event.PermissionUpdate{{
		Type:        event.PermissionUpdateSetMode,
		Mode:        event.PermissionAcceptEdits,
		Destination: event.PermissionDestinationSession,
	}}
	second := []event.PermissionUpdate{{
		Type:        event.PermissionUpdateAddDirectories,
		Directories: []string{extraDir},
		Destination: event.PermissionDestinationSession,
	}}
	origFirstRules := append([]event.PermissionRule(nil), first[0].Rules...)
	origSecondDirs := append([]string(nil), second[0].Directories...)
	a := Allow().WithUpdatedPermissions(first)
	b := Allow().WithUpdatedPermissions(second)
	// Mutate caller-owned nested slices after With*; merge must keep clones.
	second[0].Directories[0] = "/mutated"
	merged := hooktest.Merge(t, a, b, "updatedPermissions: overwritten by later handler")
	out := merged.(output)
	if len(out.Fields.updatedPermissions) != 1 ||
		out.Fields.updatedPermissions[0].Type != event.PermissionUpdateAddDirectories ||
		!reflect.DeepEqual(out.Fields.updatedPermissions[0].Directories, []string{extraDir}) {
		t.Fatalf("updatedPermissions = %+v", out.Fields.updatedPermissions)
	}
	if !reflect.DeepEqual(first[0].Rules, origFirstRules) {
		t.Fatalf("caller first rules mutated: %+v", first[0].Rules)
	}
	if !reflect.DeepEqual(origSecondDirs, []string{extraDir}) {
		t.Fatalf("origSecondDirs = %v", origSecondDirs)
	}
}

func TestEncode_PermissionRequestEchoSuggestion(t *testing.T) {
	ev := hooktest.Decode[Event](t, Target(), permissionRequestPayload)
	out, _, err := Allow().WithUpdatedPermissions(ev.PermissionSuggestions).Encode()
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(out), `"updatedPermissions"`) ||
		!strings.Contains(string(out), `"localSettings"`) {
		t.Fatalf("bad echo output: %s", out)
	}
}
