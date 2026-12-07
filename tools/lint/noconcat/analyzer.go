package noconcat

import (
	"golang.org/x/tools/go/analysis"
)

// Analyzer reports a string joined from three or more operands with +, a string
// that appends to itself, and a multiline string joined from literals, with
// fixes where a rewrite is safe. It needs type information.
var Analyzer = &analysis.Analyzer{
	Name: "noconcat",
	Doc:  "reports string concatenation that fmt.Sprintf, strings.Builder or a raw string literal should replace",
	Run:  run,
}
