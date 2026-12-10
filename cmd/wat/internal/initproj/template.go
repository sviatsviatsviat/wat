package initproj

import (
	"errors"
	"fmt"
	"strings"

	"github.com/sviatsviatsviat/wat/cmd/wat/internal/config"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
)

// template returns the content of the .wat/<module>.toml that Init writes for
// m, whose tables d recorded at their defaults while m was built: a header
// naming the module and, for every check in the module's order, its summary as
// a comment above a table that enables it and sets each setting the check
// bound at its default, after the setting's description as a comment. A
// module that bound hook settings then gets a [hooks] table that sets each
// setting the same way, with each setting that defaults to a non-empty array
// of tables written last, as one [[hooks.<key>]] block for each element; a
// module that bound none gets no [hooks] table. The error is non-nil when a
// table cannot be written (setting.Write, config.Render).
func template(m modules.Module, d *moduleDefaults) (string, error) {
	if err := errors.Join(d.errs...); err != nil {
		return "", err
	}
	var b strings.Builder
	b.WriteString("# " + m.Name)
	if m.Summary != "" {
		b.WriteString(": " + oneLine(m.Summary))
	}
	b.WriteString("\n#\n# This file's presence enables the module and its hooks. A check without a table\n# here is off; set enabled = false to switch one off.\n")
	for _, c := range m.Checks {
		b.WriteString("\n")
		if c.Summary != "" {
			fmt.Fprintf(&b, "# %s\n", oneLine(c.Summary))
		}
		fmt.Fprintf(&b, "[checks.%s]\nenabled = true\n", c.Name)
		keys, err := render("check "+c.Name, "checks."+c.Name, d.docs["checks."+c.Name])
		if err != nil {
			return "", err
		}
		b.WriteString(keys)
	}
	if doc, ok := d.docs["hooks"]; ok {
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
