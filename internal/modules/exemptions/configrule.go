package exemptions

import (
	"regexp"
)

type configRule struct {
	glob    string
	lines   bool
	protect *regexp.Regexp
}
