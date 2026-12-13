package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
)

func TestAdapterMissingConstructor(t *testing.T) {
	native, ok := (portable.Adapter{}).Adapt(pretool.Hook{})
	if native != nil || ok {
		t.Fatalf("Adapt() = (%v, %t), want (nil, false)", native, ok)
	}
}
