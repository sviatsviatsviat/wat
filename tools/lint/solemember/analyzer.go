package solemember

import "golang.org/x/tools/go/analysis"

// Analyzer reports each file whose only member has another name than the file.
// It reads syntax only, so it needs no type information.
var Analyzer = &analysis.Analyzer{
	Name: "solemember",
	Doc:  "reports a file with one member (a func, a type with its methods or an exported const or var) that is not named after it",
	Run:  run,
}
