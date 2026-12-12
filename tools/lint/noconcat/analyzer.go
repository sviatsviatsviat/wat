package noconcat

import (
	"golang.org/x/tools/go/analysis"
)

// Analyzer reports concatenation that fmt.Sprintf, strings.Builder or a raw
// literal should replace, with fixes where safe. It needs type information.
var Analyzer = &analysis.Analyzer{
	Name: "noconcat",
	Doc:  "reports string concatenation that fmt.Sprintf, strings.Builder or a raw string literal should replace",
	Run:  run,
}
