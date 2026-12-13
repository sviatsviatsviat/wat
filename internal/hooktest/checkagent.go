package hooktest

import (
	"testing"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
)

// CheckAgent requires that register adds one agent with these facts, and its doctor, whose config
// writes written into an empty file when "wat" is added for the event "Stop".
func CheckAgent(t *testing.T, register func(*common.Registry), name string, failClosedExit int, path, written string) {
	t.Helper()
	var r common.Registry
	register(&r)
	agents := r.Agents()
	if len(agents) != 1 {
		t.Fatalf("Register added %d agents, want 1", len(agents))
	}
	a := agents[0]
	if a.Name != name || a.FailClosedExit != failClosedExit || a.Config.Path() != path || a.Manifest == nil {
		t.Fatalf("agent = %q, exit %d, path %q, manifest %v, want %q, %d, %q and a manifest", a.Name, a.FailClosedExit, a.Config.Path(), a.Manifest, name, failClosedExit, path)
	}
	doctors := r.Doctors()
	if len(doctors) != 1 || doctors[0].Agent != name || doctors[0].Config != a.Config {
		t.Fatalf("doctors = %#v, want one of %q with the agent's config", doctors, name)
	}
	CheckReconcile(t, a.Config, func(string) bool { return false }, map[string]string{"Stop": "wat"}, `{}`, written)
}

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
