package mover

import "go/ast"

type parsedFile struct {
	path        string
	src         []byte
	file        *ast.File
	constrained bool
	pkgEnd      int
}
