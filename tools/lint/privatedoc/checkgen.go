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
	eachFieldList(node, func(fields *ast.FieldList) {
		for _, field := range fields.List {
			hidden := private || !exportedField(field)
			if hidden {
				report(pass, field.Doc, field.Comment)
			}
			checkMembers(pass, field.Type, hidden)
		}
	})
}
