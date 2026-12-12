package solemember

import (
	"fmt"
	"go/ast"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/analysis"

	"github.com/sviatsviatsviat/wat/tools/lint/internal/receiver"
)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		base := filepath.Base(pass.Fset.PositionFor(file.Package, false).Filename)
		if strings.HasSuffix(base, "_test.go") || ast.IsGenerated(file) {
			continue
		}
		members := membersOf(file)
		if len(members) != 1 {
			continue
		}
		for name, at := range members {
			plain := strings.ToLower(name)
			suffixed := fmt.Sprintf("%s%s.go", plain, platformSuffix(strings.TrimSuffix(base, ".go")))
			if base != plain+".go" && base != suffixed {
				pass.Reportf(at.Pos(), "%s is the only member of %s, so it belongs in %s", name, base, suffixed)
			}
		}
	}
	return nil, nil
}

func platformSuffix(stem string) string {
	// The names go/build reads as a constraint: _GOOS, _GOARCH or both.
	systems := []string{"aix", "android", "darwin", "dragonfly", "freebsd", "hurd", "illumos", "ios", "js", "linux", "nacl", "netbsd", "openbsd", "plan9", "solaris", "wasip1", "windows", "zos"}
	archs := []string{
		"386", "amd64", "amd64p32", "arm", "armbe", "arm64", "arm64be", "loong64", "mips", "mipsle", "mips64", "mips64le", "mips64p32", "mips64p32le",
		"ppc", "ppc64", "ppc64le", "riscv", "riscv64", "s390", "s390x", "sparc", "sparc64", "wasm",
	}
	parts := strings.Split(stem, "_")
	from := len(parts)
	if from > 1 && slices.Contains(archs, parts[from-1]) {
		from--
	}
	if from > 1 && slices.Contains(systems, parts[from-1]) {
		from--
	}
	if from == len(parts) {
		return ""
	}
	return "_" + strings.Join(parts[from:], "_")
}

func membersOf(file *ast.File) map[string]ast.Node {
	members := map[string]ast.Node{}
	add := func(name string, at ast.Node) {
		if _, ok := members[name]; !ok && name != "_" {
			members[name] = at
		}
	}
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			switch {
			case decl.Recv != nil:
				add(receiver.TypeName(decl), decl.Name)
			case decl.Name.Name != "init":
				add(decl.Name.Name, decl.Name)
			}
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				addSpec(spec, add)
			}
		}
	}
	return members
}

func addSpec(spec ast.Spec, add func(string, ast.Node)) {
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		add(spec.Name.Name, spec.Name)
	case *ast.ValueSpec:
		for _, name := range spec.Names {
			if name.IsExported() {
				add(name.Name, name)
			}
		}
	}
}
