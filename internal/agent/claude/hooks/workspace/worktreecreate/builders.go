package worktreecreate

// Path returns a worktree-path result for command-hook stdout.
func Path(path string) Output {
	return output{worktreePath: path}
}
