package changelog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// checkFormat reports where CHANGELOG.md departs from Keep a Changelog 1.1.0
// and, as version-source asks, where it disagrees with package.json or the git
// tags. A missing CHANGELOG.md is a finding, not an error.
func checkFormat(ctx context.Context, repo *checksapi.Repo, opts *formatSettings) error {
	data, err := fs.ReadFile(repo.FS, changelogFile)
	if errors.Is(err, fs.ErrNotExist) {
		repo.Fail(changelogFile, "is missing")
		return nil
	}
	if err != nil {
		return err
	}
	sections := parseSections(string(data))
	if len(sections) == 0 || sections[0].title != unreleased {
		repo.Fail(changelogFile, fmt.Sprintf(`the first section must be "## %s"`, unreleased))
	}
	releases := checkSections(repo, opts, sections)

	switch opts.VersionSource {
	case sourcePackageJSON:
		// Before the first release there is no version to agree with.
		if len(releases) > 0 {
			return checkPackageVersion(repo, releases[0])
		}
	case sourceGitTags:
		return checkTags(ctx, repo, releases)
	}
	return nil
}

const changelogFile = "CHANGELOG.md"

const unreleased = "[Unreleased]"

const packageFile = "package.json"

// checkPackageVersion reports a package.json whose version is not newest, the
// version of the newest release. A package.json that is missing or not JSON is
// an error: the option asked for a comparison that cannot be made.
func checkPackageVersion(repo *checksapi.Repo, newest string) error {
	data, err := fs.ReadFile(repo.FS, packageFile)
	if err != nil {
		return err
	}
	var pkg struct {
		Version string `json:"version"`
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return fmt.Errorf("%s: %w", packageFile, err)
	}
	switch {
	case pkg.Version == "":
		repo.Fail(packageFile, `has no "version"`)
	case pkg.Version != newest:
		repo.Fail(packageFile, fmt.Sprintf("version %s must equal the newest release %s of %s", pkg.Version, newest, changelogFile))
	}
	return nil
}

// checkTags reports each tag reachable from HEAD that names a release,
// "vX.Y.Z" or "vX.Y.Z-pre", and is not among releases. A release without a tag
// passes, because a release is tagged after the commit that writes its
// section.
func checkTags(ctx context.Context, repo *checksapi.Repo, releases []string) error {
	tags, err := repo.Tags(ctx)
	if err != nil {
		return err
	}
	for _, tag := range tags {
		if m := tagName.FindStringSubmatch(tag); m != nil && !slices.Contains(releases, m[1]) {
			repo.Fail(changelogFile, fmt.Sprintf("tag %s has no release section", tag))
		}
	}
	return nil
}

// tagName matches a tag that names a release and captures its version.
var tagName = regexp.MustCompile(`^v(` + versionPattern + `)$`)

// Values of the version-source option.
const (
	sourceNone        = "none"
	sourcePackageJSON = "package-json"
	sourceGitTags     = "git-tags"
)

// versionPattern matches a version "X.Y.Z" or "X.Y.Z-pre" without a prefix.
const versionPattern = `\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?`

// section is one "## " section of a changelog.
type section struct {
	// title is the heading text after "## ", trimmed.
	title string
	// line is the 1-based line number of the heading.
	line int
	// kinds are the trimmed texts of the section's "### " headings, in order.
	kinds []string
	// hasEntry reports whether the section lists a "- ", "* " or "+ " item.
	hasEntry bool
}
