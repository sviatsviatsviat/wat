package config

import (
	"errors"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// sampleOptions are the settings of the size check of the test modules.
type sampleOptions struct {
	Limit int64    `json:"limit"`
	Names []string `json:"names"`
	Plain string   `json:"plain"`
}

func defaultSampleOptions() sampleOptions {
	return sampleOptions{Limit: 10, Names: []string{}, Plain: "p"}
}

// Validate rejects a negative limit and an empty plain.
func (o sampleOptions) Validate() error {
	var negative error
	if o.Limit < 0 {
		negative = errors.New("must not be negative")
	}
	return errors.Join(setting.Field("limit", negative), setting.Field("plain", setting.NotEmpty(o.Plain)))
}
