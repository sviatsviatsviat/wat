package decisions

import (
	"path"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type recordsSettings struct {
	Enabled bool   `json:"enabled"`
	Dir     string `json:"dir"`
}

func (s recordsSettings) Validate() error {
	return settings.Field("dir", settings.RepoDir(s.Dir))
}

func (s recordsSettings) dir() string {
	return path.Clean(filepath.ToSlash(s.Dir))
}
