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
	// Tool is tools.ToolEdit, tools.ToolWrite or tools.ToolBash.
	Tool string
	// Path is the slash-separated path, relative to the repository root, of the
	// file an Edit or Write changes. It is empty for a Bash call.
	Path string
	// Removed is the text the call replaces: the old string of an Edit, or the
	// current file when the call replaces the whole file (empty for a file
	// that does not exist yet). It is empty for a Bash call.
	Removed string
	// Added is the text the call writes. It is empty for a Bash call.
	Added string
	// Command is the shell command of a Bash call. It is empty otherwise.
	Command string
}

// ReadFunc returns the current text of the file at the slash-separated path
// rel below the directory root. A file that does not exist is not an error: it
// has no text, so the result is "" and nil.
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
