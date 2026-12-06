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

// Adapter contains the native hook constructors of an agent. Each constructor
// accepts the handler for the corresponding portable event. A nil constructor
// leaves that event unsupported.
type Adapter struct {
	SessionStart    func(sessionstart.Run) module.Hook
	SessionEnd      func(sessionend.Run) module.Hook
	UserPrompt      func(userprompt.Run) module.Hook
	PreCompact      func(precompact.Run) module.Hook
	PreTool         func(pretool.Run) module.Hook
	PostTool        func(posttool.Run) module.Hook
	PostToolFailure func(posttoolfailure.Run) module.Hook
	SubagentStart   func(subagentstart.Run) module.Hook
	SubagentStop    func(subagentstop.Run) module.Hook
	Stop            func(stop.Run) module.Hook
}

// Adopt builds the native hook that runs h and returns false for hooks the agent cannot adopt.
func (m Adapter) Adopt(h module.Hook) (module.Hook, bool) {
	switch h := h.(type) {
	case sessionstart.Hook:
		return adopt(m.SessionStart, h.Run)
	case sessionend.Hook:
		return adopt(m.SessionEnd, h.Run)
	case userprompt.Hook:
		return adopt(m.UserPrompt, h.Run)
	case pretool.Hook:
		return adopt(m.PreTool, h.Run)
	case posttool.Hook:
		return adopt(m.PostTool, h.Run)
	case posttoolfailure.Hook:
		return adopt(m.PostToolFailure, h.Run)
	case subagentstart.Hook:
		return adopt(m.SubagentStart, h.Run)
	case subagentstop.Hook:
		return adopt(m.SubagentStop, h.Run)
	case stop.Hook:
		return adopt(m.Stop, h.Run)
	case precompact.Hook:
		return adopt(m.PreCompact, h.Run)
	}
	return nil, false
}

func adopt[R any](build func(R) module.Hook, run R) (module.Hook, bool) {
	if build == nil {
		return nil, false
	}
	return build(run), true
}
