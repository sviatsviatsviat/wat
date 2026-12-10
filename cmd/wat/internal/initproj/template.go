package initproj

import (
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// template returns the content of the .wat/<module>.toml that Init writes for
// the module that built m while it registered: a header naming the module,
// followed by its config header, when it set one, and, for every check it
// declared, in order, its summary as
// a comment above a table that enables it and sets each setting the check
// bound at its default, after the setting's description as a comment. A
// module that bound hook settings then gets a [hooks] table that sets each
// setting the same way, with each setting that defaults to a non-empty array
// of tables written last, as one [[hooks.<key>]] block for each element; a
// module that bound none gets no [hooks] table. The error is non-nil when a
// table cannot be written (setting.Write, config.Render).
func template(m *setting.Template) (string, error) {
	var b strings.Builder
	b.WriteString("# " + m.Name)
	if m.Header != "" {
		b.WriteString(": " + oneLine(m.Header))
	}
	b.WriteString("\n#\n# This file's presence enables the module and its hooks. A check without a table\n# here is off; set enabled = false to switch one off.\n")
	for _, c := range m.Checks {
		b.WriteString("\n")
		if c.Summary != "" {
			fmt.Fprintf(&b, "# %s\n", oneLine(c.Summary))
		}
		fmt.Fprintf(&b, "[checks.%s]\nenabled = true\n", c.Name)
		keys, err := render("check "+c.Name, "checks."+c.Name, c.Settings)
		if err != nil {
			return "", err
		}
		b.WriteString(keys)
	}
	if m.Hooks != nil {
		keys, err := render("hooks", "hooks", m.Hooks)
		if err != nil {
			return "", err
		}
		b.WriteString("\n# Settings that all of the module's hooks share.\n[hooks]\n" + keys)
	}
	return b.String(), nil
}

// render writes the default values and comments for one settings table.
func render(what, table string, s setting.Settings) (string, error) {
	if s == nil {
		return "", nil
	}
	setting.Defaults(s)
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
