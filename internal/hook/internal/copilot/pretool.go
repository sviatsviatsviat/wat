package copilot

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterPreTool registers fn on the Copilot PreToolUse chain.
func RegisterPreTool(fn model.PreToolHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcopilot.UseHooks().PreToolUse(func(ctx context.Context, hook sdkcopilot.PreToolUse, native sdkcopilot.PreToolResults) (sdkcopilot.PreToolOutput, error) {
		out, err := fn(ctx, *MapPreToolUse(hook), newPreToolResults(native))
		if err != nil || out == nil {
			return nil, err
		}
		nativeOut, ok := unwrapPreTool(out)
		if !ok {
			return nil, fmt.Errorf("copilot: PreTool result must come from the injected Results builder")
		}
		return nativeOut, nil
	})
}

// MapPreToolUse returns the portable event for the native PreToolUse event e, never nil.
func MapPreToolUse(e sdkcopilot.PreToolUse) *model.PreToolEvent {
	return &model.PreToolEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.NativeToolName(), e.Input().Raw(), ""),
	}
}

func newPreToolResults(native sdkcopilot.PreToolResults) model.PreToolResults {
	return preToolResults{native: native}
}

func unwrapPreTool(r model.PreToolResult) (sdkcopilot.PreToolOutput, bool) {
	out, ok := r.(preToolResult)
	if !ok {
		return nil, false
	}
	return out.native, true
}

type preToolResults struct {
	native sdkcopilot.PreToolResults
}

// Allow returns an allow verdict.
func (w preToolResults) Allow() model.PreToolResult {
	return preToolResult{native: w.native.Allow()}
}

// Deny returns a deny verdict with an agent-facing reason.
func (w preToolResults) Deny(reason string) model.PreToolResult {
	return preToolResult{native: w.native.Deny(reason)}
}

// Ask returns an ask verdict with an agent-facing reason. Under Copilot cloud
// agent, ask is treated as deny.
func (w preToolResults) Ask(reason string) model.PreToolResult {
	return preToolResult{native: w.native.Ask(reason)}
}

type preToolResult struct {
	native sdkcopilot.PreToolOutput
}

// IsZero reports whether the result carries no instruction.
func (r preToolResult) IsZero() bool { return r.native.IsZero() }

// WithUpdatedInput replaces tool arguments when set.
func (r preToolResult) WithUpdatedInput(input map[string]any) model.PreToolResult {
	r.native = r.native.WithModifiedArgs(input)
	return r
}
