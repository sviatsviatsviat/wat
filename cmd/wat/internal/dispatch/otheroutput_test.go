package dispatch

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

type otherOutput struct{ body string }

func (o otherOutput) IsZero() bool { return o.body == "" }

func (o otherOutput) Encode() ([]byte, int, error) { return []byte(o.body), 0, nil }

func (o otherOutput) Stop() bool { return false }

func (o otherOutput) Merge(common.Output) (common.Output, []string, error) {
	return nil, nil, fmt.Errorf("merge type mismatch: want otherOutput, got %T", o)
}
