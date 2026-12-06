package main

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/module"
)

func TestCompiledModules_valid(t *testing.T) {
	if err := module.Validate(compiledModules()); err != nil {
		t.Fatalf("compiledModules() is not a valid module list: %v", err)
	}
}
