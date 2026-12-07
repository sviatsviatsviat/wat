package classfile

import "golang.org/x/tools/go/analysis"

// Analyzer reports the findings of Detect for each package it is run on. It
// reads syntax only, so it needs no type information.
var Analyzer = &analysis.Analyzer{
	Name: "classfile",
	Doc:  "reports a class (a struct type with methods) that is not in a file named after it, its methods apart from it, and other types in its file",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	for _, f := range Detect(pass.Fset, pass.Files) {
		pass.Report(analysis.Diagnostic{Pos: f.Pos, Message: f.Message})
	}
	return nil, nil
}
