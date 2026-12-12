package initcmd

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/shared"
)

// Cmd is the wat init command. New builds one.
type Cmd struct {
	deps    Deps
	project shared.Project
	stdout  io.Writer
	stderr  io.Writer
}

// New returns the command that writes the effective settings of project to
// .wat.json.
func New(deps Deps, project shared.Project, stdout, stderr io.Writer) Cmd {
	return Cmd{deps: deps, project: project, stdout: stdout, stderr: stderr}
}

// Run writes .wat.json. It returns nil, or a shared.Status of 3 when the
// existing file is invalid or the file cannot be written.
func (c Cmd) Run() error {
	if c.project.Err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat init: %v\n", c.project.Err)
		return shared.Status(shared.ExitRuntimeFailure)
	}
	content, err := c.project.EncodeConfig()
	if err == nil {
		err = writeConfig(content, c.deps, c.stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintf(c.stderr, "wat init: %v\n", err)
		return shared.Status(shared.ExitRuntimeFailure)
	}
	return nil
}

const help = `Write .wat.json in the current directory with the effective
settings of every module compiled into wat: every module's "enabled" key, each of its checks with its
"enabled" key and options, and the settings its hooks share, each at its default or, when the file
already exists, at the value the file sets.

A new file holds the defaults. An existing file is rewritten with its values kept and the modules,
checks and options it lacks added at their defaults; its formatting is replaced. An invalid file is reported and left untouched, with exit code 3.

Prints "created .wat.json" or "updated .wat.json" on stdout. Safe to re-run.`

// Help returns the long help of wat init, which Kong prints.
func (Cmd) Help() string { return help }

func writeConfig(content []byte, deps Deps, out io.Writer) error {
	existed, err := pathExists(shared.WatFile, deps)
	if err != nil {
		return err
	}
	if err := deps.WriteFile(shared.WatFile, content, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", shared.WatFile, err)
	}
	verb := "created"
	if existed {
		verb = "updated"
	}
	_, _ = fmt.Fprintf(out, "%s %s\n", verb, shared.WatFile)
	return nil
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
