package classfile

import "golang.org/x/tools/go/analysis"

var analyzer = &analysis.Analyzer{
	Name: "classfile",
	Doc:  "reports a class (a struct type with methods) that is not in a file named after it, its methods apart from it, and other types in its file",
	Run:  run,
}

func run(pass *analysis.Pass) (any, error) {
	// Detect reads syntax only, so the analyzer needs no type information.
	for _, f := range Detect(pass.Fset, pass.Files) {
		pass.Report(analysis.Diagnostic{Pos: f.Pos, Message: f.Message})
	}
	return nil, nil
}
