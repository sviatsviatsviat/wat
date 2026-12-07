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

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionend"
)

// SessionEndModule resolves the demo module's no-op SessionEnd hook for the
// given manifests so tests can set up or validate installed hooks.
func SessionEndModule(manifests ...common.Manifest) modules.Module {
	h := sessionend.Hook{Run: func(context.Context, common.Env, sessionend.Event) error { return nil }}
	return modules.Resolve([]modules.Module{{Name: "demo", Hooks: []common.Hook{h}}}, manifests...)[0]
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
	if name := event.EventName(); name == "" || name != target.Event {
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

// Encode requires out to encode successfully with wantExit and returns the
// encoded body for further assertions.
func Encode(t testing.TB, out common.Output, wantExit int) []byte {
	t.Helper()
	body, exit, err := out.Encode()
	if err != nil || exit != wantExit {
		t.Fatalf("Encode() = (%q, %d, %v), want exit %d and no error", body, exit, err, wantExit)
	}
	return body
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

// EncodedObject checks the expected exit code and decodes the JSON response.
func EncodedObject(t testing.TB, out common.Output, wantExit int) map[string]any {
	t.Helper()
	return Object(t, Encode(t, out, wantExit))
}

// AssertNoop checks that an empty response is silent and leaves later hooks
// active. A response with fields added to it can be checked independently.
func AssertNoop(t testing.TB, out common.Output) {
	t.Helper()
	AssertEncoded(t, out, "", 0)
	AssertState(t, out, true, false)
}

// CheckNoopVariant requires the empty response to be silent and the enriched
// response to encode want without stopping later hooks.
func CheckNoopVariant(t *testing.T, empty, changed common.Output, name, want string) {
	t.Helper()
	t.Run("empty", func(t *testing.T) { AssertNoop(t, empty) })
	t.Run(name, func(t *testing.T) {
		AssertEncoded(t, changed, want, 0)
		AssertState(t, changed, false, false)
	})
}

// AssertState checks whether out is empty and whether it stops later hooks.
func AssertState(t testing.TB, out common.Output, wantZero, wantStop bool) {
	t.Helper()
	if zero, stop := out.IsZero(), out.Stop(); zero != wantZero || stop != wantStop {
		t.Fatalf("IsZero() = %t and Stop() = %t, want %t and %t", zero, stop, wantZero, wantStop)
	}
}

// AssertStops checks whether a native response ends the hook chain.
func AssertStops(t testing.TB, out common.Output, want bool) {
	t.Helper()
	if got := out.Stop(); got != want {
		t.Fatalf("Stop() = %t, want %t", got, want)
	}
}

// Merge requires two native responses to merge successfully with the given
// warnings in order and returns the merged response.
func Merge(t testing.TB, a, b common.Output, wantWarnings ...string) common.Output {
	t.Helper()
	merged, warnings, err := a.Merge(b)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(warnings, wantWarnings) {
		t.Fatalf("warnings = %v, want %v", warnings, wantWarnings)
	}
	return merged
}

// Reasons and decisions the merge assertions below build their responses from.
const (
	firstReason   = "first"
	secondReason  = "second"
	sameReason    = "same"
	joinedReasons = firstReason + "\n\n" + secondReason
	askDecision   = "ask"
	denyDecision  = "deny"
)

// AssertFollowUpsJoin checks that merging two follow-up responses built by
// followUp joins their reasons in hook order, with a blank line between them,
// and that two identical reasons stay one. Neither a follow-up nor the merged
// pair ends the hook chain. field is the encoded JSON key that
// carries the reason; each of wantAlso must also appear in the encoded body.
func AssertFollowUpsJoin[O common.Output](t *testing.T, followUp func(string) O, field string, wantAlso ...string) {
	t.Helper()
	tests := []struct{ name, first, second, want string }{
		{"two follow-ups join in hook order", firstReason, secondReason, joinedReasons},
		{"identical follow-ups are not repeated", sameReason, sameReason, sameReason},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			single := followUp(tt.first)
			AssertStops(t, single, false)
			merged := Merge(t, single, followUp(tt.second))
			AssertStops(t, merged, false)
			out := Encode(t, merged, 0)
			want, err := json.Marshal(map[string]string{field: tt.want})
			if err != nil {
				t.Fatal(err)
			}
			// Strip the braces so the pair matches inside a larger object.
			wantPair := string(want[1 : len(want)-1])
			for _, sub := range append([]string{wantPair}, wantAlso...) {
				if !strings.Contains(string(out), sub) {
					t.Fatalf("merged output = %s, want it to contain %s", out, sub)
				}
			}
		})
	}
}

// AssertEqualRankReasonsJoin checks the permission merge of an agent: two asks
// or two denies join their reasons in hook order, a deny beats an earlier ask
// and keeps only its own reason, and identical reasons stay one. decide reads
// the decision and its reason from a merged response.
func AssertEqualRankReasonsJoin[O common.Output](t *testing.T, ask, deny func(string) O, decide func(common.Output) (decision, reason string)) {
	t.Helper()
	tests := []struct {
		name         string
		a, b         O
		wantDecision string
		wantReason   string
	}{
		{"asks join", ask(firstReason), ask(secondReason), askDecision, joinedReasons},
		{"denies join", deny(firstReason), deny(secondReason), denyDecision, joinedReasons},
		{"ask then deny keeps the deny reason", ask(firstReason), deny(secondReason), denyDecision, secondReason},
		{"identical reasons are not repeated", ask(sameReason), ask(sameReason), askDecision, sameReason},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision, reason := decide(Merge(t, tt.a, tt.b))
			if decision != tt.wantDecision || reason != tt.wantReason {
				t.Fatalf("decision = %q reason = %q, want %q %q", decision, reason, tt.wantDecision, tt.wantReason)
			}
		})
	}
}

// TargetCase describes one package's target, event type and hook. Extra holds
// any required JSON fields with an initial comma, or is empty.
type TargetCase struct {
	Name   string
	Target common.Target
	Event  common.Event
	Hook   common.Hook
	Extra  string
}

// AssertTargets checks the target and a minimal decode for each native event
// package of agent. Each event name must appear once.
func AssertTargets(t *testing.T, agent string, cases []TargetCase) {
	t.Helper()
	seen := make(map[string]bool, len(cases))
	for _, c := range cases {
		t.Run(c.Name, func(t *testing.T) {
			target := c.Target
			if target.Agent != agent || target.Event != c.Event.EventName() {
				t.Fatalf("target = %s/%s, want %s/%s", target.Agent, target.Event, agent, c.Event.EventName())
			}
			if seen[target.Event] {
				t.Fatalf("event %q is the target of two packages", target.Event)
			}
			seen[target.Event] = true
			if got := c.Hook.Targets(); len(got) != 1 || got[0].Agent != target.Agent || got[0].Event != target.Event {
				t.Fatalf("Hook.Targets = %+v, want only %+v", got, target)
			}
			if target.Decode == nil {
				t.Fatal("Decode is nil")
			}
			payload := fmt.Sprintf(`{"hook_event_name":%q%s}`, target.Event, c.Extra)
			decoded := Decode[common.Event](t, target, payload)
			if reflect.TypeOf(decoded) != reflect.TypeOf(c.Event) {
				t.Fatalf("Decode returned %T, want %T", decoded, c.Event)
			}
		})
	}
}

type emptyEnv struct{}

// Root returns a fixed synthetic repository root.
func (emptyEnv) Root() string { return "/repo" }

// Settings returns nil: the module takes no settings.
func (emptyEnv) Settings() any { return nil }

// Checks returns no findings or error.
func (emptyEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }

// AssertResultHook checks that invoking a native result hook decodes raw,
// delivers the resulting E to Run, and returns want as its output.
func AssertResultHook[E common.TargetEvent, O common.Output](t testing.TB, target common.Target, raw string, want O) {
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
