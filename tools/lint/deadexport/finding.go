package deadexport

import (
	"fmt"
	"go/token"
)

const packageKind = "package"

// Finding is one exported name that no non-test code uses, or one package that
// no non-test code imports.
type Finding struct {
	// Pos is where the name is declared; its Filename is absolute.
	Pos token.Position
	// Kind is "func", "method", "type", "const", "var", "field" or "package".
	Kind string
	// Name is the declared identifier without its package or type.
	Name string
}

// String formats the finding as a compiler-style diagnostic.
func (f Finding) String() string {
	if f.Kind == packageKind {
		return fmt.Sprintf("%s: package %s is imported by no non-test code", f.Pos, f.Name)
	}
	return fmt.Sprintf("%s: exported %s %s is used by no non-test code", f.Pos, f.Kind, f.Name)
}
