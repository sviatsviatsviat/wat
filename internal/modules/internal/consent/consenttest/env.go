package consenttest

import (
	"context"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// Env is a common.Env whose root is RepoRoot and whose settings are Value.
type Env struct{ Value any }

// Root returns RepoRoot in the path form of the platform.
func (Env) Root() string { return filepath.FromSlash(RepoRoot) }

// Settings returns Value.
func (e Env) Settings() any { return e.Value }

// Checks returns no findings.
func (Env) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }
