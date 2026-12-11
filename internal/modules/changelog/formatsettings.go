package changelog

import (
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// releaseHeading matches the title of a release section, "[X.Y.Z] - YYYY-MM-DD"
// with an optional "v" before the version, and captures the "v" and the
// version.
var releaseHeading = regexp.MustCompile(`^\[(v?)(` + versionPattern + `)\] - \d{4}-\d{2}-\d{2}$`)

// formatSettings are the settings of the format check.
type formatSettings struct {
	// VersionSource names what the changelog's releases must also agree with:
	// sourceNone, sourcePackageJSON or sourceGitTags.
	VersionSource string `json:"version-source"`
	// VPrefix reports whether release headings write the version with a "v",
	// as in "## [v1.2.3] - 2026-01-02". False means no "v".
	VPrefix bool `json:"v-prefix"`
}

// defaultFormatSettings returns the settings of a repository that configures
// nothing: the format only, with no "v" before the version.
func defaultFormatSettings() formatSettings {
	return formatSettings{VersionSource: sourceNone}
}

// Validate rejects a version-source that is none of the three.
func (s formatSettings) Validate() error {
	return setting.Field("version-source", setting.OneOf(s.VersionSource, sourceNone, sourcePackageJSON, sourceGitTags))
}

// pattern returns the release heading, without "## ", that s accepts.
func (s formatSettings) pattern() string {
	if s.VPrefix {
		return "[vX.Y.Z] - YYYY-MM-DD"
	}
	return "[X.Y.Z] - YYYY-MM-DD"
}

// version returns the version, without the "v", of the section titled title,
// and false when the title is not a release heading in the form s.VPrefix
// asks for.
func (s formatSettings) version(title string) (string, bool) {
	m := releaseHeading.FindStringSubmatch(title)
	if m == nil || (m[1] == "v") != s.VPrefix {
		return "", false
	}
	return m[2], true
}
