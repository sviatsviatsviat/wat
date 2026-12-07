package config

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/BurntSushi/toml"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

// Render returns the TOML that wat init writes for d, the Doc of the table
// named table, such as "hooks" or "checks.size": for each entry, in order, its
// doc as a comment line and the key at its value. Each array of tables
// follows the entries, as one [[table.key]] block for each element, after a
// blank line, with the array's doc as the comment before its first block. The
// error is non-nil when a value cannot be encoded as TOML.
func Render(table string, d setting.Doc) (string, error) {
	var b strings.Builder
	if err := writeEntries(&b, d.Entries); err != nil {
		return "", err
	}
	for _, a := range d.Arrays {
		for i, elem := range a.Elems {
			b.WriteString("\n")
			if i == 0 {
				writeDoc(&b, a.Doc)
			}
			b.WriteString("[[" + table + "." + a.Key + "]]\n")
			if err := writeEntries(&b, elem.Entries); err != nil {
				return "", fmt.Errorf("%s.%s element %d: %w", table, a.Key, i+1, err)
			}
		}
	}
	return b.String(), nil
}

// writeEntries writes each entry as its doc comment and a "key = value" line,
// which the TOML encoder spells so that its quoting and escaping are the
// library's.
func writeEntries(b *strings.Builder, entries []setting.Entry) error {
	for _, e := range entries {
		var line bytes.Buffer
		if err := toml.NewEncoder(&line).Encode(map[string]any{e.Key: e.Value}); err != nil {
			return fmt.Errorf("encode %s: %w", e.Key, err)
		}
		writeDoc(b, e.Doc)
		b.Write(line.Bytes())
	}
	return nil
}

// writeDoc writes doc as a comment line, or nothing when it is empty.
func writeDoc(b *strings.Builder, doc string) {
	if doc != "" {
		// A newline would end the comment and leave text that is not TOML.
		b.WriteString("# " + strings.Join(strings.Fields(doc), " ") + "\n")
	}
}
