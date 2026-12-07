package hooktest

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
)

// HookCase is one native event of a portable hook, for the agent whose
// manifest CheckHooks resolves it with, and what the hook must do with it.
type HookCase struct {
	// Hook names the portable event: "pretool", "stop" or "subagentstop".
	Hook string
	// Native is the name of the native event, as in common.Target.Event.
	Native string
	// Payload is a minimal synthetic payload that the native Target decodes.
	Payload string
	// Event is the JSON encoding of the portable Event that Run must receive.
	// Empty skips that check.
	Event string
	// Responses holds, by result name, the response of the hook when Run returns
	// that result. It must name every result of Hook.
	Responses map[string]Response
}

// Response is what a hook command writes for one payload: the process's
// stdout and stderr and its exit code.
type Response struct {
	Stdout, Stderr string
	Exit           int
}

// hookSpec builds a portable event's hook and the results its Run may return.
type hookSpec struct {
	// observe builds the hook with a Run that passes the Event it receives to
	// see and returns a nil Result. A nil see builds the hook with a nil Run.
	observe func(see func(event any) error) common.Hook
	// results builds, by result name, the hook whose Run returns that Result.
	results map[string]func() common.Hook
}

// hookSpecs describes every portable event. The result names are the keys of
// HookCase.Responses.
var hookSpecs = map[string]hookSpec{
	"stop": emitting(func(run stop.Run) common.Hook { return stop.Hook{Run: run} },
		map[string]*stop.Result{"follow up": stop.FollowUp("run the tests")}),
	"subagentstop": emitting(func(run subagentstop.Run) common.Hook { return subagentstop.Hook{Run: run} },
		map[string]*stop.Result{"follow up": stop.FollowUp("run the tests")}),
	"pretool": emitting(func(run pretool.Run) common.Hook { return pretool.Hook{Run: run} },
		map[string]*pretool.Result{"ask": pretool.Ask("sure?")}),
}

func emitting[E, R any](hook func(adapt.Run[E, R]) common.Hook, results map[string]*R) hookSpec {
	returning := func(res *R) func() common.Hook {
		return func() common.Hook {
			return hook(func(context.Context, common.Env, E) (*R, error) { return res, nil })
		}
	}
	spec := hookSpec{results: map[string]func() common.Hook{}}
	spec.observe = func(see func(any) error) common.Hook {
		if see == nil {
			return hook(nil)
		}
		return hook(func(_ context.Context, _ common.Env, e E) (*R, error) { return nil, see(e) })
	}
	for name, res := range results {
		spec.results[name] = returning(res)
	}
	return spec
}

// CheckHooks requires that, for every portable event named by a row, the hook
// resolved with manifest alone targets exactly the native events of the rows,
// and that each row's event passes the shared hook contract, reaches Run as the
// expected Event and gets the expected response to every result of the event.
// It fails the test for a row of an unknown Hook.
func CheckHooks(t *testing.T, manifest common.Manifest, rows ...HookCase) {
	t.Helper()
	var names []string
	for _, row := range rows {
		if !slices.Contains(names, row.Hook) {
			names = append(names, row.Hook)
		}
	}
	for _, name := range names {
		spec, ok := hookSpecs[name]
		if !ok {
			t.Fatalf("unknown portable hook %q", name)
		}
		var group []HookCase
		for _, row := range rows {
			if row.Hook == name {
				group = append(group, row)
			}
		}
		t.Run(name, func(t *testing.T) { checkHook(t, spec, manifest, group) })
	}
}

// CheckIgnored requires that the named portable hook, resolved with manifest
// alone, leaves the native event with payload unanswered and skips its Run.
func CheckIgnored(t *testing.T, manifest common.Manifest, hook, native, payload string) {
	t.Helper()
	spec, ok := hookSpecs[hook]
	if !ok {
		t.Fatalf("unknown portable hook %q", hook)
	}
	h := resolve(spec.observe(func(any) error {
		t.Fatalf("Run handled the ignored event %s", native)
		return nil
	}), manifest)
	c := nativeCase{Target: targetNamed(t, h.Targets(), native), Payload: payload}
	if got := invoke(t, h, c); got != (Response{}) {
		t.Fatalf("ignored event returned %+v, want no response", got)
	}
}

func targetNamed(t *testing.T, targets []common.Target, native string) common.Target {
	t.Helper()
	for _, target := range targets {
		if target.Event == native {
			return target
		}
	}
	t.Fatalf("no target for native event %q", native)
	return common.Target{}
}

func resolve(h common.Hook, manifests ...common.Manifest) common.Hook {
	mods := modules.Resolve([]modules.Module{{Name: "t", Hooks: []common.Hook{h}}}, manifests...)
	return mods[0].Hooks[0]
}

func decode(t *testing.T, c nativeCase) common.Event {
	t.Helper()
	ev, err := c.Target.Decode([]byte(c.Payload))
	if err != nil {
		t.Fatalf("decode %s: %v", c.name(), err)
	}
	return ev
}

// invoke decodes c.Payload, invokes h and renders the Output it returns the way
// the hook dispatcher writes it. It fails the test when Invoke fails.
func invoke(t *testing.T, h common.Hook, c nativeCase) Response {
	t.Helper()
	out, err := h.Invoke(context.Background(), emptyEnv{}, c.Target, decode(t, c))
	if err != nil {
		t.Fatalf("invoke %s: %v", c.name(), err)
	}
	return render(t, out)
}

// render returns the Response for out as the hook dispatcher writes it: nothing
// for a nil or zero output, otherwise the encoded body on stdout, or on stderr
// when the output asks for that, and the output's exit code.
func render(t *testing.T, out common.Output) Response {
	t.Helper()
	if out == nil || out.IsZero() {
		return Response{}
	}
	body, exit, err := out.Encode()
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	if len(body) == 0 {
		return Response{Exit: exit}
	}
	if s, ok := out.(common.BodyOnStderr); ok && s.BodyOnStderr() {
		return Response{Stderr: strings.TrimRight(string(body), "\r\n") + "\n", Exit: exit}
	}
	return Response{Stdout: string(body), Exit: exit}
}

// unknownPortable is a portable hook of an event no agent knows.
type unknownPortable struct{ adapt.Unresolved }

// CheckAgentManifest requires that manifest adopts every portable hook into a
// native hook that targets agent alone, and adopts no hook of an unknown event.
func CheckAgentManifest(t *testing.T, agent string, manifest common.Manifest) {
	t.Helper()
	hooks := []common.Hook{
		pretool.Hook{},
		subagentstop.Hook{},
		stop.Hook{},
	}
	for _, h := range hooks {
		t.Run(fmt.Sprintf("%T", h), func(t *testing.T) {
			native, ok := manifest.Adopt(h)
			if !ok {
				t.Fatalf("Adopt(%T) = false, want the agent's native hook", h)
			}
			targets := native.Targets()
			if len(targets) == 0 {
				t.Fatal("the adopted hook targets nothing")
			}
			for _, target := range targets {
				if target.Agent != agent {
					t.Fatalf("target %+v belongs to the wrong agent, want %q", target, agent)
				}
			}
		})
	}
	if native, ok := manifest.Adopt(unknownPortable{}); ok || native != nil {
		t.Fatalf("Adopt of unknown hook = (%v, %v), want (nil, false)", native, ok)
	}
}
