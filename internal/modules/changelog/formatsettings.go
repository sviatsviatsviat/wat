package changelog

import (
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
)

var releaseHeading = regexp.MustCompile(`^\[(v?)(` + versionPattern + `)\] - \d{4}-\d{2}-\d{2}$`)

type formatSettings struct {
	Enabled       bool   `json:"enabled"`
	VersionSource string `json:"versionSource"`
	VPrefix       bool   `json:"vPrefix"`
}

func (s formatSettings) Validate() error {
	return settings.Field("versionSource", settings.OneOf(s.VersionSource, sourceNone, sourcePackageJSON, sourceGitTags))
}

func (s formatSettings) pattern() string {
	if s.VPrefix {
		return "[vX.Y.Z] - YYYY-MM-DD"
	}
	return "[X.Y.Z] - YYYY-MM-DD"
}

func (s formatSettings) version(title string) (string, bool) {
	m := releaseHeading.FindStringSubmatch(title)
	if m == nil || (m[1] == "v") != s.VPrefix {
		return "", false
	}
	return m[2], true
}
