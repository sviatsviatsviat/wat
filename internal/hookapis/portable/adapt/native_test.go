package adapt_test

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type native struct {
	common.Event
	skip bool
}

func (native) Target() common.Target {
	return common.Target{Agent: "fake", Event: "Native"}
}
