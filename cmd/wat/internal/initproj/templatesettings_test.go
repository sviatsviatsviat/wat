package initproj

import "github.com/sviatsviatsviat/wat/internal/setting"

type templateSettings struct {
	Mode  string
	Rules []templateRule
	Paths []string
}

func (s *templateSettings) Bind(b *setting.Binder) {
	b.String("mode", &s.Mode, "lax", "How strict\nto be.")
	setting.Tables(b, "rules", &s.Rules, []templateRule{{Glob: "*.go", Compare: "lines"}, {Glob: "*.md"}}, "Files\nto judge.", bindTemplateRule)
	b.Strings("paths", &s.Paths, []string{"a"}, "")
}
