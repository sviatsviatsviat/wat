package setting_test

import (
	"errors"
	"slices"

	"github.com/sviatsviatsviat/wat/internal/setting"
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
		setting.Field("max", setting.AtLeast(s.Max, 1)),
		setting.Field("name", setting.OneOf(s.Name, "n", "m")),
		setting.Elems("items", s.Items, func(i sampleItem) error {
			return setting.Field("glob", setting.NotEmpty(i.Glob))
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
