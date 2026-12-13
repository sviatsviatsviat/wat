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
	Deps `kong:"-"`
}

// New returns the command that writes the project's effective settings to deps.ConfigPath.
func New(deps Deps) Cmd {
	return Cmd{Deps: deps}
}

// Run writes the configuration to ConfigPath. It returns nil on success
// or a shared.Status of 3 on failure.
func (c Cmd) Run() error {
	content, err := c.EncodeConfig()
	if err == nil {
		err = writeConfig(content, c.Deps, c.Stdout)
	}
	if err != nil {
		_, _ = fmt.Fprintf(c.Stderr, "wat init: %v\n", err)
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
	path := deps.ConfigPath
	existed, err := pathExists(path, deps)
	if err != nil {
		return err
	}
	if err := deps.WriteFile(path, content, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	verb := "created"
	if existed {
		verb = "updated"
	}
	_, _ = fmt.Fprintf(out, "%s %s\n", verb, path)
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
