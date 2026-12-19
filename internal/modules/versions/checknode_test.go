package versions

import (
	"context"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

const exactNode = "26.13.1\n"

func nodeRepo(manifest, nodeVersion string) *checks.Repo {
	tree := fstest.MapFS{}
	if manifest != "" {
		tree["package.json"] = &fstest.MapFile{Data: []byte(manifest)}
	}
	if nodeVersion != "" {
		tree[".node-version"] = &fstest.MapFile{Data: []byte(nodeVersion)}
	}
	repo := checks.NewRepo("/r")
	repo.FS = tree
	return repo
}

var nodeCases = []struct {
	name        string
	manifest    string
	nodeVersion string
	want        []string
}{
	{name: "not a Node project"},
	{name: "a manifest that pins nothing", manifest: `{"name":"x"}`, nodeVersion: exactNode},
	{
		name: "exact versions",
		manifest: `{"packageManager":"pnpm@12.23.0","dependencies":{"a":"1.2.3"},
			"devDependencies":{"@types/node":"26.6.7","tool":"github:owner/tool#v1.2.3"}}`,
		nodeVersion: exactNode,
	},
	{
		name: "dependencies that are not exact, by name within each object",
		manifest: `{"dependencies":{"z":"^1.2.3","a":"~1.2.3"},
			"devDependencies":{"e":"1.2.3-rc.1","d":"latest","c":"1.2","b":"github:owner/b","a":"github:owner/a#main"}}`,
		want: []string{
			"package.json: a@~1.2.3 must be an exact N.N.N version or a GitHub vN.N.N tag",
			"package.json: z@^1.2.3 must be an exact N.N.N version or a GitHub vN.N.N tag",
			"package.json: a@github:owner/a#main must be an exact N.N.N version or a GitHub vN.N.N tag",
			"package.json: b@github:owner/b must be an exact N.N.N version or a GitHub vN.N.N tag",
			"package.json: c@1.2 must be an exact N.N.N version or a GitHub vN.N.N tag",
			"package.json: d@latest must be an exact N.N.N version or a GitHub vN.N.N tag",
			"package.json: e@1.2.3-rc.1 must be an exact N.N.N version or a GitHub vN.N.N tag",
		},
	},
	{
		name:     "peer dependencies may be ranges",
		manifest: `{"peerDependencies":{"eslint":"^10.0.0"}}`,
	},
	{
		name:     "a package manager that is not exact",
		manifest: `{"packageManager":"pnpm@12"}`,
		want:     []string{"package.json: packageManager pnpm@12 must be <name>@N.N.N"},
	},
	{
		name:        "a Node version that is not exact, without a manifest",
		nodeVersion: "26\n",
		want:        []string{`.node-version: must be an exact N.N.N version, not "26"`},
	},
	{
		name:        "types of another Node major",
		manifest:    `{"devDependencies":{"@types/node":"26.6.7"}}`,
		nodeVersion: "27.0.0\n",
		want:        []string{"package.json: @types/node 26.6.7 must have the major version of Node 27.0.0 in .node-version"},
	},
	{
		name:        "types that are not exact are reported once",
		manifest:    `{"devDependencies":{"@types/node":"^25.0.0"}}`,
		nodeVersion: exactNode,
		want:        []string{"package.json: @types/node@^25.0.0 must be an exact N.N.N version or a GitHub vN.N.N tag"},
	},
	{
		name:     "types without a Node version file",
		manifest: `{"devDependencies":{"@types/node":"26.6.7"}}`,
		want:     []string{".node-version: is missing"},
	},
	{
		name:     "types that are not exact, without a Node version file",
		manifest: `{"devDependencies":{"@types/node":"^25.0.0"}}`,
		want: []string{
			"package.json: @types/node@^25.0.0 must be an exact N.N.N version or a GitHub vN.N.N tag",
			".node-version: is missing",
		},
	},
}

func nodeFindings(t *testing.T, manifest, nodeVersion string) []string {
	t.Helper()
	repo := nodeRepo(manifest, nodeVersion)
	if err := checkNode(context.Background(), repo); err != nil {
		t.Fatal(err)
	}
	return repo.Findings()
}

func TestCheckNode(t *testing.T) {
	for _, tt := range nodeCases {
		t.Run(tt.name, func(t *testing.T) {
			if got := nodeFindings(t, tt.manifest, tt.nodeVersion); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestCheckNode_malformedManifest(t *testing.T) {
	err := checkNode(context.Background(), nodeRepo("{", ""))
	if err == nil || !strings.HasPrefix(err.Error(), "package.json: ") {
		t.Fatalf("err = %v, want a package.json error", err)
	}
}
