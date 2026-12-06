package branch

// Change is one file the branch changed since it left the base: committed,
// edited but uncommitted, or untracked and not ignored.
type Change struct {
	// Path is the file's path relative to the Git root, with "/" separators.
	Path string
	// Old is the file's text at the merge base. It is empty when OldExists is
	// false or the file was empty.
	Old string
	// New is the file's text in the checkout now. It is empty when NewExists
	// is false or the file is empty. For a symbolic link it is the link's
	// target, as git stores it.
	New string
	// OldExists reports whether the merge base had the file. It is false for a
	// file the branch added.
	OldExists bool
	// NewExists reports whether the checkout has the file. It is false for a
	// file the branch deleted.
	NewExists bool
}
