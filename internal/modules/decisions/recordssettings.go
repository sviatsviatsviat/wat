package decisions

import (
	"errors"
	"path"
	"path/filepath"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type recordsSettings struct {
	Enabled bool   `json:"enabled"`
	Dir     string `json:"dir"`
}

func (s recordsSettings) Validate() error {
	return settings.Field("dir", checkDir(s.Dir))
}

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

func (s recordsSettings) dir() string {
	return path.Clean(filepath.ToSlash(s.Dir))
}
