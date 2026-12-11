package decisions

import (
	"errors"
	"path"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// recordsSettings are the settings of the records check.
type recordsSettings struct {
	// Dir is the directory that holds the decision records: slash-separated,
	// relative to the repository root and inside it.
	Dir string `json:"dir"`
}

// Validate rejects a dir that is empty, the repository root itself, absolute
// or outside the repository.
func (s recordsSettings) Validate() error {
	return setting.Field("dir", checkDir(s.Dir))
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
func (s recordsSettings) dir() string {
	return path.Clean(filepath.ToSlash(s.Dir))
}
