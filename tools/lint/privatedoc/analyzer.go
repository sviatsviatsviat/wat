package privatedoc

import (
	"golang.org/x/tools/go/analysis"
)

// Analyzer reports each comment with prose on a declaration that is not
// exported, with a fix that deletes the prose. It needs syntax only.
var Analyzer = &analysis.Analyzer{
	Name: "privatedoc",
	Doc:  "reports prose on unexported declarations",
	Run:  run,
}
