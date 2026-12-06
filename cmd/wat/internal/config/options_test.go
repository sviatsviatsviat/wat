package config

import (
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

const errNotStruct = "pointer to a struct"

func TestOptionLines(t *testing.T) {
	bad := func(v any) checksapi.Check { return checksapi.Check{Name: "c", Options: func() any { return v }} }
	tests := []struct {
		name    string
		check   checksapi.Check
		want    string
		wantErr string
	}{
		{name: "no options", check: checksapi.Check{Name: "c"}, want: ""},
		{
			name:  "doc comments and defaults in field order",
			check: checksapi.Check{Name: "c", Options: newSampleOptions},
			want:  "# The limit, in KiB.\nlimit = 10\n# Names to skip.\nnames = []\nPlain = \"p\"\n",
		},
		{name: "not a pointer", check: bad(sampleOptions{}), wantErr: errNotStruct},
		{name: "pointer to a non-struct", check: bad(new(int)), wantErr: errNotStruct},
		{name: "nil", check: bad((*sampleOptions)(nil)), wantErr: errNotStruct},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := OptionLines(tt.check)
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
