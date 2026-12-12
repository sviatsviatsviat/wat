package cohesion

import "slices"

func dominators(nodes []*node) (idom map[*node]*node, root *node) {
	root = &node{}
	for _, n := range nodes {
		if n.used || n.methods || len(n.users) == 0 {
			root.uses = append(root.uses, n)
		}
	}
	order := reversePostorder(root)
	number := map[*node]int{}
	preds := map[*node][]*node{}
	for i, n := range order {
		number[n] = i
		for _, u := range n.uses {
			preds[u] = append(preds[u], n)
		}
	}
	idom = map[*node]*node{root: root}
	for changed := true; changed; {
		changed = false
		for _, n := range order[1:] {
			if d := nearest(preds[n], idom, number); idom[n] != d {
				idom[n] = d
				changed = true
			}
		}
	}
	delete(idom, root)
	return idom, root
}

func reversePostorder(root *node) []*node {
	var order []*node
	seen := map[*node]bool{}
	var visit func(*node)
	visit = func(n *node) {
		seen[n] = true
		for _, u := range n.uses {
			if !seen[u] {
				visit(u)
			}
		}
		order = append(order, n)
	}
	visit(root)
	slices.Reverse(order)
	return order
}

func nearest(preds []*node, idom map[*node]*node, number map[*node]int) *node {
	var out *node
	for _, p := range preds {
		if idom[p] == nil {
			continue
		}
		if out == nil {
			out = p
			continue
		}
		for p != out {
			for number[p] > number[out] {
				p = idom[p]
			}
			for number[out] > number[p] {
				out = idom[out]
			}
		}
	}
	return out
}
