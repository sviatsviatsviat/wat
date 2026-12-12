package consent

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/tools"
)

// CallOf returns what e does, or nil when no guard judges it: a tool other
// than Edit, Write and Bash, an edit without a path, or a path outside the
// absolute repository root. The error is read's. An Edit that carries the
// whole new file, as Copilot and Cursor send it, is judged like a Write.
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

func fileCall(root, cwd, tool, given, removed, added string) *Call {
	rel, ok := relative(root, cwd, given)
	if !ok {
		return nil
	}
	return &Call{Tool: tool, Path: rel, Removed: removed, Added: added}
}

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
