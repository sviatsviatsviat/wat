package hooktest

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

type emptyEnv struct{}

// Root returns a fixed synthetic repository root.
func (emptyEnv) Root() string { return "/repo" }

// Settings returns nil: the module takes no settings.
func (emptyEnv) Settings() any { return nil }

// Checks returns no findings or error.
func (emptyEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }
