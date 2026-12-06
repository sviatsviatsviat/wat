package event

import (
	"maps"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

const (
	commandKey = "command"
)

func TestEncode_ZeroOutput(t *testing.T) {
	out := NoopPermission()
	if !out.IsZero() {
		t.Fatal("noop should be zero")
	}
}

func TestEncode_PermissionUpdatedInput(t *testing.T) {
	out, code, err := AllowPermission().WithUpdatedInput(map[string]any{commandKey: "ls"}).Encode()
	if err != nil || code != 0 {
		t.Fatalf("encode: %v code=%d", err, code)
	}
	if !strings.Contains(string(out), `"updated_input"`) {
		t.Fatalf("bad output: %s", out)
	}
}

func TestMerge_Permission_denyBeatsAllowAndStops(t *testing.T) {
	a := AllowPermission().WithUserMessage("ok")
	b := DenyPermission("blocked")
	merged := hooktest.Merge(t, a, b)
	out := merged.(permissionOutput)
	if out.Fields.decision != DecisionDeny || out.Fields.agentMessage != "blocked" {
		t.Fatalf("got %#v", out)
	}
	if !merged.Stop() {
		t.Fatal("deny should stop")
	}
}

func TestMerge_Permission_updatedInputOverwriteWarns(t *testing.T) {
	first := map[string]any{commandKey: "a"}
	second := map[string]any{commandKey: "b"}
	orig := maps.Clone(first)
	a := AllowPermission().WithUpdatedInput(first)
	b := AllowPermission().WithUpdatedInput(second)
	merged := hooktest.Merge(t, a, b, "updatedInput: overwritten by later handler")
	out := merged.(permissionOutput)
	if out.Fields.updatedInput[commandKey] != "b" {
		t.Fatalf("updatedInput = %v", out.Fields.updatedInput)
	}
	if !maps.Equal(first, orig) {
		t.Fatalf("caller map mutated")
	}
}

func TestMerge_Permission_equalRankAgentMessagesJoin(t *testing.T) {
	hooktest.AssertEqualRankReasonsJoin(t, AskPermission, DenyPermission, func(o common.Output) (string, string) {
		f := o.(permissionOutput).Fields
		return string(f.decision), f.agentMessage
	})
}

func TestMerge_Permission_askDoesNotStop(t *testing.T) {
	out := AskPermission("confirm")
	if out.(permissionOutput).Stop() {
		t.Fatal("ask should not stop")
	}
}

func TestEncode_PermissionOnly_stripsMessages(t *testing.T) {
	t.Run("deny", func(t *testing.T) {
		out, code, err := PermissionOnlyDeny().
			WithUserMessage("user").
			WithAgentMessage("agent").
			Encode()
		if err != nil {
			t.Fatal(err)
		}
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		got := string(out)
		if got != `{"permission":"deny"}` {
			t.Fatalf("got %s, want permission-only deny", got)
		}
	})
	t.Run("allow", func(t *testing.T) {
		out, code, err := PermissionOnlyAllow().
			WithUserMessage("user").
			WithAgentMessage("agent").
			WithUpdatedInput(map[string]any{"path": "x"}).
			Encode()
		if err != nil {
			t.Fatal(err)
		}
		if code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		got := string(out)
		if got != `{"permission":"allow"}` {
			t.Fatalf("got %s, want permission-only allow", got)
		}
	})
}

func TestEncode_DenyUserMessage_stripsChainedAgentFields(t *testing.T) {
	out := DenyPermissionUserMessage("blocked").
		WithAgentMessage("agent").
		WithUpdatedInput(map[string]any{"path": "secret"})
	hooktest.AssertEncoded(t, out, `{"permission":"deny","user_message":"blocked"}`, 0)
}
