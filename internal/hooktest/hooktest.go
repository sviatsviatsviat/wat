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
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"
	"github.com/sviatsviatsviat/wat/internal/setting"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
)

// StopModule registers the demo module's no-op Stop hook with the agents of
// the given manifests and returns it, so tests can set up or validate installed
// hooks.
func StopModule(manifests ...common.Manifest) modules.Module {
	h := stop.Hook{Run: func(context.Context, common.Env, stop.Event) (*stop.Result, error) { return nil, nil }}
	return Adopted("demo", []common.Hook{h}, manifests...)
}

// Adopted returns the module named name with the hooks, each that an agent of
// the manifests adopts replaced by its native hooks, as modules.Registry adds
// it.
func Adopted(name string, hooks []common.Hook, manifests ...common.Manifest) modules.Module {
	r := modules.NewRegistry(Agents(manifests...))
	r.Add(settingtest.Store{}, name, "", nil, func(setting.Source) []common.Hook { return hooks })
	return r.Modules()[0]
}

// Registered returns the one module that register adds to a Registry without
// agents, with the settings it binds from store, so a portable hook stays as
// the module declared it. It fails the test unless register adds one module.
func Registered(t testing.TB, register func(*modules.Registry, setting.Store), store setting.Store) modules.Module {
	t.Helper()
	r := modules.NewRegistry(&common.Registry{})
	register(r, store)
	mods := r.Modules()
	if len(mods) != 1 {
		t.Fatalf("Register added %d modules, want 1", len(mods))
	}
	return mods[0]
}

// Guarded returns mods as a modules.Registry adds them with store, without
// agents: each module is enabled as its Source in store says, and its checks
// and hooks are guarded accordingly. The checks and hooks of mods are the ones
// the Registry guards, so a test builds them first, with the Source of its
// module in store when they bind settings.
func Guarded(store setting.Store, mods ...modules.Module) []modules.Module {
	r := modules.NewRegistry(&common.Registry{})
	for _, m := range mods {
		r.Add(store, m.Name, m.Summary,
			func(setting.Source) []checksapi.Check { return m.Checks },
			func(setting.Source) []common.Hook { return m.Hooks })
	}
	return r.Modules()
}

// Modules returns a build function, the kind that config.Load and wat init
// take, that returns mods as Guarded gives them with the store it is called
// with.
func Modules(mods ...modules.Module) func(setting.Store) []modules.Module {
	return func(store setting.Store) []modules.Module { return Guarded(store, mods...) }
}

// Agents returns a Registry of the agents of the manifests, in order.
func Agents(manifests ...common.Manifest) *common.Registry {
	var r common.Registry
	for _, m := range manifests {
		r.Add(m)
	}
	return &r
}

// Project creates a temporary repository with a .wat directory. files maps
// names relative to that directory to their contents. Nil creates an empty project.
func Project(t testing.TB, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, ".wat")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// ProjectWithConfigFile creates a temp project whose .wat path is a file.
func ProjectWithConfigFile(t testing.TB) string {
	t.Helper()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, ".wat"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	return root
}

// Unmarshal decodes a fixture as T and fails the test on invalid JSON.
func Unmarshal[T any](t testing.TB, raw []byte) T {
	t.Helper()
	var result T
	if err := json.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	return result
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

// AssertDecodeError requires the decoder to reject raw without an event and
// wrap the given native error sentinel.
func AssertDecodeError(t testing.TB, target common.Target, raw []byte, want error) {
	t.Helper()
	if event, err := target.Decode(raw); event != nil || !errors.Is(err, want) {
		t.Fatalf("Decode() = (%v, %v), want no event and an error wrapping %v", event, err, want)
	}
}

// BindToolFixture decodes a native tool fixture and binds its tool input.
func BindToolFixture[T any, P interface {
	*T
	BindToolInput([]byte) error
}](t testing.TB, payload string) T {
	t.Helper()
	raw := []byte(payload)
	event := Unmarshal[T](t, raw)
	if err := P(&event).BindToolInput(raw); err != nil {
		t.Fatal(err)
	}
	return event
}

// AssertToolPayload checks the native tool name and input JSON.
func AssertToolPayload(t testing.TB, input common.Input, name, raw string) {
	t.Helper()
	if input.Name() != name || string(input.Raw()) != raw {
		t.Fatalf("bound tool = %q with input %s, want %q with input %s", input.Name(), input.Raw(), name, raw)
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

// AssertTargets checks the target and a minimal decode of each native event
// type of agent. Each event name must appear once. Every payload carries a
// shell tool call, which tool events require and other events ignore.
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
