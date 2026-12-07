package classfile

import (
	"go/ast"
	"go/token"
)

// Finding is one violation of the class-file rule.
type Finding struct {
	// Pos is the name of the offending type or method.
	Pos token.Pos
	// Message is the diagnostic text, which ends without a period.
	Message string
	// Moves are the declarations that, relocated, resolve the finding. The
	// moves of two findings can overlap: they name the same declaration and
	// the same target then.
	Moves []Move
}

// Move relocates one declaration to another file of its package.
type Move struct {
	// File is the file that declares the node now.
	File *ast.File
	// Gen is the declaration group that holds Spec; it is nil for a method.
	Gen *ast.GenDecl
	// Spec is the type to move, nil for a method.
	Spec *ast.TypeSpec
	// Func is the method to move, nil for a type.
	Func *ast.FuncDecl
	// Target is the base name of the file the node moves to. The file exists
	// or is to be created in the directory of File.
	Target string
}
