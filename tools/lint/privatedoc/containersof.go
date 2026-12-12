package privatedoc

import (
	"go/ast"
	"go/token"
	"slices"
)

func containersOf(file *ast.File) []container {
	top := container{from: file.Name.End(), to: file.FileEnd}
	var inner []container
	for _, decl := range file.Decls {
		private := false
		switch d := decl.(type) {
		case *ast.FuncDecl:
			private = !d.Name.IsExported() || !exportedReceiver(d)
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				break
			}
			group := container{from: d.Lparen, to: d.Rparen}
			for _, spec := range d.Specs {
				hidden := !exportedSpec(spec)
				group.members = append(group.members, member{node: spec, private: hidden})
				inner = append(inner, fieldContainers(spec, hidden)...)
			}
			private = !slices.ContainsFunc(d.Specs, exportedSpec)
			if d.Lparen.IsValid() {
				group.private = private
				inner = append(inner, group)
			}
		}
		top.members = append(top.members, member{node: decl, private: private})
	}
	return append([]container{top}, inner...)
}

func exportedSpec(spec ast.Spec) bool {
	switch s := spec.(type) {
	case *ast.TypeSpec:
		return s.Name.IsExported()
	case *ast.ValueSpec:
		return slices.ContainsFunc(s.Names, (*ast.Ident).IsExported)
	}
	return false
}

func fieldContainers(node ast.Node, private bool) []container {
	var out []container
	eachFieldList(node, func(fields *ast.FieldList) {
		list := container{from: fields.Opening, to: fields.Closing, private: private}
		for _, field := range fields.List {
			hidden := private || !exportedField(field)
			list.members = append(list.members, member{node: field, private: hidden})
			out = append(out, fieldContainers(field.Type, hidden)...)
		}
		out = append(out, list)
	})
	return out
}

type container struct {
	from, to token.Pos
	private  bool
	members  []member
}
