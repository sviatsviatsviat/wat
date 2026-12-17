package consenttest

import "github.com/sviatsviatsviat/wat/internal/hookapis/common"

// Env returns the common.Env of the guards' tests: its root is RepoRoot as an
// absolute path of the platform.
func Env() common.Env { return common.Env{Root: Abs(RepoRoot)} }
