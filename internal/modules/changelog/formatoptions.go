package changelog

import (
	"fmt"
	"regexp"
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

// formatOptions are the options of the format check.
type formatOptions struct {
	// VersionSource names what the changelog's releases must also agree with:
	// sourceNone, sourcePackageJSON or sourceGitTags.
	VersionSource string `toml:"version-source" doc:"What the releases must also agree with: \"none\" checks only the format, \"package-json\" requires the version of package.json to equal the newest release, \"git-tags\" requires a release section for every vX.Y.Z tag reachable from HEAD."`
	// VPrefix reports whether release headings write the version with a "v",
	// as in "## [v1.2.3] - 2026-01-02". False means no "v".
	VPrefix bool `toml:"v-prefix" doc:"Write release headings as \"## [vX.Y.Z] - YYYY-MM-DD\" instead of \"## [X.Y.Z] - YYYY-MM-DD\"."`
}

// newFormatOptions returns the options of the format check at their defaults.
func newFormatOptions() any {
	return &formatOptions{VersionSource: sourceNone}
}

// Validate reports a version-source that the format check does not know.
func (o *formatOptions) Validate() error {
	switch o.VersionSource {
	case sourceNone, sourcePackageJSON, sourceGitTags:
		return nil
	}
	return fmt.Errorf("version-source must be %q, %q or %q, not %q", sourceNone, sourcePackageJSON, sourceGitTags, o.VersionSource)
}

// pattern returns the release heading, without "## ", that o accepts.
func (o *formatOptions) pattern() string {
	if o.VPrefix {
		return "[vX.Y.Z] - YYYY-MM-DD"
	}
	return "[X.Y.Z] - YYYY-MM-DD"
}

// version returns the version, without the "v", of the section titled title,
// and false when the title is not a release heading in the form o.VPrefix
// asks for.
func (o *formatOptions) version(title string) (string, bool) {
	m := releaseHeading.FindStringSubmatch(title)
	if m == nil || (m[1] == "v") != o.VPrefix {
		return "", false
	}
	return m[2], true
}
