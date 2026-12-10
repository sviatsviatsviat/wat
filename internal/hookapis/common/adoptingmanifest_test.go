package common

// adoptingManifest adopts every hook as native, or none when native is nil.
type adoptingManifest struct{ native Hook }

func (m adoptingManifest) Adopt(Hook) (Hook, bool) { return m.native, m.native != nil }
