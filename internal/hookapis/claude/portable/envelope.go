package portable

import (
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env sdkclaude.Envelope, name string) model.Envelope {
	return model.NewEnvelope(sdkclaude.Dialect, name, env.SessionID, env.Cwd, env.TranscriptPath)
}
