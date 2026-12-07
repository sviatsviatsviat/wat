package deadexport

import "go/token"

// span is a stretch of source whose references to a name do not use it.
type span struct{ from, to token.Pos }
