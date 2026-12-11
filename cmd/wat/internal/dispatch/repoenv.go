package dispatch

// repoEnv is the common.Env that Run gives every hook: the repository it
// guards. A hook's settings are not part of it; its module bound them when it
// built the hook.
type repoEnv struct {
	root string
}

// Root returns the absolute path of the directory that contains .wat.json.
func (e repoEnv) Root() string { return e.root }
