package permissionrequest

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"

	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/internal/event"
)

func TestEncode_PermissionRequestDenyInterrupt(t *testing.T) {
	out := hooktest.Encode(t, Deny("blocked").WithInterrupt(true), event.WarnExit)
	if !strings.Contains(string(out), `"behavior":"deny"`) || !strings.Contains(string(out), `"interrupt":true`) {
		t.Fatalf("bad output: %s", out)
	}
}

func TestEncode_PermissionRequestSoftDeny_notUserPrompt(t *testing.T) {
	// SoftDeny must not encode a confirmation / "ask" decision: Copilot's
	// permissionRequest schema is allow|deny only. Soft deny is behavior deny
	// with exit 0; Noop/empty stdout is the fall-through to user prompting.
	out := hooktest.Encode(t, SoftDeny("needs user confirmation"), 0)
	got := string(out)
	if !strings.Contains(got, `"behavior":"deny"`) {
		t.Fatalf("SoftDeny must encode soft deny: %s", got)
	}
	if strings.Contains(got, `"ask"`) {
		t.Fatalf("SoftDeny must not encode ask on the wire: %s", got)
	}
	if !strings.Contains(got, `"message":"needs user confirmation"`) {
		t.Fatalf("SoftDeny must keep message: %s", got)
	}
	if SoftDeny("x").Stop() {
		t.Fatal("SoftDeny must not Stop remaining handlers")
	}

	denyOut, denyCode, err := Deny("blocked").Encode()
	if err != nil {
		t.Fatal(err)
	}
	if denyCode != event.WarnExit {
		t.Fatalf("Deny code=%d, want WarnExit %d", denyCode, event.WarnExit)
	}
	if !strings.Contains(string(denyOut), `"behavior":"deny"`) {
		t.Fatalf("Deny must encode deny: %s", denyOut)
	}
	if !Deny("blocked").Stop() {
		t.Fatal("hard Deny must Stop remaining handlers")
	}

	noopOut, noopCode, err := Noop().Encode()
	if err != nil {
		t.Fatal(err)
	}
	if noopCode != 0 || len(noopOut) != 0 {
		t.Fatalf("Noop must be empty stdout exit 0, got code=%d out=%q", noopCode, noopOut)
	}
}

func TestDecode_PermissionRequest(t *testing.T) {
	ev, err := Target().Decode([]byte(`{"hook_event_name":"PermissionRequest","session_id":"s","timestamp":"2026-01-01T00:00:00Z","cwd":"/w","tool_name":"create","tool_input":{"path":"a.txt"}}`))
	if err != nil {
		t.Fatal(err)
	}
	e, ok := ev.(Event)
	if !ok || e.NativeToolName() != "create" {
		t.Fatalf("PermissionRequest=%+v", ev)
	}
}

func TestMerge_PermissionRequest(t *testing.T) {
	for _, tt := range mergePermissionRequestCases {
		t.Run(tt.name, func(t *testing.T) {
			merged, warnings, err := tt.a.Merge(tt.b.(common.Output))
			if err != nil {
				t.Fatal(err)
			}
			if len(warnings) != 0 {
				t.Fatalf("warnings = %v", warnings)
			}
			out := merged.(output)
			if out.Fields.behavior != tt.wantBehavior || out.Fields.message != tt.wantMessage ||
				out.Fields.suppressWarnExit != tt.wantSuppress || out.Fields.interrupt != tt.wantInterrupt {
				t.Fatalf("got %#v", out)
			}
		})
	}
}

type mergePermissionRequestCase struct {
	name          string
	a, b          Output
	wantBehavior  string
	wantMessage   string
	wantSuppress  bool
	wantInterrupt bool
}

var mergePermissionRequestCases = []mergePermissionRequestCase{
	{
		name:          "hard_deny_beats_allow",
		a:             Allow(),
		b:             Deny("blocked"),
		wantBehavior:  behaviorDeny,
		wantMessage:   "blocked",
		wantSuppress:  false,
		wantInterrupt: false,
	},
	{
		name:          "soft_deny",
		a:             Allow(),
		b:             SoftDeny("confirm"),
		wantBehavior:  behaviorDeny,
		wantMessage:   "confirm",
		wantSuppress:  true,
		wantInterrupt: false,
	},
	{
		name:          "hard_deny_beats_soft_deny",
		a:             SoftDeny("soft"),
		b:             Deny("hard"),
		wantBehavior:  behaviorDeny,
		wantMessage:   "soft\n\nhard",
		wantSuppress:  false,
		wantInterrupt: false,
	},
	{
		name:          "soft_then_soft_keeps_suppress",
		a:             SoftDeny("a"),
		b:             SoftDeny("b"),
		wantBehavior:  behaviorDeny,
		wantMessage:   "a\n\nb",
		wantSuppress:  true,
		wantInterrupt: false,
	},
	{
		name:          "hard_denies_join",
		a:             Deny("a"),
		b:             Deny("b"),
		wantBehavior:  behaviorDeny,
		wantMessage:   "a\n\nb",
		wantSuppress:  false,
		wantInterrupt: false,
	},
	{
		name:          "identical_denies_are_not_repeated",
		a:             Deny("same"),
		b:             Deny("same"),
		wantBehavior:  behaviorDeny,
		wantMessage:   "same",
		wantSuppress:  false,
		wantInterrupt: false,
	},
	{
		name:          "interrupt_sticky",
		a:             Allow().WithInterrupt(true),
		b:             Deny("no"),
		wantBehavior:  behaviorDeny,
		wantMessage:   "no",
		wantSuppress:  false,
		wantInterrupt: true,
	},
}

func TestStop_PermissionRequest(t *testing.T) {
	tests := []struct {
		name string
		out  Output
		want bool
	}{
		{name: "hard_deny", out: Deny("no"), want: true},
		{name: "soft_deny", out: SoftDeny("confirm"), want: false},
		{name: "allow", out: Allow(), want: false},
		{name: "noop", out: Noop(), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hooktest.AssertStops(t, tt.out, tt.want)
		})
	}
}
