package claude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

// Dialect is the name of the Claude Code agent in --agent flags, targets and
// installed commands.
const Dialect = "claude"

// Envelope holds fields shared by every Claude Code hook event payload.
type Envelope struct {
	// SessionID is the Claude session identifier.
	SessionID string `json:"session_id"`
	// TranscriptPath is the conversation transcript path.
	TranscriptPath string `json:"transcript_path"`
	// Cwd is the working directory.
	Cwd string `json:"cwd"`
	// AgentID is the subagent identifier inside subagent events.
	AgentID string `json:"agent_id,omitempty"`
	// AgentType is the subagent type inside subagent events.
	AgentType string `json:"agent_type,omitempty"`
}

// ToolFields holds the Claude Code tool invocation wire fields shared by tool
// events. Embed it on events that carry tool_name and tool_input.
type ToolFields = common.ToolFields[common.Input, *common.Input]

// StopActiveFields holds Claude stop-hook continuation fields shared by Stop
// and SubagentStop events.
type StopActiveFields struct {
	// StopHookActive is true when a stop hook already forced continuation.
	StopHookActive bool `json:"stop_hook_active"`
	// LastAssistantMessage is the final assistant text of the turn.
	LastAssistantMessage string `json:"last_assistant_message"`
}
