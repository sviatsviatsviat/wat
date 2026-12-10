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
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	keyVersionSource  = "version-source"
	unreleasedHeading = "## [Unreleased]"
	firstSectionError = `CHANGELOG.md: the first section must be "## [Unreleased]"`
)

// release returns a release section with one entry, headed with the version
// and a date.
func release(version string) []string {
	return []string{fmt.Sprintf("## [%s] - 2026-01-02", version), "", "### Added", "", "- A thing."}
}

// lines joins the groups of lines into one changelog, ending in a newline.
func lines(groups ...[]string) string {
	var all []string
	for _, g := range groups {
		all = append(all, g...)
	}
	return strings.Join(all, "\n") + "\n"
}

// formatRepo returns the repository the format check reads: the changelog, if
// it is not empty, and package.json with the content pkg, if it is not empty.
func formatRepo(changelog, pkg string, tags []string) *checksapi.Repo {
	tree := fstest.MapFS{}
	if changelog != "" {
		tree[changelogFile] = &fstest.MapFile{Data: []byte(changelog)}
	}
	if pkg != "" {
		tree[packageFile] = &fstest.MapFile{Data: []byte(pkg)}
	}
	repo := checksapi.NewRepo("/r", "changelog/format")
	repo.FS = tree
	repo.Tags = func(context.Context) ([]string, error) { return tags, nil }
	return repo
}

// findings returns what repo reported, one "where: message" per finding.
func findings(repo *checksapi.Repo) []string {
	var out []string
	for _, f := range repo.Findings() {
		out = append(out, fmt.Sprintf("%s: %s", f.Where, f.Message))
	}
	return out
}

// Settings of the format check that formatCases use.
var (
	bare        = &formatSettings{VersionSource: sourceNone}
	prefixed    = &formatSettings{VersionSource: sourceNone, VPrefix: true}
	packageJSON = &formatSettings{VersionSource: sourcePackageJSON}
	gitTags     = &formatSettings{VersionSource: sourceGitTags, VPrefix: true}
)

const pattern = `must be "## [X.Y.Z] - YYYY-MM-DD"`

// formatCases are the changelogs the format check reads and what it reports.
var formatCases = []struct {
	name           string
	changelog      string
	opts           *formatSettings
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
		name:           "package.json is not read when version-source is none",
		changelog:      lines([]string{unreleasedHeading}, release("1.0.0")),
		opts:           bare,
		packageVersion: "2.0.0",
	},
	{
		name:           "the package version is compared without a prefix",
		changelog:      lines([]string{unreleasedHeading}, release("v1.0.0")),
		opts:           &formatSettings{VersionSource: sourcePackageJSON, VPrefix: true},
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
		opts        *formatSettings
		pkg         string
		wantErr     string
		wantFinding string
	}{
		{name: "package.json is missing", opts: &formatSettings{VersionSource: sourcePackageJSON}, wantErr: "package.json"},
		{name: "package.json is not JSON", opts: &formatSettings{VersionSource: sourcePackageJSON}, pkg: "{", wantErr: "package.json:"},
		{name: "package.json has no version", opts: &formatSettings{VersionSource: sourcePackageJSON}, pkg: "{}", wantFinding: `package.json: has no "version"`},
		{name: "git fails", opts: &formatSettings{VersionSource: sourceGitTags}, wantErr: errGit.Error()},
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

func TestFormatSettings_Read(t *testing.T) {
	tests := []struct {
		name  string
		table setting.Table
		want  formatSettings
		err   string
	}{
		{name: "defaults", want: formatSettings{VersionSource: sourceNone}},
		{name: "package-json", table: setting.Table{keyVersionSource: sourcePackageJSON, "v-prefix": true}, want: formatSettings{VersionSource: sourcePackageJSON, VPrefix: true}},
		{name: "git-tags", table: setting.Table{keyVersionSource: sourceGitTags}, want: formatSettings{VersionSource: sourceGitTags}},
		{name: "empty", table: setting.Table{keyVersionSource: ""}, err: `checks.format.version-source: must be "none", "package-json" or "git-tags", not ""`},
		{name: "unknown", table: setting.Table{keyVersionSource: "npm"}, err: `checks.format.version-source: must be "none", "package-json" or "git-tags", not "npm"`},
		{name: "a typo", table: setting.Table{"vprefix": true}, err: "unknown key checks.format.vprefix"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got formatSettings
			err := settingtest.Read(&got, "checks.format", tt.table)
			switch {
			case tt.err == "" && (err != nil || got != tt.want):
				t.Fatalf("Read = %+v, %v, want %+v", got, err, tt.want)
			case tt.err != "" && (err == nil || err.Error() != tt.err):
				t.Fatalf("Read error = %v, want %q", err, tt.err)
			}
		})
	}
}

func TestCompareVersions(t *testing.T) {
	// Each row is older than the next, by the SemVer 2.0.0 precedence rules.
	ascending := []string{
		"0.9.0", "0.10.0", "1.0.0-alpha", "1.0.0-alpha.1", "1.0.0-alpha.beta", "1.0.0-beta", "1.0.0-beta.2",
		"1.0.0-beta.11", "1.0.0-rc.1", "1.0.0", "1.0.1", "1.1.0", "2.0.0", "10.0.0", "99999999999999999999.0.0",
	}
	for i, a := range ascending {
		for j, b := range ascending {
			if got, want := compareVersions(a, b), i-j; (got < 0) != (want < 0) || (got > 0) != (want > 0) {
				t.Errorf("compareVersions(%q, %q) = %d, want the sign of %d", a, b, got, want)
			}
		}
	}
	if got := compareVersions("1.0.0-01", "1.0.0-1"); got != 0 {
		t.Errorf("leading zeros: got %d, want 0", got)
	}
}

func TestRegister(t *testing.T) {
	src := &settingtest.Source{Tables: map[string]setting.Table{"checks.format": {"v-prefix": true}}}
	r := hooktest.Registered(t, Register, settingtest.Store{moduleName: src}, moduleName)
	checks := r.Checks()
	if len(checks) != 1 || checks[0].Name != "changelog/format" || len(r.Hooks()) != 0 || len(src.Errs) != 0 {
		t.Fatalf("checks = %+v, hooks = %v with errors %v, want the format check alone", checks, r.Hooks(), src.Errs)
	}
	// The format check runs with the v prefix its table set.
	repo := formatRepo(lines([]string{unreleasedHeading}, release("1.0.0")), "", nil)
	if err := checks[0].Run(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	if got := findings(repo); len(got) != 1 || !strings.Contains(got[0], "[vX.Y.Z]") {
		t.Fatalf("findings = %q, want the release without the v prefix", got)
	}
}
