package taskcompleted

import "github.com/sviatsviatsviat/wat/internal/agent/claude"

// Output is the result for this Claude hook. A nil value leaves the decision
// to the host. An exit-2 block prevents marking the task completed.
type Output = claude.ExitBlockOutput
