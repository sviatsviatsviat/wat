package cohesion

type unit struct {
	head    *node
	members []*node
	helpers int
	lines   int
}

func (u *unit) qualifies(l Limits) bool {
	return u.head.heads() && (u.helpers >= l.MinHelpers || u.helpers > 0 && u.lines >= l.MinLines)
}

func (u *unit) take(sub *unit) {
	u.members = append(append(u.members, sub.head), sub.members...)
	u.helpers += sub.helpers
	u.lines += sub.lines
	if sub.head.kind == funcKind {
		u.helpers++
	}
}
