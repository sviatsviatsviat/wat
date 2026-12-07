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

func TestEncode_PermissionUpdatedInput(t *testing.T) {
	out, code, err := AllowPermission().WithUpdatedInput(map[string]any{commandKey: "ls"}).Encode()
	if err != nil || code != 0 {
		t.Fatalf("encode: %v code=%d", err, code)
	}
	if !strings.Contains(string(out), `"updated_input"`) {
		t.Fatalf("bad output: %s", out)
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

func TestMerge_Permission_denyBeatsAllowAndStops(t *testing.T) {
	merged := hooktest.Merge(t, AllowPermission(), DenyPermission("blocked"))
	out := merged.(permissionOutput)
	if out.Fields.decision != DecisionDeny || out.Fields.agentMessage != "blocked" {
		t.Fatalf("got %#v", out)
	}
	if !merged.Stop() {
		t.Fatal("deny should stop")
	}
}

func TestEncode_DenyUserMessage_stripsChainedAgentFields(t *testing.T) {
	out := DenyPermissionUserMessage("blocked").WithUpdatedInput(map[string]any{"path": "secret"})
	hooktest.AssertEncoded(t, out, `{"permission":"deny","user_message":"blocked"}`, 0)
}
