package claude

import (
	sdkclaude "github.com/sviatsviatsviat/wat/internal/agent/claude"
	"github.com/sviatsviatsviat/wat/internal/portable/internal/model"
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
