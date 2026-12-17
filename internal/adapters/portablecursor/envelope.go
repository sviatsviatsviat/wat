package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/agents/cursor"
	"github.com/sviatsviatsviat/wat/internal/agents/portable/model"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func envelope(env cursor.Envelope, target hooks.Target) model.Envelope {
	session := env.ConversationID
	if session == "" {
		session = env.SessionID
	}
	transcript := ""
	if env.TranscriptPath != nil {
		transcript = *env.TranscriptPath
	}
	return model.NewEnvelope(cursor.Dialect, target.Event, session, env.Cwd, transcript)
}
