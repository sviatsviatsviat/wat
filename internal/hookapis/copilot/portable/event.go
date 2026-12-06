package portable

import (
	sdkcopilot "github.com/sviatsviatsviat/wat/internal/hookapis/copilot"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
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
