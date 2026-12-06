package precompact

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
)

const hookEventName = "preCompact"

// Event is the preCompact hook event.
// Cursor documents this as observational: handlers cannot block or modify
// compaction, but may return a user_message via [UserMessage].
type Event struct {
	common.EventMetadata[cursorPreCompactEvent] `json:"-"`
	event.Envelope
	// Trigger is the compaction trigger ("auto" or "manual").
	Trigger string `json:"trigger"`
	// ContextUsagePercent is the current context window usage (0-100).
	ContextUsagePercent int `json:"context_usage_percent"`
	// ContextTokens is the current context window token count.
	ContextTokens int `json:"context_tokens"`
	// ContextWindowSize is the maximum context window size in tokens.
	ContextWindowSize int `json:"context_window_size"`
	// MessageCount is the number of messages in the conversation.
	MessageCount int `json:"message_count"`
	// MessagesToCompact is the number of messages that will be summarized.
	MessagesToCompact int `json:"messages_to_compact"`
	// IsFirstCompaction reports whether this is the first compaction for the conversation.
	IsFirstCompaction bool `json:"is_first_compaction"`
}

// Target returns the Cursor preCompact hook target: its agent, its native
// event name and the decoder of its payload.
func Target() common.Target { return cursorPreCompactEvent{}.Target() }

type cursorPreCompactEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (cursorPreCompactEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, common.EventDecoder[Event](runtime.Codec))
}
