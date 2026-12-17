package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/event"
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env event.Envelope, target common.Target) model.Envelope {
	return model.NewEnvelope(runtime.Dialect, target.Event, env.SessionID, env.Cwd, env.TranscriptPath)
}
