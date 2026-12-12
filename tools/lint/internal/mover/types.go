package mover

import (
	"go/ast"
	"go/token"
)

type span struct{ start, end int }

type chunk struct {
	text    string
	imports []*ast.ImportSpec
}

type pending struct {
	dir    *Dir
	src    *parsedFile
	move   Move
	target string
}

type candidate struct {
	dir   *Dir
	pos   token.Pos
	moves []Move
}
