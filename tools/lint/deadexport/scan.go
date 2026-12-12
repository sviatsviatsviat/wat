package deadexport

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"

	"golang.org/x/tools/go/packages"
	"golang.org/x/tools/go/types/typeutil"
)

type scan struct {
	fset  *token.FileSet
	names map[token.Pos]Finding
	own   map[token.Pos][]span
	calls []*types.Func
}

func (s *scan) declare(p *packages.Package) {
	for id, o := range p.TypesInfo.Defs {
		if o == nil || !id.IsExported() {
			continue
		}
		if k := kind(o); k != "" {
			s.names[id.Pos()] = Finding{Pos: s.fset.Position(id.Pos()), Kind: k, Name: id.Name}
		}
	}
	for _, file := range p.Syntax {
		ast.Inspect(file, func(n ast.Node) bool {
			switch decl := n.(type) {
			case *ast.FuncDecl:
				s.declareFunc(p.TypesInfo, decl)
			case *ast.TypeSpec:
				s.exclude(p.TypesInfo.Defs[decl.Name], decl)
			case *ast.CompositeLit:
				s.unkeyed(p.TypesInfo, decl)
			case *ast.CallExpr:
				s.encoded(p.TypesInfo, decl)
			}
			return true
		})
	}
}

func (s *scan) declareFunc(info *types.Info, decl *ast.FuncDecl) {
	s.exclude(info.Defs[decl.Name], decl)
	if decl.Recv == nil {
		return
	}
	ast.Inspect(decl.Recv, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			s.exclude(info.Uses[id], decl.Recv)
		}
		return true
	})
}

func (s *scan) exclude(o types.Object, n ast.Node) {
	if o != nil {
		s.own[o.Pos()] = append(s.own[o.Pos()], span{from: n.Pos(), to: n.End()})
	}
}

func (s *scan) unkeyed(info *types.Info, lit *ast.CompositeLit) {
	if len(lit.Elts) == 0 {
		return
	}
	if _, keyed := lit.Elts[0].(*ast.KeyValueExpr); keyed {
		return
	}
	typ := info.Types[lit].Type
	if ptr, ok := typ.Underlying().(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	if st, ok := typ.Underlying().(*types.Struct); ok {
		for field := range st.Fields() {
			s.use(field)
		}
	}
}

func (s *scan) use(o types.Object) { delete(s.names, origin(o).Pos()) }

func (s *scan) references(p *packages.Package) {
	for id, o := range p.TypesInfo.Uses {
		o = origin(o)
		// What only its own package uses needs no export. Types, methods and
		// fields can reach another package without it naming them.
		if within(s.own[o.Pos()], id.Pos()) || (o.Pkg() == p.Types && needsOtherPackage(kind(o))) {
			continue
		}
		if f, ok := o.(*types.Func); ok {
			if recv := f.Signature().Recv(); recv != nil && types.IsInterface(recv.Type()) {
				s.calls = append(s.calls, f)
			}
		}
		s.use(o)
	}
}

func (s *scan) findings() []Finding {
	out := make([]Finding, 0, len(s.names))
	for _, f := range s.names {
		out = append(out, f)
	}
	return out
}

func (s *scan) encoded(info *types.Info, call *ast.CallExpr) {
	f := typeutil.StaticCallee(info, call)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "encoding/json" ||
		!slices.Contains([]string{"Marshal", "MarshalIndent", "Encode"}, f.Name()) || len(call.Args) == 0 {
		return
	}
	s.written(info.TypeOf(call.Args[0]), map[types.Type]bool{})
}

func (s *scan) written(typ types.Type, seen map[types.Type]bool) {
	if seen[typ] {
		return
	}
	seen[typ] = true
	switch t := typ.Underlying().(type) {
	case *types.Pointer:
		s.written(t.Elem(), seen)
	case *types.Slice:
		s.written(t.Elem(), seen)
	case *types.Array:
		s.written(t.Elem(), seen)
	case *types.Map:
		s.written(t.Elem(), seen)
	case *types.Struct:
		for i := range t.NumFields() {
			field := t.Field(i)
			if reflect.StructTag(t.Tag(i)).Get("json") == "-" || !field.Exported() && !field.Embedded() {
				continue
			}
			s.use(field)
			s.written(field.Type(), seen)
		}
	}
}

func (s *scan) commands(pkgs []*packages.Package) {
	for _, p := range pkgs {
		for _, o := range p.TypesInfo.Defs {
			name, ok := o.(*types.TypeName)
			if !ok {
				continue
			}
			st, ok := name.Type().Underlying().(*types.Struct)
			if !ok {
				continue
			}
			for i := range st.NumFields() {
				if _, tagged := reflect.StructTag(st.Tag(i)).Lookup("cmd"); tagged {
					s.use(st.Field(i))
					s.useRun(st.Field(i).Type())
				}
			}
		}
	}
}

func (s *scan) useRun(typ types.Type) {
	if ptr, ok := typ.(*types.Pointer); ok {
		typ = ptr.Elem()
	}
	for sel := range types.NewMethodSet(types.NewPointer(typ)).Methods() {
		if sel.Obj().Name() == "Run" {
			s.use(sel.Obj())
		}
	}
}

func (s *scan) interfaceUses(pkgs []*packages.Package) {
	required := outside(pkgs)
	for _, f := range s.calls {
		if iface, ok := f.Signature().Recv().Type().Underlying().(*types.Interface); ok {
			required = append(required, requirement{iface: iface, name: f.Name()})
		}
	}
	for _, p := range pkgs {
		for _, o := range p.TypesInfo.Defs {
			if name, ok := o.(*types.TypeName); ok && !types.IsInterface(name.Type()) {
				s.satisfy(name.Type(), required)
			}
		}
	}
}

func (s *scan) satisfy(typ types.Type, required []requirement) {
	methods := map[string]*types.Func{}
	for sel := range types.NewMethodSet(types.NewPointer(typ)).Methods() {
		if method, ok := sel.Obj().(*types.Func); ok {
			methods[method.Name()] = method
		}
	}
	if len(methods) == 0 {
		return
	}
	for _, r := range required {
		if method := methods[r.name]; method != nil && implements(methods, r.iface) {
			s.use(method)
		}
	}
}

func origin(o types.Object) types.Object {
	switch v := o.(type) {
	case *types.Func:
		return v.Origin()
	case *types.Var:
		return v.Origin()
	}
	return o
}

func kind(o types.Object) string {
	packageLevel := o.Pkg() != nil && o.Parent() == o.Pkg().Scope()
	switch v := o.(type) {
	case *types.Func:
		if v.Signature().Recv() != nil {
			return "method"
		}
		return "func"
	case *types.TypeName:
		if _, param := v.Type().(*types.TypeParam); !param {
			return "type"
		}
	case *types.Const:
		if packageLevel {
			return "const"
		}
	case *types.Var:
		if v.IsField() && !v.Embedded() {
			return "field"
		}
		if packageLevel {
			return "var"
		}
	}
	return ""
}

func within(spans []span, pos token.Pos) bool {
	return slices.ContainsFunc(spans, func(s span) bool { return s.from <= pos && pos < s.to })
}

func implements(methods map[string]*types.Func, iface *types.Interface) bool {
	for want := range iface.Methods() {
		have := methods[want.Name()]
		if have == nil ||
			have.Signature().Params().Len() != want.Signature().Params().Len() ||
			have.Signature().Results().Len() != want.Signature().Results().Len() {
			return false
		}
	}
	return true
}

func outside(pkgs []*packages.Package) []requirement {
	inModule := map[string]bool{}
	for _, p := range pkgs {
		inModule[p.PkgPath] = true
	}
	required := methodsOf(types.Universe.Lookup("error").Type())
	seen := map[string]bool{}
	for _, p := range pkgs {
		for path, imported := range p.Imports {
			if inModule[path] || seen[path] || strings.HasSuffix(imported.Name, "test") {
				continue
			}
			seen[path] = true
			scope := imported.Types.Scope()
			for _, name := range scope.Names() {
				if o, ok := scope.Lookup(name).(*types.TypeName); ok && o.Exported() {
					required = append(required, methodsOf(o.Type())...)
				}
			}
		}
	}
	return required
}

func methodsOf(typ types.Type) []requirement {
	iface, ok := typ.Underlying().(*types.Interface)
	if !ok {
		return nil
	}
	var out []requirement
	for method := range iface.Methods() {
		out = append(out, requirement{iface: iface, name: method.Name()})
	}
	return out
}
