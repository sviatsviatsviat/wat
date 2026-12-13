package modules

import (
	"reflect"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

func TestRegistry_addHook_keepsTheModuleName(t *testing.T) {
	r := NewRegistry(nil)
	r.addHook("gh", stubHook{})
	r.addHook("ci", stubHook{})

	want := []common.Hook{
		common.ModuleHook{Module: "gh", Hook: stubHook{}},
		common.ModuleHook{Module: "ci", Hook: stubHook{}},
	}
	if got := r.Hooks(); !reflect.DeepEqual(got, want) {
		t.Fatalf("Hooks = %#v, want %#v", got, want)
	}
}

func TestRegistry_returnsCopies(t *testing.T) {
	r := NewRegistry(nil)
	r.checks = append(r.checks, checksapi.New("gh", "x", "", nil))
	r.addHook("gh", stubHook{})
	r.Checks()[0].Name = "changed"
	r.Hooks()[0] = nil
	if r.Checks()[0].Name != "gh.x" || r.Hooks()[0] == nil {
		t.Fatal("a caller's change to its copy reached the Registry")
	}
}
