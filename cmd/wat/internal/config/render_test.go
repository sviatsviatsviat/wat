package config

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/setting"
)

func TestRender(t *testing.T) {
	tests := []struct {
		name string
		doc  setting.Doc
		want string
	}{
		{name: "an empty doc", want: ""},
		{
			name: "doc comments and values in order, a key without a doc has no comment",
			doc: setting.Doc{Entries: []setting.Entry{
				{Key: "limit", Doc: "The limit,\nin KiB.", Value: int64(10)},
				{Key: "names", Doc: "Names to skip.", Value: []string{}},
				{Key: "plain", Value: "p"},
				{Key: "on", Value: true},
				{Key: rulesKey, Doc: "The rules.", Value: []any{}},
			}},
			want: "# The limit, in KiB.\nlimit = 10\n# Names to skip.\nnames = []\nplain = \"p\"\non = true\n# The rules.\nrules = []\n",
		},
		{
			name: "strings are quoted and escaped by the TOML encoder",
			doc:  setting.Doc{Entries: []setting.Entry{{Key: "weakening", Value: []string{`^enabled\s*=\s*false`, `say "hi"`}}}},
			want: "weakening = [\"^enabled\\\\s*=\\\\s*false\", \"say \\\"hi\\\"\"]\n",
		},
		{
			name: "an array of tables follows the keys, one block for each element",
			doc: setting.Doc{
				Entries: []setting.Entry{{Key: "mode", Doc: "How strict\nto be.", Value: "m"}},
				Arrays: []setting.Array{{Key: rulesKey, Doc: "The rules.", Elems: []setting.Doc{
					{Entries: []setting.Entry{{Key: "name", Value: "a"}, {Key: "max", Value: int64(2)}}},
					{Entries: []setting.Entry{{Key: "name", Value: "b"}}},
				}}},
			},
			want: "# How strict to be.\nmode = \"m\"\n\n# The rules.\n[[hooks.rules]]\nname = \"a\"\nmax = 2\n\n[[hooks.rules]]\nname = \"b\"\n",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Render("hooks", tt.doc)
			if err != nil || got != tt.want {
				t.Fatalf("Render = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

func TestRender_unencodableValue(t *testing.T) {
	entry := setting.Entry{Key: "bad", Value: make(chan int)}
	tests := []struct {
		name string
		doc  setting.Doc
		want string
	}{
		{name: "a key", doc: setting.Doc{Entries: []setting.Entry{entry}}, want: "encode bad"},
		{name: "a key of an element", doc: setting.Doc{Arrays: []setting.Array{{Key: rulesKey, Elems: []setting.Doc{{}, {Entries: []setting.Entry{entry}}}}}}, want: "hooks.rules element 2: encode bad"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := Render("hooks", tt.doc); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("Render error = %v, want %q", err, tt.want)
			}
		})
	}
}
