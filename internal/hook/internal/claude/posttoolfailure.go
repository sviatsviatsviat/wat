package claude

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterPostToolFailure registers fn on the Claude PostToolUseFailure chain.
func RegisterPostToolFailure(fn model.PostToolFailureHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkclaude.UseHooks().PostToolUseFailure(func(ctx context.Context, hook sdkclaude.PostToolUseFailure, native sdkclaude.PostToolUseFailureResults) (sdkclaude.PostToolUseOutput, error) {
		out, err := fn(ctx, *MapPostToolUseFailure(hook), newPostToolFailureResults(native))
		if err != nil || out == nil {
			return nil, err
		}
		nativeOut, ok := unwrapPostToolFailure(out)
		if !ok {
			return nil, fmt.Errorf("claude: PostToolFailure result must come from the injected Results builder")
		}
		return nativeOut, nil
	})
}

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e sdkclaude.PostToolUseFailure) *model.PostToolFailureEvent {
	return &model.PostToolFailureEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
		Result: &model.ToolResult{
			Error:       e.Error,
			DurationMs:  e.DurationMs,
			IsInterrupt: e.IsInterrupt,
		},
	}
}

func newPostToolFailureResults(native sdkclaude.PostToolUseFailureResults) model.PostToolFailureResults {
	return postToolFailureResults{native: native}
}

func unwrapPostToolFailure(r model.PostToolFailureResult) (sdkclaude.PostToolUseOutput, bool) {
	out, ok := r.(postToolFailureResult)
	if !ok {
		return nil, false
	}
	return out.native, true
}

type postToolFailureResults struct {
	native sdkclaude.PostToolUseFailureResults
}

// Context returns a context-injection result.
func (w postToolFailureResults) Context(text string) model.PostToolFailureResult {
	return postToolFailureResult{native: w.native.Context(text)}
}

type postToolFailureResult struct {
	native sdkclaude.PostToolUseOutput
}

// IsZero reports whether the result carries no instruction.
func (r postToolFailureResult) IsZero() bool { return r.native.IsZero() }
