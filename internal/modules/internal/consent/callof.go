package consent

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

// CallOf returns what e does, or nil when it is not a call a guard judges: a
// tool other than Edit, Write and Bash, an edit without a path, or a path
// outside root, which is the absolute path of the repository root. A relative
// path is resolved against the event's working directory, or root when it has
// none. The error is read's, for the file a Write or a whole-file Edit
// replaces.
//
// A Write has the current file as Removed and its content as Added. An Edit
// has its old and new strings, except one that carries the new content of the
// whole file, as Copilot and Cursor send it, which is judged like a Write.
// Edits that the portable tools model does not carry, such as the list of
// Claude's MultiEdit, are not seen here.
func CallOf(read ReadFunc, root string, e pretool.Event) (*Call, error) {
	if e.Tool == nil {
		return nil, nil
	}
	switch e.Tool.Name {
	case tools.ToolBash:
		return bashCall(e), nil
	case tools.ToolWrite:
		in, ok := e.Tool.Input.AsWrite()
		if !ok {
			return nil, nil
		}
		return replaceFile(read, root, fileCall(root, e.Cwd, tools.ToolWrite, in.Path, "", in.Content))
	case tools.ToolEdit:
		in, ok := e.Tool.Input.AsEdit()
		if !ok {
			return nil, nil
		}
		if in.Content != "" {
			return replaceFile(read, root, fileCall(root, e.Cwd, tools.ToolEdit, in.Path, "", in.Content))
		}
		return fileCall(root, e.Cwd, tools.ToolEdit, in.Path, in.OldString, in.NewString), nil
	}
	return nil, nil
}

// bashCall returns the shell call of e, or nil when no command is carried.
func bashCall(e pretool.Event) *Call {
	command := e.Tool.Shell
	if in, ok := e.Tool.Input.AsBash(); command == "" && ok {
		command = in.Command
	}
	if command == "" {
		return nil
	}
	return &Call{Tool: tools.ToolBash, Command: command}
}

// fileCall returns the call that replaces removed with added in the file at
// the path given, or nil when the path is empty or outside root.
func fileCall(root, cwd, tool, given, removed, added string) *Call {
	rel, ok := relative(root, cwd, given)
	if !ok {
		return nil
	}
	return &Call{Tool: tool, Path: rel, Removed: removed, Added: added}
}

// relative returns the slash-separated path of given below root, resolving a
// relative given against cwd, or root when cwd is empty. It reports false for
// an empty path and for one outside root.
func relative(root, cwd, given string) (string, bool) {
	if given == "" {
		return "", false
	}
	abs := given
	if !filepath.IsAbs(abs) {
		base := cwd
		if base == "" {
			base = root
		}
		abs = filepath.Join(base, abs)
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

// replaceFile sets the Removed text of c, which replaces a whole file, to the
// file's current text. A nil c stays nil.
func replaceFile(read ReadFunc, root string, c *Call) (*Call, error) {
	if c == nil {
		return nil, nil
	}
	text, err := read(root, c.Path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", c.Path, err)
	}
	c.Removed = text
	return c, nil
}
