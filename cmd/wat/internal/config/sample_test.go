package config

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/settings"
)

// sample is the settings of a module of the tests: a switch, a number, an array
// and a string.
type sample struct {
	Enabled bool     `json:"enabled"`
	Limit   int64    `json:"limit"`
	Names   []string `json:"names"`
	Plain   string   `json:"plain"`
}

func defaultSample() sample {
	return sample{Enabled: true, Limit: 10, Names: []string{}, Plain: "p"}
}

// Validate rejects a negative limit and an empty plain.
func (s sample) Validate() error {
	var negative error
	if s.Limit < 0 {
		negative = errors.New("must not be negative")
	}
	return errors.Join(settings.Field("limit", negative), settings.Field("plain", settings.NotEmpty(s.Plain)))
}
