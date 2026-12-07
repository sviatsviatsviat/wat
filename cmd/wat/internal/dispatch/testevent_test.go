package dispatch

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type testEvent struct{ raw string }

func (testEvent) Target() common.Target { return common.Target{Event: testEventName} }
