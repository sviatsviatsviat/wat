package changelog

import (
	"regexp"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Values of the version-source option.
const (
	sourceNone        = "none"
	sourcePackageJSON = "package-json"
	sourceGitTags     = "git-tags"
)

// versionPattern matches a version "X.Y.Z" or "X.Y.Z-pre" without a prefix.
const versionPattern = `\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?`

// releaseHeading matches the title of a release section, "[X.Y.Z] - YYYY-MM-DD"
// with an optional "v" before the version, and captures the "v" and the
// version.
var releaseHeading = regexp.MustCompile(`^\[(v?)(` + versionPattern + `)\] - \d{4}-\d{2}-\d{2}$`)

// formatSettings are the settings of the format check.
type formatSettings struct {
	// VersionSource names what the changelog's releases must also agree with:
	// sourceNone, sourcePackageJSON or sourceGitTags.
	VersionSource string
	// VPrefix reports whether release headings write the version with a "v",
	// as in "## [v1.2.3] - 2026-01-02". False means no "v".
	VPrefix bool
}

// Bind declares the keys of the format check's table.
func (s *formatSettings) Bind(b *setting.Binder) {
	b.Enum("version-source", &s.VersionSource, sourceNone, `What the releases must also agree with: "none" checks only the format, "package-json" requires the version of package.json to equal the newest release, "git-tags" requires a release section for every vX.Y.Z tag reachable from HEAD.`, sourceNone, sourcePackageJSON, sourceGitTags)
	b.Bool("v-prefix", &s.VPrefix, false, `Write release headings as "## [vX.Y.Z] - YYYY-MM-DD" instead of "## [X.Y.Z] - YYYY-MM-DD".`)
}

// pattern returns the release heading, without "## ", that s accepts.
func (s *formatSettings) pattern() string {
	if s.VPrefix {
		return "[vX.Y.Z] - YYYY-MM-DD"
	}
	return "[X.Y.Z] - YYYY-MM-DD"
}

// version returns the version, without the "v", of the section titled title,
// and false when the title is not a release heading in the form s.VPrefix
// asks for.
func (s *formatSettings) version(title string) (string, bool) {
	m := releaseHeading.FindStringSubmatch(title)
	if m == nil || (m[1] == "v") != s.VPrefix {
		return "", false
	}
	return m[2], true
}
