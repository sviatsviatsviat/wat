package runtime

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Dialect is the name of the Claude Code agent in --agent flags, targets and
// installed commands.
const Dialect = "claude"

var errDecodePayload = errors.New("claude: decode payload")

// Codec wraps the decode errors of this agent. Event packages decode with it.
var Codec = common.NewCodec(Dialect, errDecodePayload)
