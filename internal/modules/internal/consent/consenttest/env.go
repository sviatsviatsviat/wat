package consenttest

// Env is the common.Env of the guards' tests: its root is RepoRoot.
type Env struct{}

// Root returns RepoRoot as an absolute path of the platform.
func (Env) Root() string { return Abs(RepoRoot) }
