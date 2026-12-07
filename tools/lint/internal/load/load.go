// Package load loads the packages of a module for the checks that read all of it
// at once.
package load

import (
	"cmp"
	"errors"
	"go/token"

	"golang.org/x/tools/go/packages"
)

const mode = packages.NeedName | packages.NeedFiles | packages.NeedSyntax | packages.NeedTypes |
	packages.NeedTypesInfo | packages.NeedImports | packages.NeedDeps

// Module loads every package of the module in dir, without its test files, with
// syntax and type information. A module without packages and a package that does
// not type check are errors, because uses would be missing.
func Module(dir string) ([]*packages.Package, error) {
	pkgs, err := packages.Load(&packages.Config{Dir: dir, Mode: mode}, "./...")
	if err != nil {
		return nil, err
	}
	if len(pkgs) == 0 {
		return nil, errors.New("no packages in " + dir)
	}
	var errs []error
	for _, p := range pkgs {
		for _, e := range p.Errors {
			errs = append(errs, e)
		}
	}
	return pkgs, errors.Join(errs...)
}

// ComparePositions orders positions by file, line and column, the order the
// checks report their findings in.
func ComparePositions(a, b token.Position) int {
	return cmp.Or(
		cmp.Compare(a.Filename, b.Filename),
		cmp.Compare(a.Line, b.Line),
		cmp.Compare(a.Column, b.Column),
	)
}
