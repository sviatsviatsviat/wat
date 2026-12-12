package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env event.Envelope, name string) model.Envelope {
	return model.NewEnvelope(runtime.Dialect, name, env.SessionID, env.Cwd, env.TranscriptPath)
}
