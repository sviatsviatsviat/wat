package consenttest

import "github.com/sviatsviatsviat/wat/internal/core/hooks"

// Env returns the hooks.Env of the guards' tests: its root is RepoRoot as an
// absolute path of the platform.
func Env() hooks.Env { return hooks.Env{Root: Abs(RepoRoot)} }
