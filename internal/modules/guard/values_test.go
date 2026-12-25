package guard

import (
	"reflect"
	"strings"
	"testing"
)

func TestValues(t *testing.T) {
	const text = "a: \"x\"\n\n  b: 'y', \"x\"\na: \"x\"\n"
	for _, tt := range []struct {
		name  string
		lines bool
		want  []value
	}{
		{name: "quoted strings, each once", want: []value{{"x", 1}, {"y", 3}}},
		{name: "lines, each once", lines: true, want: []value{{`a: "x"`, 1}, {`b: 'y', "x"`, 3}}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := values(tt.lines, text); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("values = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestQuoted(t *testing.T) {
	tests := []struct {
		name, text, want string
	}{
		{name: "three kinds of quotes", text: "\"a\" 'b' `c`", want: "a|b|c"},
		{name: "an escaped quote stays inside", text: `"a\"b" 'c'`, want: `a\"b|c`},
		{name: "the other kinds of quotes stay inside", text: `"it's" '"x"'`, want: `it's|"x"`},
		{name: "a string does not span lines", text: "\"a\nb\" 'c'", want: "c"},
		{name: "an unclosed quote is skipped", text: `"a 'b'`, want: "b"},
		{name: "empty strings", text: `"" ''`, want: "|"},
		{name: "no quotes", text: "a b c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var texts []string
			for _, v := range quoted(tt.text) {
				texts = append(texts, v.text)
			}
			if got := strings.Join(texts, "|"); got != tt.want {
				t.Fatalf("quoted(%q) = %q, want %q", tt.text, got, tt.want)
			}
		})
	}
}
