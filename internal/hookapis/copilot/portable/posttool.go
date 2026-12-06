package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/posttoolusefailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portableposttool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttool"
	portableposttoolfailure "github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttoolfailure"
)

// MapPostToolUse returns the portable event for the native PostToolUse event e, never nil.
func MapPostToolUse(e posttooluse.Event) *portableposttool.Event {
	result := &model.ToolResult{Raw: common.CloneBytes(e.ResultRaw()), Text: e.ResultText()}
	return (*portableposttool.Event)(model.NewToolOutcome(envelope(e.Envelope, e.EventName()), e.NativeToolName(), e.Input().Raw(), "", result))
}

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e posttoolusefailure.Event) *portableposttoolfailure.Event {
	var result *model.ToolResult
	if msg := e.ErrorMessage(); msg != "" {
		result = &model.ToolResult{Error: msg}
	}
	return (*portableposttoolfailure.Event)(model.NewToolOutcome(envelope(e.Envelope, e.EventName()), e.NativeToolName(), e.Input().Raw(), "", result))
}
