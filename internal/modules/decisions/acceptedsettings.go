package decisions

import (
	"slices"

	"github.com/sviatsviatsviat/wat/internal/core/settings"
	"github.com/sviatsviatsviat/wat/internal/modules/internal/rules"
)

type acceptedSettings struct {
	Enabled bool     `json:"enabled"`
	Records []string `json:"records"`
	Cite    string   `json:"cite"`
}

func (s acceptedSettings) Validate() error {
	return settings.Field("records", settings.Each(s.Records, rules.GlobCheck))
}

func (s acceptedSettings) isRecord(path string) bool {
	return slices.ContainsFunc(s.Records, func(g string) bool { return rules.GlobMatch(g, path) })
}
