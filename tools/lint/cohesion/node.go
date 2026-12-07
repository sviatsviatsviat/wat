package cohesion

import (
	"go/ast"
	"slices"
)

// node is a package-level func, type, or const or var declaration: what a unit
// is made of. The methods of a type are part of its node.
type node struct {
	name *ast.Ident
	kind string
	// lines counts the lines of the func, or of the methods of the type.
	lines     int
	methods   bool
	wholeGrp  bool
	generated bool
	// used says that something outside the units of the package uses the node:
	// another package, an init func or a blank declaration.
	used  bool
	uses  []*node
	users map[*node]bool
	// outside holds the funcs and decls of other packages that use the node.
	outside []user
}

// heads reports whether the node can head a unit.
func (n *node) heads() bool { return n.kind == funcKind || n.methods }

// usedBy records that from uses n; a nil from is a use by no unit.
func (n *node) usedBy(from *node) {
	switch {
	case from == nil:
		n.used = true
	case from != n && !n.users[from]:
		n.users[from] = true
		from.uses = append(from.uses, n)
	}
}

// addOutside records a use by a declaration of another package, once for each.
func (n *node) addOutside(u user) {
	if !slices.Contains(n.outside, u) {
		n.outside = append(n.outside, u)
	}
}
