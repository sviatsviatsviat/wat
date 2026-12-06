package decisions

import (
	"errors"
	"path"
	"path/filepath"
	"strings"
)

// defaultDir is the default of the dir option of the records check.
const defaultDir = "docs/decisions"

// recordsOptions are the options of the records check.
type recordsOptions struct {
	// Dir is the directory that holds the decision records: slash-separated,
	// relative to the repository root and inside it.
	Dir string `toml:"dir" doc:"The directory that holds the decision records, relative to the repository root."`
}

// newRecordsOptions returns the options of the records check at their
// defaults.
func newRecordsOptions() any {
	return &recordsOptions{Dir: defaultDir}
}

// Validate reports a dir that is empty, the repository root itself, absolute
// or outside the repository.
func (o *recordsOptions) Validate() error {
	dir := filepath.ToSlash(o.Dir)
	switch clean := path.Clean(dir); {
	case o.Dir == "":
		return errors.New("dir must not be empty")
	case path.IsAbs(dir) || filepath.IsAbs(o.Dir) || filepath.VolumeName(o.Dir) != "":
		return errors.New("dir must be relative to the repository root")
	case clean == ".." || strings.HasPrefix(clean, "../"):
		return errors.New("dir must stay inside the repository")
	case clean == ".":
		return errors.New("dir must be a subdirectory of the repository")
	}
	return nil
}

// dir returns Dir cleaned, with no trailing slash.
func (o *recordsOptions) dir() string {
	return path.Clean(filepath.ToSlash(o.Dir))
}
