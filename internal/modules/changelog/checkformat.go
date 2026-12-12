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

func checkFormat(ctx context.Context, repo *checksapi.Repo, opts formatSettings) error {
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

func checkTags(ctx context.Context, repo *checksapi.Repo, releases []string) error {
	// A release without a tag passes: it is tagged after the commit that writes
	// its section.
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

var tagName = regexp.MustCompile(`^v(` + versionPattern + `)$`)

const (
	sourceNone        = "none"
	sourcePackageJSON = "package-json"
	sourceGitTags     = "git-tags"
)

const versionPattern = `\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?`

type section struct {
	title    string
	line     int
	kinds    []string
	hasEntry bool
}
