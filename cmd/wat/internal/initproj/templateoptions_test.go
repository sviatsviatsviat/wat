package initproj

import "github.com/sviatsviatsviat/wat/internal/setting"

type templateOptions struct {
	Limit int64
	Skip  []string
}

func (o *templateOptions) Bind(b *setting.Binder) {
	b.Int("limit", &o.Limit, 512, "The limit,\nin KiB.")
	b.Strings("skip", &o.Skip, []string{}, "Globs to skip.")
}
