package settings_test

import (
	"errors"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

// sample is a settings struct with a scalar, an array of strings, an array of
// tables and a rule across keys, which the tests merge a table over.
type sample struct {
	Max   int64        `json:"max"`
	Name  string       `json:"name"`
	On    bool         `json:"on"`
	Globs []string     `json:"globs"`
	Items []sampleItem `json:"items"`
}

func defaultSample() sample {
	return sample{
		Max:   10,
		Name:  "n",
		Globs: []string{"g"},
		Items: []sampleItem{{Glob: "a", Mode: "lines"}, {Glob: "b"}},
	}
}

// Validate has the rules of one key, of the elements and across keys.
func (s sample) Validate() error {
	return errors.Join(
		settings.Field("max", settings.AtLeast(s.Max, 1)),
		settings.Field("name", settings.OneOf(s.Name, "n", "m")),
		settings.Elems("items", s.Items, func(i sampleItem) error {
			return settings.Field("glob", settings.NotEmpty(i.Glob))
		}),
		s.across(),
	)
}

func (s sample) across() error {
	if s.On && !slices.Contains(s.Globs, "g") {
		return errors.New("on needs the glob g")
	}
	return nil
}
