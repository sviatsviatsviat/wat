package common

type adoptingManifest struct{ native Hook }

func (m adoptingManifest) Adopt(h Hook) (Hook, bool) {
	_, portable := h.(stubHook)
	return m.native, portable && m.native != nil
}
