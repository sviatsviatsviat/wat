package modules

type stubConfig struct{ off bool }

func (c stubConfig) BindSettings(name string, s any) {
	if c.off && name == "gh" {
		s.(*ghSettings).Enabled = false
	}
}
