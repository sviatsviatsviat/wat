package common

type stubOnlyManifest struct{ native Hook }

func (m stubOnlyManifest) Adopt(h Hook) (Hook, bool) {
	_, ok := h.(stubHook)
	return m.native, ok
}
