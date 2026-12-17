package cursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/common"
)

// Dialect is the name of the Cursor agent in --agent flags, targets and
// installed commands.
const Dialect = "cursor"

// Envelope holds fields shared by every Cursor hook event payload.
//
// It holds the fields of Cursor's documented common input schema that wat reads.
// A payload must include hook_event_name.
type Envelope struct {
	// ConversationID is the Cursor conversation identifier.
	ConversationID string `json:"conversation_id"`
	// TranscriptPath is the conversation transcript path when present.
	TranscriptPath *string `json:"transcript_path"`
	// Cwd is the working directory.
	Cwd string `json:"cwd"`
	// SessionID is a fallback session identifier when conversation_id is absent.
	SessionID string `json:"session_id"`
}

// SubagentFields holds Cursor subagent identity fields shared by subagent events.
type SubagentFields struct {
	// SubagentID is the subagent identifier when present.
	SubagentID string `json:"subagent_id"`
	// SubagentType is documented as camelCase (generalPurpose), but live
	// payloads may be kebab-case (general-purpose); normalize before
	// comparing.
	SubagentType string `json:"subagent_type"`
	// Task is the subagent task description.
	Task string `json:"task"`
}

// ToolFields holds the Cursor tool invocation wire fields shared by tool
// events. Embed it on events that carry tool_name and tool_input.
type ToolFields = common.ToolFields[common.Input, *common.Input]
