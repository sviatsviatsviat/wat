package hooktest

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// nativeCase is a native event, its Target and a payload that decodes with it.
type nativeCase struct {
	Target  common.Target
	Payload string
}

func (c nativeCase) name() string { return fmt.Sprintf("%s/%s", c.Target.Agent, c.Target.Event) }
