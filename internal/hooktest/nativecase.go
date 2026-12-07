package hooktest

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// nativeCase is a native event, its Target and a payload that decodes with it.
type nativeCase struct {
	Target  common.Target
	Payload string
}

func (c nativeCase) name() string { return c.Target.Agent + "/" + c.Target.Event }
