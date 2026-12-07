package cohesion

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	typeKind  = "type"
	constKind = "const"
)

// graph is the nodes of one package and which of them uses which.
type graph struct {
	pkg *packages.Package
	// nodes holds the nodes in source order.
	nodes []*node
	// byPos finds a node by the position of a name it declares.
	byPos map[token.Pos]*node
	// structs holds the types that are structs, which name the class files.
	structs map[*node]bool
}

func (g *graph) add(n *node, names ...*ast.Ident) {
	n.users = map[*node]bool{}
	g.nodes = append(g.nodes, n)
	for _, name := range names {
		g.byPos[name.Pos()] = n
	}
}

func (g *graph) addFunc(d *ast.FuncDecl, generated bool) {
	if d.Recv == nil && d.Name.Name != "init" && d.Name.Name != "_" {
		g.add(&node{name: d.Name, kind: funcKind, lines: g.lines(d), generated: generated}, d.Name)
	}
}

func (g *graph) lines(n ast.Node) int {
	return g.pkg.Fset.Position(n.End()).Line - g.pkg.Fset.Position(n.Pos()).Line + 1
}

func (g *graph) addGen(d *ast.GenDecl, generated bool) {
	if d.Tok != token.TYPE && together(d) {
		var names []*ast.Ident
		for _, s := range d.Specs {
			names = append(names, declared(s.(*ast.ValueSpec).Names)...)
		}
		if len(names) > 0 {
			first := d.Specs[0].(*ast.ValueSpec).Names[0]
			g.add(&node{name: first, kind: d.Tok.String(), wholeGrp: true, generated: generated}, names...)
		}
		return
	}
	for _, s := range d.Specs {
		switch s := s.(type) {
		case *ast.TypeSpec:
			n := &node{name: s.Name, kind: typeKind, generated: generated}
			g.add(n, s.Name)
			if _, ok := s.Type.(*ast.StructType); ok {
				g.structs[n] = true
			}
		case *ast.ValueSpec:
			if names := declared(s.Names); len(names) > 0 {
				g.add(&node{name: s.Names[0], kind: d.Tok.String(), generated: generated}, names...)
			}
		}
	}
}

// declared is the names that are not blank.
func declared(names []*ast.Ident) []*ast.Ident {
	return slices.DeleteFunc(slices.Clone(names), func(id *ast.Ident) bool { return id.Name == "_" })
}

// declarations calls do for each part of the package's syntax with the node it
// belongs to, which is nil for an init func and a blank declaration.
func (g *graph) declarations(do func(owner *node, name string, isFunc bool, syntax ast.Node)) {
	for _, f := range g.pkg.Syntax {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				do(g.owner(d), d.Name.Name, true, d)
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						do(g.byPos[s.Name.Pos()], s.Name.Name, false, s)
					case *ast.ValueSpec:
						do(g.valueOwner(s), s.Names[0].Name, false, s)
					}
				}
			}
		}
	}
}

func (g *graph) owner(d *ast.FuncDecl) *node {
	if d.Recv == nil {
		return g.byPos[d.Name.Pos()]
	}
	f, ok := g.pkg.TypesInfo.Defs[d.Name].(*types.Func)
	if !ok {
		return nil
	}
	t := f.Signature().Recv().Type()
	if ptr, ok := t.(*types.Pointer); ok {
		t = ptr.Elem()
	}
	named, ok := types.Unalias(t).(*types.Named)
	if !ok {
		return nil
	}
	n := g.byPos[named.Obj().Pos()]
	if n != nil {
		n.methods = true
		n.lines += g.lines(d)
	}
	return n
}

func (g *graph) valueOwner(s *ast.ValueSpec) *node {
	for _, name := range s.Names {
		if n := g.byPos[name.Pos()]; n != nil {
			return n
		}
	}
	return nil
}

// borrowed reports the exported funcs whose only use is one func of another
// package.
func (g *graph) borrowed() []Finding {
	var out []Finding
	for _, n := range g.nodes {
		if n.kind != funcKind || !n.name.IsExported() || len(n.users) > 0 || len(n.outside) != 1 || !n.outside[0].isFunc {
			continue
		}
		out = append(out, Finding{
			Pos: g.pkg.Fset.Position(n.name.Pos()),
			Message: fmt.Sprintf("exported func %s is used only by %s of package %s, which it belongs with",
				n.name.Name, n.outside[0].name, n.outside[0].pkg),
		})
	}
	return out
}

// units returns the units of the package that need a file of their own, in the
// order their heads are declared, inner units first.
func (g *graph) units(limits Limits) []*unit {
	idom, root := dominators(g.nodes)
	private := map[*node][]*node{}
	for _, n := range g.nodes {
		if d := idom[n]; d != nil {
			private[d] = append(private[d], n)
		}
	}
	var out []*unit
	var collect func(head *node) *unit
	collect = func(head *node) *unit {
		u := &unit{head: head, lines: head.lines}
		for _, n := range private[head] {
			switch sub := collect(n); {
			case sub.qualifies(limits):
				out = append(out, sub)
			case !n.methods:
				u.take(sub)
			}
		}
		return u
	}
	for _, n := range private[root] {
		if u := collect(n); u.qualifies(limits) {
			out = append(out, u)
		}
	}
	return out
}

// misplaced reports the declarations of the units that are not in the file of
// their unit.
func (g *graph) misplaced(units []*unit) []Finding {
	classFiles := map[string]bool{}
	for n := range g.structs {
		if n.methods {
			classFiles[g.file(n)] = true
		}
	}
	var out []Finding
	for _, u := range units {
		out = append(out, g.unitFindings(u, classFiles)...)
	}
	return out
}

func (g *graph) file(n *node) string { return g.pkg.Fset.Position(n.name.Pos()).Filename }

func (g *graph) unitFindings(u *unit, classFiles map[string]bool) []Finding {
	target := strings.ToLower(u.head.name.Name) + ".go"
	decls := u.members
	if u.head.methods {
		target = filepath.Base(g.file(u.head))
	} else {
		decls = append([]*node{u.head}, decls...)
	}
	if u.head.generated {
		return nil
	}
	var moves []Move
	var out []Finding
	for _, n := range decls {
		pos := g.pkg.Fset.Position(n.name.Pos())
		path := filepath.Join(filepath.Dir(pos.Filename), target)
		if n.generated || pos.Filename == path || n.kind == typeKind && classFiles[path] {
			continue
		}
		moves = append(moves, Move{Path: pos.Filename, Offset: pos.Offset, Target: target, WholeGroup: n.wholeGrp})
		message := fmt.Sprintf("%s %s is used only within the unit of %s and belongs in %s",
			n.kind, n.name.Name, u.head.name.Name, target)
		if n == u.head {
			message = fmt.Sprintf("func %s and its %d helpers form a unit, which belongs in %s",
				n.name.Name, u.helpers, target)
		}
		out = append(out, Finding{Pos: pos, Message: message})
	}
	for i := range out {
		out[i].Moves = moves
	}
	return out
}

// together reports whether the specs of a const or var group are one node: a
// documented group is cohesive as it stands, and constants that take their value
// from their place cannot be taken apart.
func together(d *ast.GenDecl) bool {
	return len(d.Specs) > 1 && (d.Doc != nil || d.Tok == token.CONST && positional(d))
}

// positional reports whether a const group has values that depend on the place
// of a constant in it: an iota or an omitted value.
func positional(d *ast.GenDecl) bool {
	return slices.ContainsFunc(d.Specs, func(s ast.Spec) bool {
		values := s.(*ast.ValueSpec).Values
		return len(values) == 0 || slices.ContainsFunc(values, usesIota)
	})
}
