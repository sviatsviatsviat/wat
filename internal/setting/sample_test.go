package setting_test

import (
	"errors"
	"strings"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// sample binds every kind of key, with an array of tables declared before the
// last scalar to show that a Doc writes it last.
type sample struct {
	Max     int64
	On      bool
	Name    string
	Mode    string
	Globs   []string
	Entries []entry
	After   string
}

func (s *sample) Bind(b *setting.Binder) {
	b.Int(keyMax, &s.Max, 5, "The limit.", setting.AtLeast(1))
	b.Bool("on", &s.On, true, "Whether it is on.")
	b.String(keyName, &s.Name, "n", "A name.", setting.NotEmpty)
	b.Enum(keyMode, &s.Mode, "a", "The mode.", "a", "b", "c")
	b.Strings(keyGlobs, &s.Globs, []string{"g"}, "The globs.", func(g string) error {
		if strings.HasPrefix(g, "!") {
			return errors.New("bad glob " + g)
		}
		return nil
	})
	setting.Tables(b, keyEntries, &s.Entries, []entry{{Glob: "d", Compare: compareLines}}, "The entries.", bindEntry)
	b.String(keyAfter, &s.After, "z", "Declared after the array of tables.")
}
