package cohesion

// unit is a head with what is private to it.
type unit struct {
	head    *node
	members []*node
	// helpers counts the funcs among the members, and lines the lines of the
	// head and of those funcs.
	helpers int
	lines   int
}

func (u *unit) qualifies(l Limits) bool {
	return u.head.heads() && (u.helpers >= l.MinHelpers || u.helpers > 0 && u.lines >= l.MinLines)
}

// take makes the unit of a helper that has no file of its own part of u.
func (u *unit) take(sub *unit) {
	u.members = append(append(u.members, sub.head), sub.members...)
	u.helpers += sub.helpers
	u.lines += sub.lines
	if sub.head.kind == funcKind {
		u.helpers++
	}
}
