package copilot

import (
	"context"
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/run"

	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
)

// RegisterPostToolFailure registers fn on the Copilot PostToolUseFailure chain.
func RegisterPostToolFailure(fn model.PostToolFailureHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkcopilot.UseHooks().PostToolUseFailure(func(ctx context.Context, hook sdkcopilot.PostToolUseFailure, native sdkcopilot.PostToolFailureResults) (sdkcopilot.PostToolFailureOutput, error) {
		out, err := fn(ctx, *MapPostToolUseFailure(hook), newPostToolFailureResults(native))
		if err != nil || out == nil {
			return nil, err
		}
		nativeOut, ok := unwrapPostToolFailure(out)
		if !ok {
			return nil, fmt.Errorf("copilot: PostToolFailure result must come from the injected Results builder")
		}
		return nativeOut, nil
	})
}

// MapPostToolUseFailure returns the portable event for the native PostToolUseFailure event e, never nil.
func MapPostToolUseFailure(e sdkcopilot.PostToolUseFailure) *model.PostToolFailureEvent {
	ev := &model.PostToolFailureEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.NativeToolName(), e.Input().Raw(), ""),
	}
	if msg := e.ErrorMessage(); msg != "" {
		ev.Result = &model.ToolResult{Error: msg}
	}
	return ev
}

func newPostToolFailureResults(native sdkcopilot.PostToolFailureResults) model.PostToolFailureResults {
	return postToolFailureResults{native: native}
}

func unwrapPostToolFailure(r model.PostToolFailureResult) (sdkcopilot.PostToolFailureOutput, bool) {
	out, ok := r.(postToolFailureResult)
	if !ok {
		return nil, false
	}
	return out.native, true
}

type postToolFailureResults struct {
	native sdkcopilot.PostToolFailureResults
}

// Context returns a context-injection result.
func (w postToolFailureResults) Context(text string) model.PostToolFailureResult {
	return postToolFailureResult{native: w.native.Context(text)}
}

type postToolFailureResult struct {
	native sdkcopilot.PostToolFailureOutput
}

// IsZero reports whether the result carries no instruction.
func (r postToolFailureResult) IsZero() bool { return r.native.IsZero() }
