package adapt_test

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type portable struct{}

func (portable) Target() common.Target {
	return common.Target{Agent: "portable", Event: "Fake"}
}
