package modules

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

type stubManifest struct {
	agent  string
	events []string
}

func (m stubManifest) Adopt(h common.Hook) (common.Hook, bool) {
	stub, ok := h.(portableStub)
	if !ok {
		return nil, false
	}
	for _, e := range m.events {
		if e == stub.event {
			return stubHook{targets: []common.Target{{Agent: m.agent, Event: e}}}, true
		}
	}
	return nil, false
}
