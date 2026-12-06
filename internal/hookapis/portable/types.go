package portable

import "github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"

// Envelope carries the agent, native event name, session, working directory
// and transcript path shared by every portable event. The portable event
// packages (pretool, stop and the others) embed it in their Event.
type Envelope = model.Envelope

// Lifecycle describes session start and end events.
type Lifecycle = model.Lifecycle

// TurnEnd describes the end of an agent turn in a Stop or SubagentStop event.
type TurnEnd = model.TurnEnd

// Subagent describes the subagent a start or stop event refers to.
type Subagent = model.Subagent

// CompactInfo describes a context compaction in a PreCompact event.
type CompactInfo = model.CompactInfo
