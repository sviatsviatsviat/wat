package event

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestEncode_Permission(t *testing.T) {
	hooktest.AssertEncoded(t, AskPermission("sure?"), `{"agent_message":"sure?","permission":"ask"}`, 0)
	hooktest.AssertEncoded(t, DenyPermissionUserMessage("blocked"), `{"permission":"deny","user_message":"blocked"}`, 0)
}

func TestMerge_Permission_asksJoin(t *testing.T) {
	merged := hooktest.Merge(t, AskPermission("first"), AskPermission("second"))
	hooktest.AssertStops(t, merged, false)
	hooktest.AssertEncoded(t, merged, `{"agent_message":"first\n\nsecond","permission":"ask"}`, 0)
}

func TestMerge_Permission_denyBeatsAskAndStops(t *testing.T) {
	merged := hooktest.Merge(t, AskPermission("confirm"), DenyPermissionUserMessage("blocked"))
	hooktest.AssertStops(t, merged, true)
	hooktest.AssertEncoded(t, merged, `{"permission":"deny","user_message":"blocked"}`, 0)
}

func TestMerge_Permission_laterUserMessageWarns(t *testing.T) {
	merged := hooktest.Merge(t, DenyPermissionUserMessage("a"), DenyPermissionUserMessage("b"), "userMessage: overwritten by later handler")
	hooktest.AssertEncoded(t, merged, `{"permission":"deny","user_message":"b"}`, 0)
}
