package common

type adoptingManifest struct{ native Hook }

func (m adoptingManifest) Adopt(Hook) (Hook, bool) { return m.native, m.native != nil }
