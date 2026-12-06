package changelog

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const (
	changelogFile = "CHANGELOG.md"
	packageFile   = "package.json"
	unreleased    = "[Unreleased]"
)

// kinds are the "### " headings that Keep a Changelog 1.1.0 defines.
var kinds = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

// tagName matches a tag that names a release and captures its version.
var tagName = regexp.MustCompile(`^v(` + versionPattern + `)$`)

// Checks returns the checks of the changelog module, in the order they run.
func Checks() []checksapi.Check {
	return []checksapi.Check{{
		Name:    "format",
		Summary: "CHANGELOG.md follows Keep a Changelog 1.1.0: [Unreleased] first, then releases newest first, each with an entry.",
		Run:     checkFormat,
		Options: newFormatOptions,
	}}
}

// checkFormat reports where CHANGELOG.md departs from Keep a Changelog 1.1.0
// and, as version-source asks, where it disagrees with package.json or the git
// tags. A missing CHANGELOG.md is a finding, not an error.
func checkFormat(ctx context.Context, repo *checksapi.Repo) error {
	opts, ok := repo.Options.(*formatOptions)
	if !ok {
		return fmt.Errorf("options are %T, want *formatOptions", repo.Options)
	}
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

// checkSections reports the problems of each section and returns the versions
// of the release sections, in the order written.
func checkSections(repo *checksapi.Repo, opts *formatOptions, sections []section) []string {
	var releases []string
	for i, s := range sections {
		where := fmt.Sprintf("%s:%d", changelogFile, s.line)
		checkKinds(repo, where, s.kinds)
		if i == 0 && s.title == unreleased {
			continue
		}
		version, ok := opts.version(s.title)
		if !ok {
			repo.Fail(where, fmt.Sprintf(`"## %s" must be "## %s"`, s.title, opts.pattern()))
			continue
		}
		if !s.hasEntry {
			repo.Fail(where, fmt.Sprintf("release %s has no entries", version))
		}
		if len(releases) > 0 && compareVersions(releases[len(releases)-1], version) <= 0 {
			repo.Fail(where, fmt.Sprintf("release %s must be older than %s above it", version, releases[len(releases)-1]))
		}
		releases = append(releases, version)
	}
	return releases
}

// checkKinds reports each "### " heading of a section that is not one of the
// kinds or that repeats an earlier one.
func checkKinds(repo *checksapi.Repo, where string, found []string) {
	for i, kind := range found {
		if !slices.Contains(kinds, kind) {
			repo.Fail(where, fmt.Sprintf(`"### %s" must be one of %s`, kind, strings.Join(kinds, ", ")))
		} else if slices.Index(found, kind) != i {
			repo.Fail(where, fmt.Sprintf(`"### %s" appears twice in the section`, kind))
		}
	}
}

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
