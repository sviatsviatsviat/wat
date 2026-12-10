package cipins

import (
	"context"
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const ciFile = ".github/workflows/ci.yml"

// workflow is a workflow file with the given text.
func workflow(text string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(text)} }

// unpinned is the finding for the unpinned reference ref at where.
func unpinned(where, ref string) checksapi.Finding {
	return checksapi.Finding{Module: "ci-pins", Check: "actions", Where: where, Message: ref + " must pin an exact @vN.N.N tag"}
}

func TestRegister(t *testing.T) {
	m := hooktest.Registered(t, Register, settingtest.Store{})
	if m.Name != "ci-pins" || len(m.Hooks) != 0 {
		t.Fatalf("module = %+v, want the ci-pins module without hooks", m)
	}
	checks := m.Checks
	if len(checks) != 1 || checks[0].Name != "actions" || !checks[0].Valid() || checks[0].Summary == "" {
		t.Fatalf("checks = %+v, want one check named actions", checks)
	}
}

var actionCases = []struct {
	name string
	tree fstest.MapFS
	want []checksapi.Finding
}{
	{name: "no workflows directory", tree: fstest.MapFS{"README.md": workflow("x")}},
	{name: "an empty workflows directory", tree: fstest.MapFS{".github/workflows": {Mode: fs.ModeDir}}},
	{
		name: "exact tags",
		tree: fstest.MapFS{ciFile: workflow("steps:\n  - uses: actions/checkout@v4.2.1\n  - uses: \"a/b@v1.0.0\"\n  - uses: 'c/d@v10.20.30' # tag\n    with:\n      x: 1\n")},
	},
	{
		name: "unpinned references",
		tree: fstest.MapFS{ciFile: workflow(
			"steps:\n  - uses: actions/checkout@v4\n  - uses: a/b@main\n  - name: x\n    uses: c/d@abc123\n  - uses: e/f@v1.2.3-rc1\n  - uses: g/h\n  - uses: docker://alpine:3.19\n")},
		want: []checksapi.Finding{
			unpinned(".github/workflows/ci.yml:2", "actions/checkout@v4"),
			unpinned(".github/workflows/ci.yml:3", "a/b@main"),
			unpinned(".github/workflows/ci.yml:5", "c/d@abc123"),
			unpinned(".github/workflows/ci.yml:6", "e/f@v1.2.3-rc1"),
			unpinned(".github/workflows/ci.yml:7", "g/h"),
			unpinned(".github/workflows/ci.yml:8", "docker://alpine:3.19"),
		},
	},
	{
		name: "actions of the repository have no version",
		tree: fstest.MapFS{ciFile: workflow("steps:\n  - uses: ./.github/actions/setup\n  - uses: ./\n")},
	},
	{
		name: "reusable workflows are references too",
		tree: fstest.MapFS{ciFile: workflow("jobs:\n  a:\n    uses: o/r/.github/workflows/x.yml@v1.0.0\n  b:\n    uses: o/r/.github/workflows/x.yml@main\n")},
		want: []checksapi.Finding{
			unpinned(".github/workflows/ci.yml:5", "o/r/.github/workflows/x.yml@main"),
		},
	},
	{
		name: "both extensions are read, other files and directories are not",
		tree: fstest.MapFS{
			".github/workflows/a.yml":      workflow("- uses: a/a@v1\n"),
			".github/workflows/b.yaml":     workflow("- uses: b/b@v2\n"),
			".github/workflows/c.txt":      workflow("- uses: c/c@v3\n"),
			".github/workflows/d.yml/x":    workflow("- uses: d/d@v4\n"),
			".github/workflows/e.yml.orig": workflow("- uses: e/e@v5\n"),
		},
		want: []checksapi.Finding{
			unpinned(".github/workflows/a.yml:1", "a/a@v1"),
			unpinned(".github/workflows/b.yaml:1", "b/b@v2"),
		},
	},
	{
		name: "lines that only mention uses",
		tree: fstest.MapFS{ciFile: workflow("name: uses a/b@v1\nrun: echo uses: x/y@v1\n# uses: z/z@v1\n")},
	},
}

// findingsOf runs the actions check on tree and returns what it reported.
func findingsOf(t *testing.T, tree fstest.MapFS) []checksapi.Finding {
	t.Helper()
	repo := checksapi.NewRepo("/r", "ci-pins", "actions")
	repo.FS = tree
	if err := checkActions(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	return repo.Findings()
}

func TestCheckActions(t *testing.T) {
	for _, tt := range actionCases {
		t.Run(tt.name, func(t *testing.T) {
			if got := findingsOf(t, tt.tree); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckActions_order(t *testing.T) {
	got := findingsOf(t, fstest.MapFS{
		".github/workflows/b.yml": workflow("- uses: b/b@main\n"),
		".github/workflows/a.yml": workflow("- uses: a/a@main\n\n- uses: a/c@main\n"),
	})
	want := []checksapi.Finding{
		unpinned(".github/workflows/a.yml:1", "a/a@main"),
		unpinned(".github/workflows/a.yml:3", "a/c@main"),
		unpinned(".github/workflows/b.yml:1", "b/b@main"),
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("findings = %v, want %v", got, want)
	}
}
