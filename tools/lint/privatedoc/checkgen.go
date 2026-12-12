package privatedoc

import (
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
)

func checkGen(pass *analysis.Pass, d *ast.GenDecl) {
	if d.Tok == token.IMPORT {
		return
	}
	exported := false
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			private := !s.Name.IsExported()
			if private {
				report(pass, s.Doc, s.Comment)
			}
			exported = exported || !private
			checkMembers(pass, s.Type, private)
		case *ast.ValueSpec:
			private := !slices.ContainsFunc(s.Names, (*ast.Ident).IsExported)
			if private {
				report(pass, s.Doc, s.Comment)
			}
			exported = exported || !private
			if s.Type != nil {
				checkMembers(pass, s.Type, private)
			}
			for _, value := range s.Values {
				checkMembers(pass, value, private)
			}
		}
	}
	if !exported {
		report(pass, d.Doc)
	}
}

func checkMembers(pass *analysis.Pass, node ast.Node, private bool) {
	ast.Inspect(node, func(n ast.Node) bool {
		var fields *ast.FieldList
		switch t := n.(type) {
		case *ast.FuncLit, *ast.FuncType:
			return false
		case *ast.StructType:
			fields = t.Fields
		case *ast.InterfaceType:
			fields = t.Methods
		default:
			return true
		}
		for _, field := range fields.List {
			hidden := private || !exportedField(field)
			if hidden {
				report(pass, field.Doc, field.Comment)
			}
			checkMembers(pass, field.Type, hidden)
		}
		return false
	})
}

func exportedField(field *ast.Field) bool {
	if len(field.Names) == 0 {
		return ast.IsExported(typeName(field.Type))
	}
	return slices.ContainsFunc(field.Names, (*ast.Ident).IsExported)
}
