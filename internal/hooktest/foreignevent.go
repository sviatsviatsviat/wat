package hooktest

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type foreignEvent struct{}

func (foreignEvent) Target() common.Target { return common.Target{Event: "Foreign"} }
