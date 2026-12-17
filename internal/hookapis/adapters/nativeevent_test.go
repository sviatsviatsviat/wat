package adapters_test

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type native struct {
	common.Event
	skip bool
}
