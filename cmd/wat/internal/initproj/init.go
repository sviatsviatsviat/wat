package initproj

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
)

// Init writes content to .wat.json in the working directory, replacing an
// existing file. The caller has already validated an existing file.
func Init(content []byte, deps Deps, out io.Writer) error {
	existed, err := pathExists(config.FileName, deps)
	if err != nil {
		return err
	}
	if err := deps.WriteFile(config.FileName, content, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", config.FileName, err)
	}
	verb := "created"
	if existed {
		verb = "updated"
	}
	_, _ = fmt.Fprintf(out, "%s %s\n", verb, config.FileName)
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
