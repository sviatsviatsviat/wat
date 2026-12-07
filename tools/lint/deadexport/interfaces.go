package deadexport

import (
	"go/types"
	"strings"

	"golang.org/x/tools/go/packages"
)

// requirement is a method that a type needs so that it can be used as iface.
type requirement struct {
	iface *types.Interface
	name  string
}

// implements compares method names and their parameter and result counts, not
// types: types.Implements cannot judge a generic type or constraint.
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

// outside lists the methods of error and of the exported interfaces of the
// packages that the module imports from outside itself.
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
