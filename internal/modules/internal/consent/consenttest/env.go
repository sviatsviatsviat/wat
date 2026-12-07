package consenttest

import (
	"context"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Env is a common.Env whose root is RepoRoot and whose settings are Value.
type Env struct{ Value any }

// Root returns RepoRoot as an absolute path of the platform.
func (Env) Root() string { return Abs(RepoRoot) }

// Settings returns Value.
func (e Env) Settings() any { return e.Value }

// Checks returns no findings.
func (Env) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }
