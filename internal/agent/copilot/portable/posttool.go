package portable

import (
	"github.com/sviatsviatsviat/wat/internal/agent/copilot/hooks/tool/posttooluse"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
	portableposttool "github.com/sviatsviatsviat/wat/internal/portable/posttool"
)

// MapPostToolUse returns the portable event for the native PostToolUse event e, never nil.
func MapPostToolUse(e posttooluse.Event) *portableposttool.Event {
	return &portableposttool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.NativeToolName(), e.Input().Raw(), ""),
		Result:   &model.ToolResult{Raw: hookkit.CloneBytes(e.ResultRaw()), Text: e.ResultText()},
	}
}

// PostToolUseOutput maps a portable PostTool result to the native PostToolUse
// output.
func PostToolUseOutput(r *portableposttool.Result) (posttooluse.Output, error) {
	out := posttooluse.Context(r.Context)
	if r.UpdatedOutput != "" {
		out = out.WithModifiedResult(r.UpdatedOutput)
	}
	return out, nil
}

// PostTool returns the hook of the portable PostTool event for GitHub Copilot, one native hook per
// native event it covers. A nil run makes every invocation fail.
func PostTool(run portableposttool.Run) module.Hook {
	return posttooluse.Hook{Run: adapt.Emit(MapPostToolUse, PostToolUseOutput, run)}
}
