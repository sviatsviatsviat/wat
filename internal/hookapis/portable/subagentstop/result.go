package subagentstop

import "github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"

// Result is the response of a SubagentStop hook, the same as that of a Stop
// hook: a nil *Result means no opinion and writes nothing.
type Result = stop.Result

// FollowUp returns a Result that blocks the subagent's stop and gives it text
// as its next instruction.
func FollowUp(text string) *Result { return stop.FollowUp(text) }
