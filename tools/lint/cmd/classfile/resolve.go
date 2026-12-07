package main

import (
	"go/ast"
	"go/token"
)

// resolve turns the pending moves into the spans to cut and the text to add.
func resolve(p *plan) {
	groups := map[*ast.GenDecl][]pending{}
	for _, pd := range p.pending {
		if g := pd.move.Gen; pd.move.Func == nil && len(g.Specs) > 1 {
			groups[g] = append(groups[g], pd)
		}
	}
	for _, pd := range p.pending {
		m := pd.move
		switch {
		case m.Func != nil:
			end := trailing(pd, m.Func.End())
			p.cut(pd, m.Func.Doc, m.Func.Pos(), end)
			p.paste(pd, p.text(pd, m.Func.Doc, m.Func.Pos(), end))
		case len(m.Gen.Specs) == 1:
			end := trailing(pd, m.Gen.End())
			p.cut(pd, m.Gen.Doc, m.Gen.Pos(), end)
			p.paste(pd, p.text(pd, m.Gen.Doc, m.Gen.Pos(), end))
		case groups[m.Gen] != nil:
			resolveGroup(p, m.Gen, groups[m.Gen])
			delete(groups, m.Gen)
		}
	}
}

// resolveGroup moves some of the specs of a "type ( ... )" group, each as a
// declaration of its own. Emptying a group that has a doc comment was refused
// when the plan was settled.
func resolveGroup(p *plan, gen *ast.GenDecl, moved []pending) {
	whole := len(moved) == len(gen.Specs)
	for i, pd := range moved {
		spec := pd.move.Spec
		end := trailing(pd, spec.End())
		if whole {
			if i == 0 {
				p.cut(pd, nil, gen.Pos(), gen.End())
			}
		} else {
			p.cut(pd, spec.Doc, spec.Pos(), end)
		}
		decl := "type " + p.text(pd, nil, spec.Pos(), end)
		if spec.Doc != nil {
			decl = p.text(pd, nil, spec.Doc.Pos(), spec.Doc.End()) + "\n" + decl
		}
		p.paste(pd, decl)
	}
}

// start is the position a declaration's text begins at, doc comment included.
func start(doc *ast.CommentGroup, pos token.Pos) token.Pos {
	if doc != nil {
		return doc.Pos()
	}
	return pos
}
