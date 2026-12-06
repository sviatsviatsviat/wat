package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
)

func TestAdapterMissingConstructor(t *testing.T) {
	native, ok := (portable.Adapter{}).Adopt(pretool.Hook{})
	if native != nil || ok {
		t.Fatalf("Adopt() = (%v, %t), want (nil, false)", native, ok)
	}
}
