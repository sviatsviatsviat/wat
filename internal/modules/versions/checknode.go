package versions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/core/checks"
)

const (
	packageFile     = "package.json"
	nodeVersionFile = ".node-version"
	nodeTypes       = "@types/node"
)

var (
	exactVersion   = regexp.MustCompile(`^(\d+)\.\d+\.\d+$`)
	githubTag      = regexp.MustCompile(`^github:[^#\s]+#v\d+\.\d+\.\d+$`)
	packageManager = regexp.MustCompile(`^[a-z]+@\d+\.\d+\.\d+$`)
)

type packageManifest struct {
	PackageManager  string            `json:"packageManager"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

func checkNode(_ context.Context, repo *checks.Repo) error {
	pkg, err := readManifest(repo.FS)
	if err != nil {
		return err
	}
	checkDependencies(repo, pkg.Dependencies)
	checkDependencies(repo, pkg.DevDependencies)
	if pkg.PackageManager != "" && !packageManager.MatchString(pkg.PackageManager) {
		repo.Fail(packageFile, fmt.Sprintf("packageManager %s must be <name>@N.N.N", pkg.PackageManager))
	}
	return checkNodeVersion(repo, pkg.DevDependencies[nodeTypes])
}

func readManifest(fsys fs.FS) (packageManifest, error) {
	var pkg packageManifest
	data, err := fs.ReadFile(fsys, packageFile)
	if errors.Is(err, fs.ErrNotExist) {
		return pkg, nil
	}
	if err != nil {
		return pkg, err
	}
	if err := json.Unmarshal(data, &pkg); err != nil {
		return pkg, fmt.Errorf("%s: %w", packageFile, err)
	}
	return pkg, nil
}

func checkDependencies(repo *checks.Repo, dependencies map[string]string) {
	for _, name := range slices.Sorted(maps.Keys(dependencies)) {
		version := dependencies[name]
		if !exactVersion.MatchString(version) && !githubTag.MatchString(version) {
			repo.Fail(packageFile, fmt.Sprintf("%s@%s must be an exact N.N.N version or a GitHub vN.N.N tag", name, version))
		}
	}
}

func checkNodeVersion(repo *checks.Repo, typesVersion string) error {
	data, err := fs.ReadFile(repo.FS, nodeVersionFile)
	if errors.Is(err, fs.ErrNotExist) {
		if typesVersion != "" {
			repo.Fail(nodeVersionFile, "is missing")
		}
		return nil
	}
	if err != nil {
		return err
	}
	version := strings.TrimSpace(string(data))
	node := exactVersion.FindStringSubmatch(version)
	if node == nil {
		repo.Fail(nodeVersionFile, fmt.Sprintf("must be an exact N.N.N version, not %q", version))
		return nil
	}
	// A version that is not exact is already a finding of its own.
	types := exactVersion.FindStringSubmatch(typesVersion)
	if types != nil && types[1] != node[1] {
		repo.Fail(packageFile, fmt.Sprintf("%s %s must have the major version of Node %s in %s", nodeTypes, typesVersion, version, nodeVersionFile))
	}
	return nil
}
