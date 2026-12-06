package portable

import (
	"github.com/sviatsviatsviat/wat/internal/module"
	"github.com/sviatsviatsviat/wat/internal/portable/posttool"
	"github.com/sviatsviatsviat/wat/internal/portable/posttoolfailure"
	"github.com/sviatsviatsviat/wat/internal/portable/precompact"
	"github.com/sviatsviatsviat/wat/internal/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/portable/sessionend"
	"github.com/sviatsviatsviat/wat/internal/portable/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/portable/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/portable/userprompt"
)

type manifest struct{}

// Manifest returns how GitHub Copilot adopts portable hooks, which module.Resolve
// consults: every portable event, built with the constructors of this package.
func Manifest() module.Manifest { return manifest{} }

// Adopt returns the GitHub Copilot hook that runs h, and false when h is not the Hook of a
// portable event this package knows.
func (manifest) Adopt(h module.PortableHook) (module.Hook, bool) {
	switch h := h.(type) {
	case sessionstart.Hook:
		return SessionStart(h.Run), true
	case sessionend.Hook:
		return SessionEnd(h.Run), true
	case userprompt.Hook:
		return UserPrompt(h.Run), true
	case pretool.Hook:
		return PreTool(h.Run), true
	case posttool.Hook:
		return PostTool(h.Run), true
	case posttoolfailure.Hook:
		return PostToolFailure(h.Run), true
	case subagentstart.Hook:
		return SubagentStart(h.Run), true
	case subagentstop.Hook:
		return SubagentStop(h.Run), true
	case stop.Hook:
		return Stop(h.Run), true
	case precompact.Hook:
		return PreCompact(h.Run), true
	}
	return nil, false
}
