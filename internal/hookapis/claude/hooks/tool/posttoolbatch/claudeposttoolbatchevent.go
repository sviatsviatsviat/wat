package posttoolbatch

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/claude/internal/runtime"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type claudePostToolBatchEvent struct{}

// Target describes the native event without inspecting a decoded payload.
func (claudePostToolBatchEvent) Target() common.Target {
	return runtime.Codec.Target(hookEventName, decode)
}
