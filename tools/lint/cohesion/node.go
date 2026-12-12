package cohesion

import (
	"go/ast"
	"slices"
)

type node struct {
	name      *ast.Ident
	kind      string
	lines     int
	methods   bool
	wholeGrp  bool
	generated bool
	used      bool
	uses      []*node
	users     map[*node]bool
	outside   []user
}

func (n *node) heads() bool { return n.kind == funcKind || n.methods }

func (n *node) usedBy(from *node) {
	switch {
	case from == nil:
		n.used = true
	case from != n && !n.users[from]:
		n.users[from] = true
		from.uses = append(from.uses, n)
	}
}

func (n *node) addOutside(u user) {
	if !slices.Contains(n.outside, u) {
		n.outside = append(n.outside, u)
	}
}
