package exemptions

import (
	"regexp"
)

// configRule is a compiled configEntry.
type configRule struct {
	glob string
	// lines compares trimmed lines, not quoted values.
	lines bool
	// protect is nil when every removed value counts.
	protect *regexp.Regexp
}
