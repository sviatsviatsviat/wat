package noconcat

import (
	"fmt"
	"go/ast"
	"strings"

	"golang.org/x/tools/go/analysis"
)

// importEdit inserts the import of the quoted path where gofmt and goimports keep it: in
// order among the standard library imports, or in a group of its own above the
// others.
func importEdit(file *ast.File, path string) analysis.TextEdit {
	if len(file.Imports) == 0 {
		return insert(file.Name.End(), fmt.Sprintf("\n\nimport %s", path))
	}
	decl := file.Decls[0].(*ast.GenDecl)
	if !decl.Lparen.IsValid() {
		// gofmt keeps two declarations apart, so make them one block.
		other := file.Imports[0]
		first, second := path, importSource(other)
		separator := ""
		switch {
		case strings.Contains(other.Path.Value, "."):
			separator = "\n"
		case other.Path.Value < path:
			first, second = second, first
		}
		return replace(decl.Pos(), decl.End(), fmt.Sprintf("import (\n\t%s\n%s\t%s\n)", first, separator, second))
	}
	var last *ast.ImportSpec
	for _, s := range decl.Specs {
		spec := s.(*ast.ImportSpec)
		// An import path with a dot is outside the standard library.
		if strings.Contains(spec.Path.Value, ".") {
			break
		}
		if spec.Path.Value > path {
			return insert(spec.Pos(), fmt.Sprintf("%s\n\t", path))
		}
		last = spec
	}
	if last != nil {
		return insert(last.End(), fmt.Sprintf("\n\t%s", path))
	}
	return insert(decl.Specs[0].Pos(), fmt.Sprintf("%s\n\n\t", path))
}

// importSource returns the text of spec.
func importSource(spec *ast.ImportSpec) string {
	if spec.Name == nil {
		return spec.Path.Value
	}
	return fmt.Sprintf("%s %s", spec.Name.Name, spec.Path.Value)
}
