package portable

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// PreToolEvent is the normalized view of a tool call about to run, as every
// agent that reports it supplies it. Not every agent supplies every detail, so
// nil-check Tool.
type PreToolEvent struct {
	Envelope
	Tool *ToolCall
}

// PreToolTarget returns the portable target of PreToolEvent, which no agent
// sends.
func PreToolTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: "PreTool"}
}

// PreToolResult tells the agent the user must consent to a tool call; build it
// with Ask. Nil means no opinion.
type PreToolResult struct {
	// Reason is the explanation shown with the question.
	Reason string
}

// Ask returns a PreToolResult that asks the user, with reason, to consent.
// Cursor does not enforce it on preToolUse and denies on beforeReadFile;
// Copilot cloud agent denies.
func Ask(reason string) *PreToolResult { return &PreToolResult{Reason: reason} }

// PreToolRun handles one PreToolEvent. A nil PreToolResult means the hook has
// no opinion and a non-nil error means it failed.
type PreToolRun = Run[PreToolEvent, PreToolResult]

// NewPreToolHook returns the portable PreTool hook that runs run. A nil run
// fails when the hook is invoked.
func NewPreToolHook(run PreToolRun) hooks.Hook { return hooks.NewHook(PreToolTarget(), run) }
