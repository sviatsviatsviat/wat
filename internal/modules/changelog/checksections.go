package changelog

import (
	"fmt"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

// checkSections reports the problems of each section and returns the versions
// of the release sections, in the order written.
func checkSections(repo *checksapi.Repo, opts *formatSettings, sections []section) []string {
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

// kinds are the "### " headings that Keep a Changelog 1.1.0 defines.
var kinds = []string{"Added", "Changed", "Deprecated", "Removed", "Fixed", "Security"}

// compareVersions orders the versions a and b, each "X.Y.Z" or "X.Y.Z-pre"
// without a prefix, by SemVer 2.0.0 precedence. It returns a negative number
// when a is older than b, zero when they have the same precedence and a
// positive number when a is newer.
func compareVersions(a, b string) int {
	coreA, preA, hasPreA := strings.Cut(a, "-")
	coreB, preB, hasPreB := strings.Cut(b, "-")
	if c := slices.CompareFunc(strings.Split(coreA, "."), strings.Split(coreB, "."), compareNumbers); c != 0 {
		return c
	}
	switch {
	case hasPreA && hasPreB:
		return slices.CompareFunc(strings.Split(preA, "."), strings.Split(preB, "."), comparePreRelease)
	case hasPreA:
		return -1
	case hasPreB:
		return 1
	}
	return 0
}
