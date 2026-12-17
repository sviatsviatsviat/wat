package subagentstop

import "github.com/sviatsviatsviat/wat/internal/hookapis/copilot/hooks/agent/agentstop"

// FollowUp forces another subagent turn with reason, by a "block" decision.
func FollowUp(reason string) *Output {
	return agentstop.FollowUp(reason)
}
