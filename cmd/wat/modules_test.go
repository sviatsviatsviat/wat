package main

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"
)

func TestCompiledModules_valid(t *testing.T) {
	if err := modules.Validate(compiledModules()); err != nil {
		t.Fatalf("compiledModules() is not a valid module list: %v", err)
	}
}
