package dependencies

import (
	"reflect"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/core/branch"
)

const (
	packageJSON = "package.json"
	goModFile   = "go.mod"
	goModLine   = `^\s*(?:require\s+)?([\w.~-]+(?:/[\w.~-]+)+)\s+v\S+`
)

var jsKeys = []string{"dependencies", "devDependencies", "peerDependencies", "optionalDependencies"}

func testManifests(t *testing.T) (pkg, mod manifest) {
	t.Helper()
	all, err := newManifests([]manifestEntry{
		{Glob: packageJSON, JSONKeys: jsKeys},
		{Glob: goModFile, Line: goModLine},
	})
	if err != nil {
		t.Fatal(err)
	}
	return all[0], all[1]
}

func TestManifest_added(t *testing.T) {
	const pkg = `{"name":"a","dependencies":{"a":"1"},"devDependencies":{"d":"1"}}`
	const onlyA = `{"dependencies":{"a":"1"}}`
	const mod = "module x\n\ngo 1.24\n\nrequire github.com/a/b v1.0.0\n"
	jsonManifest, modManifest := testManifests(t)
	tests := []struct {
		name          string
		manifest      manifest
		before, after string
		want          []dependency
	}{
		{"new dependencies", jsonManifest, pkg, `{"dependencies":{"a":"1","z":"1","b":"1"},"devDependencies":{"d":"1"}}`, []dependency{{"z", 1}, {"b", 1}}},
		{"a name of two fields", jsonManifest, pkg, "{\n\"dependencies\":{\n\"n\":\"1\"},\"peerDependencies\":{\n\"n\":\"1\"}}", []dependency{{"n", 3}}},
		{"a dependency that moves", jsonManifest, pkg, `{"dependencies":{"a":"1","d":"1"}}`, nil},
		{"a version bump", jsonManifest, pkg, `{"dependencies":{"a":"2"},"devDependencies":{"d":"1"}}`, nil},
		{"the before text does not parse", jsonManifest, `{`, onlyA, []dependency{{"a", 1}}},
		{"a file that did not exist", jsonManifest, "", onlyA, []dependency{{"a", 1}}},
		{"a new requirement", modManifest, mod, mod + "require github.com/c/d v0.2.0\n", []dependency{{"github.com/c/d", 6}}},
		{"requirements in a block", modManifest, mod, "module x\n\nrequire (\n\tgithub.com/a/b v1.0.0\n\tgolang.org/x/y v0.1.0 // indirect\n\tgithub.com/c/d v0.2.0\n)\n", []dependency{{"golang.org/x/y", 5}, {"github.com/c/d", 6}}},
		{"a requirement version bump", modManifest, mod, "module x\n\nrequire github.com/a/b v1.1.0\n", nil},
		{"a line that names no dependency", modManifest, mod, mod + "go 1.25\ntoolchain go1.25.1\n", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.manifest.added(branch.Change{Old: tt.before, New: tt.after, OldExists: tt.before != "", NewExists: true})
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("added = %v, %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestManifest_added_deletedOrUnreadable(t *testing.T) {
	m, _ := testManifests(t)
	if got, err := m.added(branch.Change{Old: `{"dependencies":{"a":"1"}}`, OldExists: true}); got != nil || err != nil {
		t.Errorf("added of a deleted manifest = %v, %v, want none", got, err)
	}
	if got, err := m.added(branch.Change{New: `{"dependencies":`, NewExists: true}); got != nil || err == nil || !strings.Contains(err.Error(), "read the JSON manifest") {
		t.Errorf("added of a manifest that does not parse = %v, %v, want an error", got, err)
	}
}
