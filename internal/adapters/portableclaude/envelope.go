package portableclaude

import (
	"github.com/sviatsviatsviat/wat/internal/agents/claude"
	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

func envelope(env claude.Envelope, target hooks.Target) portable.Envelope {
	return portable.NewEnvelope(claude.Dialect, target.Event, env.SessionID, env.Cwd, env.TranscriptPath)
}
