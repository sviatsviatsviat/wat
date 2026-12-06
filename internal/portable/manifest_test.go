package portable_test

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/portable"
	"github.com/sviatsviatsviat/wat/internal/portable/pretool"
)

func TestAdapterMissingConstructor(t *testing.T) {
	native, ok := (portable.Adapter{}).Adopt(pretool.Hook{})
	if native != nil || ok {
		t.Fatalf("Adopt() = (%v, %t), want (nil, false)", native, ok)
	}
}
