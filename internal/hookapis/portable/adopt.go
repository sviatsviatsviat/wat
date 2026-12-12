package portable

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func adopt[R any](build func(R) common.Hook, run R) (common.Hook, bool) {
	if build == nil {
		return nil, false
	}
	return build(run), true
}
