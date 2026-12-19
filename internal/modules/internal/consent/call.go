package consent

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
)

// Call is the part of a tool call that a PreTool guard judges.
type Call struct {
	// Tool is portable.ToolEdit, portable.ToolWrite or portable.ToolBash.
	Tool string
	// Root is the absolute path of the work tree that holds the file an Edit or
	// Write changes. It is empty for a Bash call.
	Root string
	// Path is the slash-separated path, relative to Root, of the file an Edit or
	// Write changes. It is empty for a Bash call.
	Path string
	// Removed is the text the call replaces: an Edit's old string or the
	// replaced file; empty for Bash.
	Removed string
	// Added is the text the call writes. It is empty for a Bash call.
	Added string
	// Command is the shell command of a Bash call. It is empty otherwise.
	Command string
}

// ReadFunc returns the text of rel below root; a missing file is "" with a nil
// error.
type ReadFunc func(root, rel string) (string, error)

// ReadFile is the ReadFunc that reads the file system. It reads inside root
// only: a path that leaves it, through ".." or a symbolic link, is an error.
func ReadFile(root, rel string) (string, error) {
	r, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer func() { _ = r.Close() }()
	data, err := r.ReadFile(filepath.FromSlash(rel))
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return "", nil
	}
	return string(data), err
}
