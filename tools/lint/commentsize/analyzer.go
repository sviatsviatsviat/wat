package commentsize

import (
	"golang.org/x/tools/go/analysis"
)

// Analyzer reports each comment group of more than MaxWords words of prose,
// except the package overview. It needs syntax only and offers no fix: what to
// cut is a decision of the author.
var Analyzer = &analysis.Analyzer{
	Name: "commentsize",
	Doc:  "reports a comment of more than 60 words of prose",
	Run:  run,
}
