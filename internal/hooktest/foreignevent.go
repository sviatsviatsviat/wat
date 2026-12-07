package hooktest

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type foreignEvent struct{}

// Target returns a target no agent has.
func (foreignEvent) Target() common.Target { return common.Target{Event: "Foreign"} }
