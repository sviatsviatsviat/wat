package portable

import (
	sdkcursor "github.com/sviatsviatsviat/wat/internal/hookapis/cursor"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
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
