package deadexport

import "go/types"

func implements(methods map[string]*types.Func, iface *types.Interface) bool {
	for want := range iface.Methods() {
		have := methods[want.Name()]
		if have == nil || !matches(have.Signature(), want.Signature()) {
			return false
		}
	}
	return true
}

func matches(have, want *types.Signature) bool {
	// A type parameter stands for a type that only instantiation names.
	if generic(have) || generic(want) {
		return have.Params().Len() == want.Params().Len() && have.Results().Len() == want.Results().Len()
	}
	return types.Identical(have, want)
}

func generic(typ types.Type) bool {
	switch t := types.Unalias(typ).(type) {
	case *types.TypeParam:
		return true
	case *types.Named:
		for i := range t.TypeArgs().Len() {
			if generic(t.TypeArgs().At(i)) {
				return true
			}
		}
	case *types.Signature:
		return generic(t.Params()) || generic(t.Results())
	case *types.Tuple:
		for v := range t.Variables() {
			if generic(v.Type()) {
				return true
			}
		}
	case *types.Map:
		return generic(t.Key()) || generic(t.Elem())
	case interface{ Elem() types.Type }:
		return generic(t.Elem())
	}
	return false
}
