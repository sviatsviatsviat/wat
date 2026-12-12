package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env event.Envelope, name string) model.Envelope {
	session := env.ConversationID
	if session == "" {
		session = env.SessionID
	}
	transcript := ""
	if env.TranscriptPath != nil {
		transcript = *env.TranscriptPath
	}
	return model.NewEnvelope(runtime.Dialect, name, session, env.Cwd, transcript)
}
