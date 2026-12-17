package portablecursor

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/cursor/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env event.Envelope, target common.Target) model.Envelope {
	session := env.ConversationID
	if session == "" {
		session = env.SessionID
	}
	transcript := ""
	if env.TranscriptPath != nil {
		transcript = *env.TranscriptPath
	}
	return model.NewEnvelope(runtime.Dialect, target.Event, session, env.Cwd, transcript)
}
