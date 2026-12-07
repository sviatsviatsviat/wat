package main

import (
	"go/ast"
	"go/token"

	"github.com/sviatsviatsviat/wat/tools/lint/classfile"
)

// span is the byte range [start, end) of a source file.
type span struct{ start, end int }

// chunk is declaration text on its way into a target file, with the imports of
// the file it comes from, which the target may need.
type chunk struct {
	text    string
	imports []*ast.ImportSpec
}

// pending is a planned move whose source and target files are known to be
// changeable.
type pending struct {
	dir    *pkgDir
	src    *parsedFile
	move   classfile.Move
	target string
}

// candidate is the moves that resolve one finding. They are planned together
// or not at all, so a class never stays behind while its methods move.
type candidate struct {
	dir   *pkgDir
	pos   token.Pos
	moves []classfile.Move
}
