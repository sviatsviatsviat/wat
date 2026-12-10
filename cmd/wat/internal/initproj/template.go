package initproj

import (
	"errors"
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
func template(m *moduleConfig) (string, error) {
	if err := errors.Join(m.errs...); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("# " + m.name)
	if m.header != "" {
		b.WriteString(": " + oneLine(m.header))
	}
	b.WriteString("\n#\n# This file's presence enables the module and its hooks. A check without a table\n# here is off; set enabled = false to switch one off.\n")
	for _, c := range m.checks {
		b.WriteString("\n")
		if c.summary != "" {
			fmt.Fprintf(&b, "# %s\n", oneLine(c.summary))
		}
		fmt.Fprintf(&b, "[checks.%s]\nenabled = true\n", c.name)
		keys, err := render("check "+c.name, "checks."+c.name, m.docs["checks."+c.name])
		if err != nil {
			return "", err
		}
		b.WriteString(keys)
	}
	if doc, ok := m.docs["hooks"]; ok {
		keys, err := render("hooks", "hooks", doc)
		if err != nil {
			return "", err
		}
		b.WriteString("\n# Settings that all of the module's hooks share.\n[hooks]\n" + keys)
	}
	return b.String(), nil
}

// render returns the TOML of doc, the defaults of the table named table. It is
// empty for a zero doc, as for a check made by checksapi.Plain. what names the
// owner of the table in an error.
func render(what, table string, doc setting.Doc) (string, error) {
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

// declaredCheck is a check that a module declared: its name, the key of its
// table, and its summary, which template writes above the table.
type declaredCheck struct {
	name, summary string
}
