package testpair

import (
	"go/ast"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/tools/go/analysis"
)

const testSuffix = "_test.go"

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		path := pass.Fset.PositionFor(file.Package, false).Filename
		base := filepath.Base(path)
		stem, isTest := strings.CutSuffix(base, testSuffix)
		if !isTest || ast.IsGenerated(file) || !slices.ContainsFunc(file.Decls, isTestFunc) {
			continue
		}
		sources, err := sourcesIn(filepath.Dir(path))
		if err != nil {
			return nil, err
		}
		want := stem + ".go"
		testOnly := !slices.ContainsFunc(sources, func(name string) bool { return name != "doc.go" })
		if !testOnly && !slices.Contains(sources, want) {
			pass.Reportf(file.Package, "%s holds tests but there is no %s; move them to the test file of the source they cover", base, want)
		}
	}
	return nil, nil
}

func isTestFunc(decl ast.Decl) bool {
	fn, ok := decl.(*ast.FuncDecl)
	if !ok || fn.Recv != nil || fn.Name.Name == "TestMain" {
		return false
	}
	return slices.ContainsFunc([]string{"Test", "Benchmark", "Fuzz", "Example"}, func(prefix string) bool {
		rest, found := strings.CutPrefix(fn.Name.Name, prefix)
		first, _ := utf8.DecodeRuneInString(rest)
		return found && !unicode.IsLower(first)
	})
}

func sourcesIn(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var sources []string
	for _, e := range entries {
		name := e.Name()
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, testSuffix) {
			sources = append(sources, name)
		}
	}
	return sources, nil
}
