package changelog

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const (
	unreleasedHeading = "## [Unreleased]"
	firstSectionError = `CHANGELOG.md: the first section must be "## [Unreleased]"`
)

func release(version string) []string {
	return []string{fmt.Sprintf("## [%s] - 2026-01-02", version), "", "### Added", "", "- A thing."}
}

func lines(groups ...[]string) string {
	var all []string
	for _, g := range groups {
		all = append(all, g...)
	}
	return strings.Join(all, "\n") + "\n"
}

func formatRepo(changelog, pkg string, tags []string) *checksapi.Repo {
	tree := fstest.MapFS{}
	if changelog != "" {
		tree[changelogFile] = &fstest.MapFile{Data: []byte(changelog)}
	}
	if pkg != "" {
		tree[packageFile] = &fstest.MapFile{Data: []byte(pkg)}
	}
	repo := checksapi.NewRepo("/r", "changelog.format")
	repo.FS = tree
	repo.Tags = func(context.Context) ([]string, error) { return tags, nil }
	return repo
}

func findings(repo *checksapi.Repo) []string {
	var out []string
	for _, f := range repo.Findings() {
		out = append(out, strings.TrimPrefix(f, "changelog.format: "))
	}
	return out
}

var (
	bare        = formatSettings{VersionSource: sourceNone}
	prefixed    = formatSettings{VersionSource: sourceNone, VPrefix: true}
	packageJSON = formatSettings{VersionSource: sourcePackageJSON}
	gitTags     = formatSettings{VersionSource: sourceGitTags, VPrefix: true}
)

const pattern = `must be "## [X.Y.Z] - YYYY-MM-DD"`

var formatCases = []struct {
	name           string
	changelog      string
	opts           formatSettings
	packageVersion string
	tags           []string
	want           []string
}{
	{
		name: "releases newest first, pre-releases and link definitions included",
		changelog: lines([]string{"# Changelog", unreleasedHeading}, release("1.0.0"), release("1.0.0-rc.10"),
			release("1.0.0-rc.9"), release("1.0.0-alpha"), release("0.10.0"), release("0.9.0"), []string{"[1.0.0]: https://example.com"}),
		opts:           packageJSON,
		packageVersion: "1.0.0",
	},
	{
		name:           "the package version is not compared before the first release",
		changelog:      lines([]string{unreleasedHeading, "### Added", "- A thing."}),
		opts:           packageJSON,
		packageVersion: "0.1.0",
	},
	{
		name:      "headings in code fences are ignored",
		changelog: lines([]string{unreleasedHeading, "````md", "```", "## [v1]", "### Other", "````", "~~~", "## [v2]", "~~~~", "- not an entry"}),
		opts:      bare,
	},
	{
		name:      "an indented fence that is not closed hides the rest",
		changelog: lines([]string{unreleasedHeading, "  ```", "## [v1]"}),
		opts:      bare,
	},
	{
		name:      "a missing changelog",
		changelog: "",
		opts:      bare,
		want:      []string{"CHANGELOG.md: is missing"},
	},
	{
		name:           "a missing Unreleased section and a package version that is not the newest",
		changelog:      lines(release("1.0.0")),
		opts:           packageJSON,
		packageVersion: "1.1.0",
		want:           []string{firstSectionError, "package.json: version 1.1.0 must equal the newest release 1.0.0 of CHANGELOG.md"},
	},
	{
		name:      "an empty changelog has no Unreleased section",
		changelog: "\n",
		opts:      bare,
		want:      []string{firstSectionError},
	},
	{
		name:      "headings with a v or without a date",
		changelog: lines([]string{unreleasedHeading, "## [v1.0.0] - 2026-01-02", "## [0.9.0]", "## [Unreleased]"}),
		opts:      bare,
		want: []string{
			`CHANGELOG.md:2: "## [v1.0.0] - 2026-01-02" ` + pattern,
			`CHANGELOG.md:3: "## [0.9.0]" ` + pattern,
			`CHANGELOG.md:4: "## [Unreleased]" ` + pattern,
		},
	},
	{
		name:      "a release that repeats an older one",
		changelog: lines([]string{unreleasedHeading}, release("1.0.0"), release("1.0.0")),
		opts:      bare,
		want:      []string{"CHANGELOG.md:7: release 1.0.0 must be older than 1.0.0 above it"},
	},
	{
		name:      "a release that follows an older pre-release",
		changelog: lines([]string{unreleasedHeading}, release("1.0.0-rc.1"), release("1.0.0")),
		opts:      bare,
		want:      []string{"CHANGELOG.md:7: release 1.0.0 must be older than 1.0.0-rc.1 above it"},
	},
	{
		name:      "an empty release and unknown or repeated kinds of change",
		changelog: lines([]string{unreleasedHeading, "### Improved", "## [1.0.0] - 2026-01-02", "### Fixed", "### Fixed", "### Improved ", "### Improved"}),
		opts:      bare,
		want: []string{
			`CHANGELOG.md:1: "### Improved" must be one of Added, Changed, Deprecated, Removed, Fixed, Security`,
			`CHANGELOG.md:3: "### Fixed" appears twice in the section`,
			`CHANGELOG.md:3: "### Improved" must be one of Added, Changed, Deprecated, Removed, Fixed, Security`,
			`CHANGELOG.md:3: "### Improved" must be one of Added, Changed, Deprecated, Removed, Fixed, Security`,
			"CHANGELOG.md:3: release 1.0.0 has no entries",
		},
	},
	{
		name:      "entries with any bullet and CRLF line ends",
		changelog: strings.Join([]string{unreleasedHeading, "## [1.0.0] - 2026-01-02", "  * item", "## [0.9.0] - 2026-01-01", "+ item", "## [0.8.0] - 2026-01-01", "-item", ""}, "\r\n"),
		opts:      bare,
		want:      []string{"CHANGELOG.md:6: release 0.8.0 has no entries"},
	},
	{
		name:      "the v prefix is required when set",
		changelog: lines([]string{unreleasedHeading}, release("v1.0.0"), release("0.9.0")),
		opts:      prefixed,
		want:      []string{`CHANGELOG.md:7: "## [0.9.0] - 2026-01-02" must be "## [vX.Y.Z] - YYYY-MM-DD"`},
	},
	{
		name:      "the v prefix compares versions without it",
		changelog: lines([]string{unreleasedHeading}, release("v0.9.0"), release("v1.0.0")),
		opts:      prefixed,
		want:      []string{"CHANGELOG.md:7: release 1.0.0 must be older than 0.9.0 above it"},
	},
	{
		name:           "package.json is not read when versionSource is none",
		changelog:      lines([]string{unreleasedHeading}, release("1.0.0")),
		opts:           bare,
		packageVersion: "2.0.0",
	},
	{
		name:           "the package version is compared without a prefix",
		changelog:      lines([]string{unreleasedHeading}, release("v1.0.0")),
		opts:           formatSettings{VersionSource: sourcePackageJSON, VPrefix: true},
		packageVersion: "v1.0.0",
		want:           []string{"package.json: version v1.0.0 must equal the newest release 1.0.0 of CHANGELOG.md"},
	},
	{
		name:      "git tags need a release section, an untagged release does not need a tag",
		changelog: lines([]string{unreleasedHeading}, release("v1.2.0"), release("v1.1.0-rc.1"), release("v1.0.0")),
		opts:      gitTags,
		tags:      []string{"nightly", "v0.9.0", "v1.0.0", "v1.1.0-rc.1", "v1.1.0", "v2"},
		want:      []string{"CHANGELOG.md: tag v0.9.0 has no release section", "CHANGELOG.md: tag v1.1.0 has no release section"},
	},
	{
		name:      "git tags without any release",
		changelog: lines([]string{unreleasedHeading}),
		opts:      gitTags,
		tags:      []string{"v0.1.0"},
		want:      []string{"CHANGELOG.md: tag v0.1.0 has no release section"},
	},
}

func TestCheckFormat(t *testing.T) {
	for _, tt := range formatCases {
		t.Run(tt.name, func(t *testing.T) {
			pkg := ""
			if tt.packageVersion != "" {
				pkg = fmt.Sprintf(`{"version": %q}`, tt.packageVersion)
			}
			repo := formatRepo(tt.changelog, pkg, tt.tags)
			if err := checkFormat(context.Background(), repo, tt.opts); err != nil {
				t.Fatal(err)
			}
			if got := findings(repo); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckFormat_cannotCompare(t *testing.T) {
	errGit := errors.New("not a git repository")
	changelog := lines([]string{unreleasedHeading}, release("1.0.0"))
	tests := []struct {
		name        string
		opts        formatSettings
		pkg         string
		wantErr     string
		wantFinding string
	}{
		{name: "package.json is missing", opts: formatSettings{VersionSource: sourcePackageJSON}, wantErr: "package.json"},
		{name: "package.json is not JSON", opts: formatSettings{VersionSource: sourcePackageJSON}, pkg: "{", wantErr: "package.json:"},
		{name: "package.json has no version", opts: formatSettings{VersionSource: sourcePackageJSON}, pkg: "{}", wantFinding: `package.json: has no "version"`},
		{name: "git fails", opts: formatSettings{VersionSource: sourceGitTags}, wantErr: errGit.Error()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := formatRepo(changelog, tt.pkg, nil)
			repo.Tags = func(context.Context) ([]string, error) { return nil, errGit }
			err := checkFormat(context.Background(), repo, tt.opts)
			if tt.wantErr != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErr)) {
				t.Fatalf("err = %v, want one containing %q", err, tt.wantErr)
			}
			if tt.wantErr == "" && err != nil {
				t.Fatal(err)
			}
			if got := findings(repo); tt.wantFinding != "" && !reflect.DeepEqual(got, []string{tt.wantFinding}) {
				t.Fatalf("findings = %q, want %q", got, tt.wantFinding)
			}
		})
	}
}
