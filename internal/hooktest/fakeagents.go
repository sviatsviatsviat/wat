package hooktest

import (
	"fmt"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// FakeAgents returns test agents "alpha", "beta" (fail-closed 2) and "gamma" (1),
// which adopt portable hooks as event "Stop" and keep flat hooks in <name>/hooks.json.
func FakeAgents() *common.Registry {
	var r common.Registry
	for _, a := range []struct {
		name           string
		failClosedExit int
	}{{"alpha", 2}, {"beta", 2}, {"gamma", 1}} {
		config := common.FlatHookConfig{File: fmt.Sprintf("%s/hooks.json", a.name)}
		r.Add(common.Agent{
			Name:           a.name,
			Manifest:       fakeManifest(a.name),
			FailClosedExit: a.failClosedExit,
			Config:         config,
		})
		r.AddDoctor(common.Doctor{Agent: a.name, Config: config})
	}
	return &r
}

type fakeManifest string

func (m fakeManifest) Adopt(h common.Hook) (common.Hook, bool) {
	// Only a portable hook has no targets yet.
	if h == nil || len(h.Targets()) > 0 {
		return nil, false
	}
	return Targeting{{Agent: string(m), Event: "Stop"}}, true
}
