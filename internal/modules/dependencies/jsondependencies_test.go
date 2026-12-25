package dependencies

import (
	"reflect"
	"testing"
)

func TestJSONDependencies(t *testing.T) {
	tests := []struct {
		name, text string
		want       []dependency
		wantErr    bool
	}{
		{name: "the lines of the names", text: "{\n  \"name\": \"x\",\n  \"dependencies\": {\n    \"a\": \"1\",\n    \"b\": {\"c\": 1}\n  },\n  \"devDependencies\": {\"d\": \"1\"}\n}\n", want: []dependency{{"a", 4}, {"b", 5}, {"d", 7}}},
		{name: "other fields", text: `{"scripts":{"new":"x"},"nested":{"dependencies":{"a":"1"}}}`},
		{name: "fields that are not objects", text: `{"dependencies":"x","devDependencies":null}`},
		{name: "a repeated name", text: `{"dependencies":{"a":"1","a":"2"}}`, want: []dependency{{"a", 1}, {"a", 1}}},
		{name: "an empty text", wantErr: true},
		{name: "an array", text: `[]`, wantErr: true},
		{name: "null", text: `null`, wantErr: true},
		{name: "a cut text", text: `{"dependencies":{"new":"1"}`, wantErr: true},
		{name: "a cut field", text: `{"dependencies":{"new":`, wantErr: true},
		{name: "a second value", text: `{} {}`, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := jsonDependencies(tt.text, jsKeys)
			if (err != nil) != tt.wantErr || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("jsonDependencies = %v, %v, want %v and an error: %t", got, err, tt.want, tt.wantErr)
			}
		})
	}
}
