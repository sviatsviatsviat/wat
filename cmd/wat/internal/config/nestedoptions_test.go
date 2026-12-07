package config

import "github.com/sviatsviatsviat/wat/internal/setting"

// nestedOptions are the settings of the nested check of nestedModules: an
// array of tables.
type nestedOptions struct{ Rules []nestedLimit }

func (o *nestedOptions) Bind(b *setting.Binder) {
	setting.Tables(b, rulesKey, &o.Rules, []nestedLimit{}, "", func(b *setting.Binder, l *nestedLimit) {
		b.String("glob", &l.Glob, "", "")
		b.String("compare", &l.Compare, "", "")
	})
}
