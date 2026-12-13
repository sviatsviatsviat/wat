package hooktest

import (
	"fmt"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// FakeAgents returns test agents "alpha", "beta" and "gamma", which adopt
// portable hooks as event "Stop" and keep flat hooks in <name>/hooks.json.
func FakeAgents() *common.Registry {
	var r common.Registry
	for _, name := range []string{"alpha", "beta", "gamma"} {
		r.Register(common.Agent{
			Name:     name,
			Manifest: fakeManifest(name),
			Config:   common.FlatHookConfig{File: fmt.Sprintf("%s/hooks.json", name)},
		}, 0, nil)
	}
	return &r
}

type fakeManifest string

func (m fakeManifest) Adopt(h common.Hook) (common.Hook, bool) {
	if h == nil {
		return nil, false
	}
	targets := h.Targets()
	// Only a portable hook has no targets.
	if len(targets) == 0 {
		return Targeting{{Agent: string(m), Event: "Stop"}}, true
	}
	own := slices.DeleteFunc(slices.Clone(targets), func(t common.Target) bool { return t.Agent != string(m) })
	if len(own) == 0 {
		return nil, false
	}
	return Targeting(own), true
}
