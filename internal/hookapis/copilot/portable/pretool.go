package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/tool/pretooluse"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
	portablepretool "github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
)

// MapPreToolUse returns the portable event for the native PreToolUse event e, never nil.
func MapPreToolUse(e pretooluse.Event) *portablepretool.Event {
	return &portablepretool.Event{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.NativeToolName(), e.Input().Raw(), ""),
	}
}

// PreToolUseOutput maps a portable PreTool result to the native PreToolUse output.
func PreToolUseOutput(r *portablepretool.Result) (pretooluse.Output, error) {
	return portablepretool.Verdict(pretooluse.Allow, pretooluse.Deny, pretooluse.Ask, pretooluse.Output.WithModifiedArgs)(r)
}
