package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(nil, nil)
	r.checks = append(r.checks, checks.New("gh", "x", "", nil))
	r.hooks["alpha"] = []common.Hook{{Target: common.Target{Event: "Stop"}}}
	r.Checks()[0].Name = "changed"
	r.Hooks()["alpha"][0] = common.Hook{}
	delete(r.Hooks(), "alpha")
	if r.Checks()[0].Name != "gh.x" || len(r.Hooks()["alpha"]) != 1 || r.Hooks()["alpha"][0].Target.Event != "Stop" {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}
