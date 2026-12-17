package adapters_test

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/model"
)

type fakeEvent struct{}

func (fakeEvent) Target() common.Target {
	return common.Target{Agent: model.Dialect, Event: "Fake"}
}
