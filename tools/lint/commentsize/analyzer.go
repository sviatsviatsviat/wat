package commentsize

import (
	"golang.org/x/tools/go/analysis"
)

// Analyzer reports each comment group over MaxWords words of prose, except the
// package overview. It needs syntax only and offers no fix.
var Analyzer = &analysis.Analyzer{
	Name: "commentsize",
	Doc:  "reports a comment of more than 30 words of prose",
	Run:  run,
}
