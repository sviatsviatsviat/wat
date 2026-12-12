package mover

import (
	"go/ast"
	"go/token"
	"os"
	"strings"
)

// Load parses the Go files of the directory path. A file that does not parse is
// an error.
func Load(path string) (*Dir, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	d := &Dir{
		path:   path,
		fset:   token.NewFileSet(),
		byName: map[string]*parsedFile{},
		byAST:  map[*ast.File]*parsedFile{},
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") {
			continue
		}
		if err := d.add(e.Name()); err != nil {
			return nil, err
		}
	}
	return d, nil
}
