package adapt_test

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type native struct {
	common.Event // The adapters only use Target on this fixture.
	skip         bool
}

func (native) Target() common.Target {
	return common.Target{Agent: "fake", Event: "Native"}
}
