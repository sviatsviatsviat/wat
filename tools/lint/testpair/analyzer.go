package testpair

import "golang.org/x/tools/go/analysis"

// Analyzer reports each file with tests that is named after no source file. It
// reads the directory, as an external test package comes without its sources.
var Analyzer = &analysis.Analyzer{
	Name: "testpair",
	Doc:  "reports a _test.go file with tests that has no source file of its name",
	Run:  run,
}
