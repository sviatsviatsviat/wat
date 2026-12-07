package event

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
)

func TestMerge_PostTool_updatedMCPOverwriteWarns(t *testing.T) {
	a := PostToolContext("one").WithUpdatedMCPOutput("a")
	b := PostToolContext("two").WithUpdatedMCPOutput("b")
	merged, warnings, err := a.Merge(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(warnings) != 1 || warnings[0] != common.OverwriteWarning("updatedMCPOutput") {
		t.Fatalf("warnings = %v", warnings)
	}
	hooktest.AssertEncoded(t, merged, `{"additional_context":"one\n\ntwo","updated_mcp_tool_output":"b"}`, 0)
}
