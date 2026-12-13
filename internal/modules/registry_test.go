package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(nil)
	r.checks = append(r.checks, checksapi.New("gh", "x", "", nil))
	r.hooks = append(r.hooks, stubHook{})
	r.Checks()[0].Name = "changed"
	r.Hooks()[0] = nil
	if r.Checks()[0].Name != "gh.x" || r.Hooks()[0] == nil {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}
