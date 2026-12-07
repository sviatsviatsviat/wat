package decisions

import (
	"errors"
	"path"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// defaultDir is the default of the dir setting of the records check.
const defaultDir = "docs/decisions"

// recordsSettings are the settings of the records check.
type recordsSettings struct {
	// Dir is the directory that holds the decision records: slash-separated,
	// relative to the repository root and inside it.
	Dir string
}

// Bind declares the keys of the records check's table.
func (s *recordsSettings) Bind(b *setting.Binder) {
	b.String("dir", &s.Dir, defaultDir, "The directory that holds the decision records, relative to the repository root.", checkDir)
}

// checkDir rejects a dir that is empty, the repository root itself, absolute
// or outside the repository.
func checkDir(dir string) error {
	slash := filepath.ToSlash(dir)
	switch clean := path.Clean(slash); {
	case dir == "":
		return errors.New("must not be empty")
	case path.IsAbs(slash) || filepath.IsAbs(dir) || filepath.VolumeName(dir) != "":
		return errors.New("must be relative to the repository root")
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return errors.New("must stay inside the repository")
	case clean == ".":
		return errors.New("must be a subdirectory of the repository")
	}
	return nil
}

// dir returns Dir cleaned, with no trailing slash.
func (s *recordsSettings) dir() string {
	return path.Clean(filepath.ToSlash(s.Dir))
}
