package privatedoc

import (
	"go/ast"
	"go/token"
	"slices"

	"golang.org/x/tools/go/analysis"
)

func run(pass *analysis.Pass) (any, error) {
	for _, file := range pass.Files {
		checkDetached(pass, file)
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if !d.Name.IsExported() || !exportedReceiver(d) {
					report(pass, d.Doc, trailing(pass.Fset, file, d))
				}
			case *ast.GenDecl:
				checkGen(pass, d)
			}
		}
	}
	return nil, nil
}

func exportedReceiver(d *ast.FuncDecl) bool {
	return d.Recv == nil || ast.IsExported(typeName(d.Recv.List[0].Type))
}

func typeName(expr ast.Expr) string {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return e.Sel.Name
	case *ast.StarExpr:
		return typeName(e.X)
	case *ast.IndexExpr:
		return typeName(e.X)
	case *ast.IndexListExpr:
		return typeName(e.X)
	}
	return ""
}

func trailing(fset *token.FileSet, file *ast.File, d *ast.FuncDecl) *ast.CommentGroup {
	line := fset.Position(d.End()).Line
	for _, group := range file.Comments {
		if group.Pos() >= d.End() && fset.Position(group.Pos()).Line == line {
			return group
		}
	}
	return nil
}

func exportedField(field *ast.Field) bool {
	if len(field.Names) == 0 {
		return ast.IsExported(typeName(field.Type))
	}
	return slices.ContainsFunc(field.Names, (*ast.Ident).IsExported)
}

func eachFieldList(node ast.Node, visit func(*ast.FieldList)) {
	ast.Inspect(node, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.FuncLit, *ast.FuncType:
			return false
		case *ast.StructType:
			visit(t.Fields)
			return false
		case *ast.InterfaceType:
			visit(t.Methods)
			return false
		}
		return true
	})
}
