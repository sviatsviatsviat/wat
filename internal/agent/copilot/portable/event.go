package portable

import (
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/agent/copilot"
	"github.com/sviatsviatsviat/wat/internal/portable/model"
)

func envelope(env sdkcopilot.Envelope, name string) model.Envelope {
	return model.Envelope{
		Agent:          sdkcopilot.Dialect,
		Name:           name,
		Session:        env.SessionID,
		Cwd:            env.Cwd,
		TranscriptPath: env.TranscriptPath,
	}
}
