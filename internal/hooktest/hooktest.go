// Package hooktest contains assertions for tests of native and portable hooks.
package hooktest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/settings"
	"github.com/sviatsviatsviat/wat/internal/settings/settingstest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// StopModule returns the demo module with a no-op portable Stop hook, so
// tests can set up or validate installed hooks.
func StopModule() Module {
	h := stop.Hook{Run: func(context.Context, common.Env, stop.Event) (*stop.Result, error) { return nil, nil }}
	return Module{Name: "demo", Hooks: []common.Hook{h}}
}

// Build registers mods in order against the supplied test project settings.
func Build(agents *common.Registry, mods ...Module) func(settings.Config) *modules.Registry {
	return func(cfg settings.Config) *modules.Registry {
		r := modules.NewRegistry(agents, cfg)
		for _, m := range mods {
			m.Register(r)
		}
		return r
	}
}

// Load returns the Registry that build fills with the settings of the .wat.json
// of root, a missing file as {}. A bad file, module name or setting fails the
// test.
func Load(t testing.TB, root string, build func(settings.Config) *modules.Registry) *modules.Registry {
	t.Helper()
	data, err := os.ReadFile(filepath.Clean(filepath.Join(root, ".wat.json")))
	if errors.Is(err, os.ErrNotExist) {
		data, err = []byte("{}"), nil
	}
	var raw map[string]json.RawMessage
	if err == nil {
		err = json.Unmarshal(data, &raw)
	}
	if err != nil {
		t.Fatal(err)
	}
	cfg := &settingstest.Config{Modules: map[string]string{}}
	for name, object := range raw {
		cfg.Modules[name] = string(object)
	}
	r := build(cfg)
	if len(cfg.Errs) != 0 {
		t.Fatalf("settings of %s: %v", root, cfg.Errs)
	}
	for name := range cfg.Modules {
		if !slices.Contains(cfg.Asked, name) {
			t.Fatalf("settings of %s: no module named %q", root, name)
		}
	}
	return r
}

// Registered returns the Registry that register fills for module from the JSON
// table, failing the test on a wrong module, a bad table or misnamed entries.
func Registered(t testing.TB, register func(*modules.Registry), table, module string) *modules.Registry {
	t.Helper()
	cfg := &settingstest.Config{Modules: map[string]string{module: table}}
	r := modules.NewRegistry(&common.Registry{}, cfg)
	register(r)
	if !slices.Equal(cfg.Asked, []string{module}) || len(cfg.Errs) != 0 {
		t.Fatalf("Register asked for the modules %q with the problems %v, want only %q and none", cfg.Asked, cfg.Errs, module)
	}
	for _, c := range r.Checks() {
		if !strings.HasPrefix(c.Name, module+".") || c.Summary == "" {
			t.Fatalf("check %s has no summary or is not of module %s", c.Name, module)
		}
	}
	for _, h := range r.Hooks() {
		if m, ok := h.(modules.Hook); !ok || m.Module != module {
			t.Fatalf("hook %#v is not of module %s", h, module)
		}
	}
	return r
}

// Unwrapped returns the hook that a module added, which the modules.Registry
// holds as a modules.Hook, and h itself for any other hook.
func Unwrapped(h common.Hook) common.Hook {
	if m, ok := h.(modules.Hook); ok {
		return m.Hook
	}
	return h
}

// Agents returns a Registry of the agents that registers add, in order.
func Agents(registers ...func(*common.Registry)) *common.Registry {
	var r common.Registry
	for _, register := range registers {
		register(&r)
	}
	return &r
}

// Project creates a temporary repository whose .wat.json holds config. An empty
// config creates a project with the file {}, which every module reads as its
// defaults.
func Project(t testing.TB, config string) string {
	t.Helper()
	if config == "" {
		config = "{}"
	}
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".wat.json"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

// Targeting is a hook that declares native targets for fixture validation and
// produces no response if invoked.
type Targeting []common.Target

// Targets returns the fixture's declared native targets.
func (h Targeting) Targets() []common.Target { return h }

// Invoke returns a nil response and no error for any fixture event.
func (Targeting) Invoke(context.Context, common.Env, common.Target, common.Event) (common.Output, error) {
	return nil, nil
}

// Decode runs the target's decoder on raw JSON and requires an event of type E
// with the target's non-empty native event name.
func Decode[E common.Event](t testing.TB, target common.Target, raw string) E {
	t.Helper()
	decoded, err := target.Decode([]byte(raw))
	if err != nil {
		t.Fatalf("decode %s: %v", target.Event, err)
	}
	event, ok := decoded.(E)
	if !ok {
		t.Fatalf("decoded %T, want %T", decoded, *new(E))
	}
	if name := event.Target().Event; name == "" || name != target.Event {
		t.Fatalf("EventName() = %q, want non-empty %q", name, target.Event)
	}
	return event
}

// AssertDecodeError requires the decoder to reject raw without an event, with a
// decode error of the target's agent.
func AssertDecodeError(t testing.TB, target common.Target, raw []byte) {
	t.Helper()
	want := target.Agent + ": decode payload"
	if event, err := target.Decode(raw); event != nil || err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("Decode() = (%v, %v), want no event and an error containing %q", event, err, want)
	}
}

// AssertEncoded requires out to encode the exact body and exit status without
// an error. An empty wantBody requires silent output.
func AssertEncoded(t testing.TB, out common.Output, wantBody string, wantExit int) {
	t.Helper()
	body, exit, err := out.Encode()
	if string(body) != wantBody || exit != wantExit || err != nil {
		t.Fatalf("Encode() = (%q, %d, %v), want (%q, %d, nil)", body, exit, err, wantBody, wantExit)
	}
}

// Object requires body to decode as a non-null JSON object.
func Object(t testing.TB, body []byte) map[string]any {
	t.Helper()
	var obj map[string]any
	if err := json.Unmarshal(body, &obj); err != nil || obj == nil {
		t.Fatalf("decode JSON object %q: %v", body, err)
	}
	return obj
}

// FieldObject returns the object stored under key, requiring the field to be present.
func FieldObject(t testing.TB, obj map[string]any, key string) map[string]any {
	t.Helper()
	nested, ok := obj[key].(map[string]any)
	if !ok {
		t.Fatalf("field %q = %v, want a JSON object", key, obj[key])
	}
	return nested
}

// AssertTargets checks the target and a minimal decode of each of agent's
// events; event names must be unique.
func AssertTargets(t *testing.T, agent string, events ...common.Event) {
	t.Helper()
	seen := make(map[string]bool, len(events))
	for _, event := range events {
		target := event.Target()
		t.Run(target.Event, func(t *testing.T) {
			if target.Agent != agent {
				t.Fatalf("agent = %q, want %q", target.Agent, agent)
			}
			if seen[target.Event] {
				t.Fatalf("event %q is the target of two packages", target.Event)
			}
			seen[target.Event] = true
			if target.Decode == nil {
				t.Fatal("Decode is nil")
			}
			payload := fmt.Sprintf(`{"hook_event_name":%q,"tool_name":"Bash","tool_input":{"command":"ls"}}`, target.Event)
			decoded := Decode[common.Event](t, target, payload)
			if reflect.TypeOf(decoded) != reflect.TypeOf(event) {
				t.Fatalf("Decode returned %T, want %T", decoded, event)
			}
		})
	}
}

// AssertResultHook checks that invoking a native result hook decodes raw,
// delivers the resulting E to Run, and returns want as its output.
func AssertResultHook[E common.Event, O common.Output](t testing.TB, target common.Target, raw string, want O) {
	t.Helper()
	decoded := Decode[E](t, target, raw)
	var got E
	h := common.ResultHook[E, O]{Run: func(_ context.Context, _ common.Env, e E) (O, error) {
		got = e
		return want, nil
	}}
	out, err := h.Invoke(context.Background(), emptyEnv{}, target, decoded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, decoded) {
		t.Fatalf("Run got %+v, want %+v", got, decoded)
	}
	if !reflect.DeepEqual(out, want) {
		t.Fatalf("output = %#v, want %#v", out, want)
	}
}
