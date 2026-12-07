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
	return model.NewEnvelope(sdkcursor.Dialect, name, session, env.Cwd, transcript)
}
