package mover

import "go/ast"

// Move relocates one declaration to another file of its package.
type Move struct {
	// File is the file that declares the node now.
	File *ast.File
	// Gen is the declaration group that holds Spec; it is nil for a func or
	// method.
	Gen *ast.GenDecl
	// Spec is the type, const or var to move. It is nil for a func or method,
	// and to move the whole of Gen.
	Spec ast.Spec
	// Func is the func or method to move, nil otherwise.
	Func *ast.FuncDecl
	// Target is the base name of the file the node moves to. The file exists
	// or is to be created in the directory of File.
	Target string
}
