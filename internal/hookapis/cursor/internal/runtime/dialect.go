package runtime

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// Dialect is the name of the Cursor agent in --agent flags, targets and
// installed commands.
const Dialect = "cursor"

// ErrDecodePayload indicates JSON parsing of a hook payload failed. Every
// decode error of this agent wraps it.
var ErrDecodePayload = errors.New("cursor: decode payload")

// Codec wraps the decode errors of this agent. Event packages decode with it.
var Codec = common.NewCodec(Dialect, ErrDecodePayload)
