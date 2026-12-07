package mover

import "go/ast"

// parsedFile is a Go file as it was read, so positions of its syntax tree are
// offsets into src.
type parsedFile struct {
	path        string
	src         []byte
	file        *ast.File
	constrained bool
	// pkgEnd is the offset just after the package name; every declaration
	// the fix cuts lies after it.
	pkgEnd int
}
