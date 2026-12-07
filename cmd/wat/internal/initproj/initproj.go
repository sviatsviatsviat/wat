package initproj

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/cmd/wat/internal/project"
)

// Deps holds injectable file system dependencies for Init.
type Deps struct {
	// Stat reports on a path, as os.Stat does.
	Stat func(string) (os.FileInfo, error)
	// MkdirAll creates a directory and its parents, as os.MkdirAll does.
	MkdirAll func(string, os.FileMode) error
	// WriteFile writes a file, as os.WriteFile does.
	WriteFile func(string, []byte, os.FileMode) error
}

// DefaultDeps returns production dependencies backed by the OS.
func DefaultDeps() Deps {
	return Deps{Stat: os.Stat, MkdirAll: os.MkdirAll, WriteFile: os.WriteFile}
}

// Init creates root/.wat/ when it is missing and, for every module in mods, a
// .wat/<module>.toml that enables every check and hook of the module. A file that
// already exists is never read or overwritten, so a repository's edits survive
// a re-run. Init reports each path it created or kept on out, in module order,
// and stops at the first error.
func Init(root string, mods []modules.Module, deps Deps, out io.Writer) error {
	if err := modules.Validate(mods); err != nil {
		return fmt.Errorf("invalid module list: %w", err)
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return fmt.Errorf("resolve path: %w", err)
	}

	watDir := project.Dir(absRoot)
	created, err := ensureDir(watDir, deps)
	if err != nil {
		return err
	}
	report(out, created, project.DirName+"/")

	for _, m := range mods {
		name := m.Name + config.Ext
		path := filepath.Join(watDir, name)
		exists, err := pathExists(path, deps)
		if err != nil {
			return err
		}
		if !exists {
			content, err := Template(m)
			if err != nil {
				return fmt.Errorf("template for module %s: %w", m.Name, err)
			}
			if err := deps.WriteFile(path, []byte(content), 0o644); err != nil {
				return fmt.Errorf("write %s: %w", path, err)
			}
		}
		report(out, !exists, project.DirName+"/"+name)
	}
	return nil
}

// Template returns the content of the .wat/<module>.toml that Init writes for
// m: a header naming the module and, for every check in the module's order,
// its summary as a comment above a table that enables it and sets each setting
// of the check at its default, after the setting's description as a comment. A
// module with Settings then gets a [hooks] table that sets each setting the
// same way, with each setting that defaults to a non-empty array of tables
// written last, as one [[hooks.<key>]] block for each element; a module without
// gets none. The error is non-nil when a check's settings or the module's
// settings cannot be written (setting.Write, config.Render).
func Template(m modules.Module) (string, error) {
	var b strings.Builder
	b.WriteString("# " + m.Name)
	if m.Summary != "" {
		b.WriteString(": " + oneLine(m.Summary))
	}
	b.WriteString("\n#\n# This file's presence enables the module and its hooks. A check without a table\n# here is off; set enabled = false to switch one off.\n")
	for _, c := range m.Checks {
		b.WriteString("\n")
		if c.Summary != "" {
			b.WriteString("# " + oneLine(c.Summary) + "\n")
		}
		b.WriteString("[checks." + c.Name + "]\nenabled = true\n")
		s, _ := c.Instance()
		keys, err := render("check "+c.Name, "checks."+c.Name, s)
		if err != nil {
			return "", err
		}
		b.WriteString(keys)
	}
	if m.Settings != nil {
		keys, err := render("module "+m.Name, "hooks", m.Settings())
		if err != nil {
			return "", err
		}
		b.WriteString("\n# Settings that all of the module's hooks share.\n[hooks]\n" + keys)
	}
	return b.String(), nil
}

// render returns the TOML of the settings s, at their defaults, of the table
// named table. It is empty when s is nil, a check without settings. what names
// the owner in an error.
func render(what, table string, s setting.Settings) (string, error) {
	if s == nil {
		return "", nil
	}
	doc, err := setting.Write(s)
	if err != nil {
		return "", fmt.Errorf("%s settings: %w", what, err)
	}
	out, err := config.Render(table, doc)
	if err != nil {
		return "", fmt.Errorf("%s settings: %w", what, err)
	}
	return out, nil
}

// oneLine keeps a summary on one comment line, so that it cannot end the
// comment and leave text that is not TOML.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func ensureDir(dir string, deps Deps) (created bool, err error) {
	info, err := deps.Stat(dir)
	switch {
	case err == nil && info.IsDir():
		return false, nil
	case err == nil:
		return false, fmt.Errorf("%s exists and is not a directory", dir)
	case !errors.Is(err, os.ErrNotExist):
		return false, fmt.Errorf("stat %s: %w", dir, err)
	}
	if err := deps.MkdirAll(dir, 0o755); err != nil {
		return false, fmt.Errorf("create %s: %w", dir, err)
	}
	return true, nil
}

func pathExists(path string, deps Deps) (bool, error) {
	_, err := deps.Stat(path)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, os.ErrNotExist):
		return false, nil
	}
	return false, fmt.Errorf("stat %s: %w", path, err)
}

func report(out io.Writer, created bool, path string) {
	verb := "kept"
	if created {
		verb = "created"
	}
	_, _ = fmt.Fprintf(out, "%s %s\n", verb, path)
}
