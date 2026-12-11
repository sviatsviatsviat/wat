package docs

import "github.com/sviatsviatsviat/wat/internal/modules"

// Register adds the module's check, which is enabled by default, to r.
func Register(r *modules.Registry) {
	r.PlainCheck("docs", true, "links", "Relative links in Markdown files point to files of the repository.", checkLinks)
}
