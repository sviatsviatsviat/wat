package dependencies

import (
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/consent"
)

// hooks returns the hooks of the dependencies module: the PreTool hook, with
// the module's settings s, its [hooks] table.
func hooks(s *settings) []common.Hook {
	return []common.Hook{pretool.Hook{Run: preToolRun(s, consent.ReadFile)}}
}
