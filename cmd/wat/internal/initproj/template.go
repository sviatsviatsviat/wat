package initproj

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Template returns the content of the .wat/<module>.toml that Init writes for
// m: a header naming the module and, for every check in the module's order,
// its summary as a comment above a table that enables it and sets each setting
// of the check at its default, after the setting's description as a comment. A
// module with Settings then gets a [hooks] table that sets each setting the
// same way, with each setting that defaults to a non-empty array of tables
// written last, as one [[hooks.<key>]] block for each element; a module without
// gets none. The error is non-nil when a check's settings or the module's
// settings cannot be written (setting.Write, config.Render).
func Template(m modules.Module) (string, error) {
	var b strings.Builder
	b.WriteString("# " + m.Name)
	if m.Summary != "" {
		b.WriteString(": " + oneLine(m.Summary))
	}
	b.WriteString("\n#\n# This file's presence enables the module and its hooks. A check without a table\n# here is off; set enabled = false to switch one off.\n")
	for _, c := range m.Checks {
		b.WriteString("\n")
		if c.Summary != "" {
			b.WriteString("# " + oneLine(c.Summary) + "\n")
		}
		b.WriteString("[checks." + c.Name + "]\nenabled = true\n")
		keys, err := render("check "+c.Name, "checks."+c.Name, c)
		if err != nil {
			return "", err
		}
		b.WriteString(keys)
	}
	if m.Settings != nil {
		keys, err := render("module "+m.Name, "hooks", m.Settings())
		if err != nil {
			return "", err
		}
		b.WriteString("\n# Settings that all of the module's hooks share.\n[hooks]\n" + keys)
	}
	return b.String(), nil
}

// render returns the TOML of the settings s, at their defaults, of the table
// named table. It is empty when s binds no key, as for a check made by
// checksapi.Plain. what names the owner in an error.
func render(what, table string, s setting.Settings) (string, error) {
	doc, err := setting.Write(s)
	if err != nil {
		return "", fmt.Errorf("%s settings: %w", what, err)
	}
	out, err := config.Render(table, doc)
	if err != nil {
		return "", fmt.Errorf("%s settings: %w", what, err)
	}
	return out, nil
}

// oneLine keeps a summary on one comment line, so that it cannot end the
// comment and leave text that is not TOML.
func oneLine(s string) string {
	return strings.Join(strings.Fields(s), " ")
}
