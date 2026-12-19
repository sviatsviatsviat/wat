package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/adapters/common"
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func envelope(env cursor.Envelope, target hooks.Target) portable.Envelope {
	session := env.ConversationID
	if session == "" {
		session = env.SessionID
	}
	transcript := ""
	if env.TranscriptPath != nil {
		transcript = *env.TranscriptPath
	}
	return portable.NewEnvelope(cursor.Dialect, target.Event, session, env.Cwd, transcript)
}

func toolEvent[E common.ToolEventType](env cursor.Envelope, target hooks.Target, f cursor.ToolFields) *E {
	return common.ToolEvent[E](envelope(env, target), common.ToolCall(f))
}
