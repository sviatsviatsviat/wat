package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/hooks"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(nil, nil)
	r.checks = append(r.checks, checks.New("gh", "x", "", nil))
	r.hooks["alpha"] = []hooks.Hook{{Target: hooks.Target{Agent: "alpha", Event: "Stop"}}}
	r.Checks()[0].Name = "changed"
	r.Hooks("alpha")[0] = hooks.Hook{}
	if r.Checks()[0].Name != "gh.x" || len(r.Hooks("alpha")) != 1 || r.Hooks("alpha")[0].Target.Event != "Stop" {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}
