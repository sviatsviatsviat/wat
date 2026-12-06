package modules

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/module"
)

func TestAll_valid(t *testing.T) {
	if err := module.Validate(All()); err != nil {
		t.Fatalf("All() is not a valid module list: %v", err)
	}
}
