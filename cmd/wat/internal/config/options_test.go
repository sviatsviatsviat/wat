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
		{name: "empty array of tables", defaults: bad(&settingsWithRules{Rules: []sampleRule{}}), want: "rules = []\n"},
		{name: "non-empty array of tables", defaults: bad(&settingsWithRules{Rules: []sampleRule{{Name: "a"}}}), wantErr: "cannot be written as a key"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := OptionLines("check c Options", tt.defaults)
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
	Rules []sampleRule `toml:"rules"`
}
