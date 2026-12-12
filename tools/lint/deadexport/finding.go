package deadexport

import (
	"fmt"
	"go/token"
)

// Finding is one exported name that no non-test code uses, in the sense of the
// package overview, or one package that no non-test code imports.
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
	by := "no non-test code"
	if needsOtherPackage(f.Kind) {
		by = "no non-test code of another package"
	}
	return fmt.Sprintf("%s: exported %s %s is used by %s", f.Pos, f.Kind, f.Name, by)
}

func needsOtherPackage(kind string) bool {
	return kind == "func" || kind == "const" || kind == "var"
}
