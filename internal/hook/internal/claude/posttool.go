package claude

import (
	"context"
	"fmt"

	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/hook/internal/model"
	"github.com/sviatsviatsviat/wat/internal/hookkit"
	"github.com/sviatsviatsviat/wat/internal/run"
)

// RegisterPostTool registers fn on the Claude PostToolUse chain.
func RegisterPostTool(fn model.PostToolHandler) run.Hooks {
	if fn == nil {
		return nil
	}
	return sdkclaude.UseHooks().PostToolUse(func(ctx context.Context, hook sdkclaude.PostToolUse, native sdkclaude.PostToolUseResults) (sdkclaude.PostToolUseOutput, error) {
		out, err := fn(ctx, *MapPostToolUse(hook), newPostToolResults(native))
		if err != nil || out == nil {
			return nil, err
		}
		nativeOut, ok := unwrapPostTool(out)
		if !ok {
			return nil, fmt.Errorf("claude: PostTool result must come from the injected Results builder")
		}
		return nativeOut, nil
	})
}

// MapPostToolUse returns the portable event for the native PostToolUse event e, never nil.
func MapPostToolUse(e sdkclaude.PostToolUse) *model.PostToolEvent {
	return &model.PostToolEvent{
		Envelope: envelope(e.Envelope, e.EventName()),
		Tool:     model.NewToolCall(e.ToolName, e.ToolInput.Raw(), e.ToolUseID),
		Result:   &model.ToolResult{Raw: hookkit.CloneBytes(e.ToolResponse), Text: hookkit.RawToText(e.ToolResponse)},
	}
}

func newPostToolResults(native sdkclaude.PostToolUseResults) model.PostToolResults {
	return postToolResults{native: native}
}

func unwrapPostTool(r model.PostToolResult) (sdkclaude.PostToolUseOutput, bool) {
	out, ok := r.(postToolResult)
	if !ok {
		return nil, false
	}
	return out.native, true
}

type postToolResults struct {
	native sdkclaude.PostToolUseResults
}

// Context returns a context-injection result.
func (w postToolResults) Context(text string) model.PostToolResult {
	return postToolResult{native: w.native.Context(text)}
}

type postToolResult struct {
	native sdkclaude.PostToolUseOutput
}

// IsZero reports whether the result carries no instruction.
func (r postToolResult) IsZero() bool { return r.native.IsZero() }

// WithUpdatedOutput replaces tool result text when set.
func (r postToolResult) WithUpdatedOutput(output string) model.PostToolResult {
	r.native = r.native.WithUpdatedToolOutput(output)
	return r
}
