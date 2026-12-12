package analyzercmd

import (
	"fmt"
	"go/token"
)

type finding struct {
	pos     token.Position
	message string
	edits   []edit
}

func (f finding) String() string { return fmt.Sprintf("%s: %s", f.pos, f.message) }
