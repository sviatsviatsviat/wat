package config

import (
	"strings"
	"testing"
)

const errNotStruct = "pointer to a struct"

func TestOptionLines(t *testing.T) {
	bad := func(v any) func() any { return func() any { return v } }
	tests := []struct {
		name     string
		defaults func() any
		want     string
		wantErr  string
	}{
		{name: "no defaults", defaults: nil, want: ""},
		{
			name:     "doc comments and defaults in field order",
			defaults: newSampleOptions,
			want:     "# The limit, in KiB.\nlimit = 10\n# Names to skip.\nnames = []\nPlain = \"p\"\n",
		},
		{name: "not a pointer", defaults: bad(sampleOptions{}), wantErr: errNotStruct},
		{name: "pointer to a non-struct", defaults: bad(new(int)), wantErr: errNotStruct},
		{name: "nil pointer", defaults: bad((*sampleOptions)(nil)), wantErr: errNotStruct},
		{name: "nil value", defaults: bad(nil), wantErr: errNotStruct},
		{name: "empty array of tables", defaults: bad(&settingsWithRules{Rules: []sampleRule{}}), want: "# How strict to be.\nmode = \"\"\n# The rules.\nrules = []\n"},
		{
			name:     "non-empty array of tables after the other keys",
			defaults: bad(&settingsWithRules{Rules: []sampleRule{{Name: "a", Max: 2}, {Name: "b"}}, Mode: "m"}),
			want:     "# How strict to be.\nmode = \"m\"\n\n# The rules.\n[[hooks.rules]]\nname = \"a\"\nmax = 2\n\n[[hooks.rules]]\nname = \"b\"\nmax = 0\n",
		},
		{name: "a table", defaults: bad(&settingsWithTable{Table: sampleRule{Name: "a"}}), wantErr: "a default that is a table"},
		{name: "an array of tables that holds a table", defaults: bad(&settingsWithNested{Rules: []nestedRule{{Inner: sampleRule{Name: "a"}}}}), wantErr: "holds a table"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := OptionLines("check c Options", "hooks", tt.defaults)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Fatalf("OptionLines = %q, %v, want %q", got, err, tt.want)
			}
		})
	}
}

type settingsWithRules struct {
	Mode  string       `toml:"mode" doc:"How strict\nto be."`
	Rules []sampleRule `toml:"rules" doc:"The rules."`
}

type settingsWithTable struct {
	Table sampleRule `toml:"table"`
}

type nestedRule struct {
	Inner sampleRule `toml:"inner"`
}

type settingsWithNested struct {
	Rules []nestedRule `toml:"rules"`
}
