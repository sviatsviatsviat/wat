package agentcontext

import (
	"path"
	"path/filepath"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

type skillsSettings struct {
	Enabled bool     `json:"enabled"`
	Dirs    []string `json:"dirs"`
}

func (s skillsSettings) Validate() error {
	return settings.Field("dirs", settings.Each(s.Dirs, settings.RepoDir))
}

func (s skillsSettings) dirs() []string {
	out := make([]string, len(s.Dirs))
	for i, d := range s.Dirs {
		out[i] = path.Clean(filepath.ToSlash(d))
	}
	return out
}
