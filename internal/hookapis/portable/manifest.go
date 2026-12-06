package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttoolfailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/userprompt"
)

// Adapter contains the native hook constructors of an agent. Each constructor
// accepts the handler for the corresponding portable event. A nil constructor
// leaves that event unsupported.
type Adapter struct {
	SessionStart    func(sessionstart.Run) common.Hook
	SessionEnd      func(sessionend.Run) common.Hook
	UserPrompt      func(userprompt.Run) common.Hook
	PreCompact      func(precompact.Run) common.Hook
	PreTool         func(pretool.Run) common.Hook
	PostTool        func(posttool.Run) common.Hook
	PostToolFailure func(posttoolfailure.Run) common.Hook
	SubagentStart   func(subagentstart.Run) common.Hook
	SubagentStop    func(subagentstop.Run) common.Hook
	Stop            func(stop.Run) common.Hook
}

// Adopt builds the native hook that runs h and returns false for hooks the agent cannot adopt.
func (m Adapter) Adopt(h common.Hook) (common.Hook, bool) {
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

func adopt[R any](build func(R) common.Hook, run R) (common.Hook, bool) {
	if build == nil {
		return nil, false
	}
	return build(run), true
}
