package consent

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/agents/portable"
	"github.com/sviatsviatsviat/wat/internal/core/hooks"
)

// CallOf returns what e does, or nil outside the work tree env.WorkTree gives
// for the file's directory, else env.Root. The error is the lookup's or read's.
func CallOf(ctx context.Context, read ReadFunc, env hooks.Env, e portable.PreToolEvent) (*Call, error) {
	if e.Tool == nil {
		return nil, nil
	}
	switch e.Tool.Name {
	case portable.ToolBash:
		return bashCall(e), nil
	case portable.ToolWrite:
		in, ok := e.Tool.Input.AsWrite()
		if !ok {
			return nil, nil
		}
		c, err := fileCall(ctx, env, e.Cwd, portable.ToolWrite, in.Path, "", in.Content)
		return replaceFile(read, c, err)
	case portable.ToolEdit:
		in, ok := e.Tool.Input.AsEdit()
		if !ok {
			return nil, nil
		}
		if in.Content != "" {
			c, err := fileCall(ctx, env, e.Cwd, portable.ToolEdit, in.Path, "", in.Content)
			return replaceFile(read, c, err)
		}
		return fileCall(ctx, env, e.Cwd, portable.ToolEdit, in.Path, in.OldString, in.NewString)
	}
	return nil, nil
}

func bashCall(e portable.PreToolEvent) *Call {
	command := e.Tool.Shell
	if in, ok := e.Tool.Input.AsBash(); command == "" && ok {
		command = in.Command
	}
	if command == "" {
		return nil
	}
	return &Call{Tool: portable.ToolBash, Command: command}
}

func fileCall(ctx context.Context, env hooks.Env, cwd, tool, given, removed, added string) (*Call, error) {
	if given == "" {
		return nil, nil
	}
	abs := given
	if !filepath.IsAbs(abs) {
		base := cwd
		if base == "" {
			base = env.Root
		}
		abs = filepath.Join(base, abs)
	}
	root := env.Root
	if env.WorkTree != nil {
		top, err := env.WorkTree(ctx, filepath.Dir(abs))
		if err != nil {
			return nil, fmt.Errorf("work tree of %s: %w", abs, err)
		}
		if top != "" {
			root = top
		}
	}
	rel, ok := relative(root, abs)
	if !ok {
		return nil, nil
	}
	return &Call{Tool: tool, Root: root, Path: rel, Removed: removed, Added: added}, nil
}

func relative(root, abs string) (string, bool) {
	rel, err := filepath.Rel(root, abs)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	return filepath.ToSlash(rel), true
}

func replaceFile(read ReadFunc, c *Call, err error) (*Call, error) {
	if c == nil || err != nil {
		return nil, err
	}
	text, err := read(c.Root, c.Path)
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", c.Path, err)
	}
	c.Removed = text
	return c, nil
}
