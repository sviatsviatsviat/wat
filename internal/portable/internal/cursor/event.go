package cursor

import (
	sdkcursor "github.com/sviatsviatsviat/wat/internal/agent/cursor"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
)

func envelope(env sdkcursor.Envelope, name string) model.Envelope {
	session := env.ConversationID
	if session == "" {
		session = env.SessionID
	}
	transcript := ""
	if env.TranscriptPath != nil {
		transcript = *env.TranscriptPath
	}
	return model.Envelope{
		Agent:          sdkcursor.Dialect,
		Name:           name,
		Session:        session,
		Cwd:            env.Cwd,
		TranscriptPath: transcript,
	}
}
