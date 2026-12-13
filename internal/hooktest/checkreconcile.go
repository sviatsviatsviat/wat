package hooktest

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// CheckReconcile requires that config, adding commands and removing what managed
// accepts, rewrites the JSON file to exactly want.
func CheckReconcile(t *testing.T, config common.HookConfig, managed func(string) bool, commands map[string]string, file, want string) {
	t.Helper()
	object := ParseConfig(t, file)
	if err := config.Reconcile(&object, managed, commands); err != nil {
		t.Fatal(err)
	}
	got, err := object.MarshalJSON()
	if err != nil || string(got) != want {
		t.Fatalf("Reconcile = %s, %v, want %s", got, err, want)
	}
}

// ParseConfig decodes the JSON object of a hook config file.
func ParseConfig(t *testing.T, content string) common.JSONObject {
	t.Helper()
	var file common.JSONObject
	if err := file.UnmarshalJSON([]byte(content)); err != nil {
		t.Fatal(err)
	}
	return file
}
