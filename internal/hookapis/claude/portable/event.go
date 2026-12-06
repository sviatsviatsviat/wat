package portable

import (
	sdkclaude "github.com/sviatsviatsviat/wat/internal/hookapis/claude"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

func envelope(env sdkclaude.Envelope, name string) model.Envelope {
	return model.Envelope{
		Agent:          sdkclaude.Dialect,
		Name:           name,
		Session:        env.SessionID,
		Cwd:            env.Cwd,
		TranscriptPath: env.TranscriptPath,
	}
}
