package portable

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// PostToolResult is what a PostTool hook tells the agent. A nil *PostToolResult
// means no opinion and writes nothing. Build one with Inform.
type PostToolResult struct {
	// Message is the text the model reads beside the tool's result. Empty
	// says nothing.
	Message string
}

// Inform returns a PostToolResult that gives the model text beside the tool's
// result. The tool has already run, and nothing makes the model act on it.
func Inform(text string) *PostToolResult { return &PostToolResult{Message: text} }

// PostToolRun handles one PostToolEvent. A nil PostToolResult means the hook
// has no opinion and a non-nil error means it failed.
type PostToolRun = Run[PostToolEvent, PostToolResult]

// NewPostToolHook returns the portable PostTool hook that runs run. A nil run
// fails when the hook is invoked.
func NewPostToolHook(run PostToolRun) hooks.Hook { return hooks.NewHook(PostToolTarget(), run) }

// PostToolEvent is the normalized view of a tool call that ran and succeeded,
// without its result. Not every agent supplies every detail: nil-check Tool.
type PostToolEvent struct {
	Envelope
	Tool *ToolCall
}

// PostToolTarget returns the portable target of PostToolEvent, which no agent
// sends.
func PostToolTarget() hooks.Target {
	return hooks.Target{Agent: Dialect, Event: "PostTool"}
}
