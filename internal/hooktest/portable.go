package hooktest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/modules"

	"github.com/sviatsviatsviat/wat/internal/hookapis/common"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/adapt"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/posttoolfailure"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/precompact"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/pretool"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionend"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/sessionstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/stop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstart"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/subagentstop"
	"github.com/sviatsviatsviat/wat/internal/hookapis/portable/userprompt"
)

const (
	lsLong = "ls -la"
)

const (
	caseContext  = "context"
	commandInput = "command"
)

// HookCase is one native event of a portable hook, for the agent whose
// manifest CheckHooks resolves it with, and what the hook must do with it.
type HookCase struct {
	// Hook names the portable event: "precompact", "posttool",
	// "posttoolfailure", "pretool", "sessionend", "sessionstart", "stop",
	// "subagentstart", "subagentstop" or "userprompt".
	Hook string
	// Native is the name of the native event, as in common.Target.Event.
	Native string
	// Payload is a minimal synthetic payload that the native Target decodes.
	Payload string
	// Event is the JSON encoding of the portable Event that Run must receive.
	// Empty skips that check.
	Event string
	// Responses holds, by result name, the response of the hook when Run returns
	// that result. It must name every result of Hook; an event with no results
	// leaves it nil.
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
	// invalid builds hooks whose Run returns a Result that no agent can encode.
	invalid []func() common.Hook
}

// hookSpecs describes every portable event. The result names are the keys of
// HookCase.Responses.
var hookSpecs = map[string]hookSpec{
	"precompact":    observeOnly(func(run precompact.Run) common.Hook { return precompact.Hook{Run: run} }),
	"sessionend":    observeOnly(func(run sessionend.Run) common.Hook { return sessionend.Hook{Run: run} }),
	"subagentstart": observeOnly(func(run subagentstart.Run) common.Hook { return subagentstart.Hook{Run: run} }),
	"userprompt":    observeOnly(func(run userprompt.Run) common.Hook { return userprompt.Hook{Run: run} }),
	"stop": emitting(func(run stop.Run) common.Hook { return stop.Hook{Run: run} },
		map[string]*stop.Result{"follow up": stop.FollowUp("run the tests")}),
	"subagentstop": emitting(func(run subagentstop.Run) common.Hook { return subagentstop.Hook{Run: run} },
		map[string]*subagentstop.Result{"follow up": subagentstop.FollowUp("run the tests")}),
	"sessionstart": emitting(func(run sessionstart.Run) common.Hook { return sessionstart.Hook{Run: run} },
		map[string]*sessionstart.Result{caseContext: sessionstart.Context("be careful"), "empty context": sessionstart.Context("")}),
	"posttoolfailure": emitting(func(run posttoolfailure.Run) common.Hook { return posttoolfailure.Hook{Run: run} },
		map[string]*posttoolfailure.Result{caseContext: posttoolfailure.Context("retry with -f")}),
	"posttool": emitting(func(run posttool.Run) common.Hook { return posttool.Hook{Run: run} },
		map[string]*posttool.Result{
			caseContext:                   posttool.Context("note"),
			"context with updated output": posttool.Context("note").WithUpdatedOutput("new"),
			"updated output only":         posttool.Context("").WithUpdatedOutput("new"),
		}),
	"pretool": emitting(func(run pretool.Run) common.Hook { return pretool.Hook{Run: run} },
		map[string]*pretool.Result{
			"allow":                    pretool.Allow(),
			"deny":                     pretool.Deny("no"),
			"ask":                      pretool.Ask("sure?"),
			"allow with updated input": pretool.Allow().WithUpdatedInput(map[string]any{commandInput: lsLong}),
			"deny with updated input":  pretool.Deny("no").WithUpdatedInput(map[string]any{commandInput: lsLong}),
			"ask with updated input":   pretool.Ask("sure?").WithUpdatedInput(map[string]any{commandInput: lsLong}),
		},
		&pretool.Result{}, &pretool.Result{Decision: "maybe"}, &pretool.Result{UpdatedInput: map[string]any{"a": 1}}),
}

func observeOnly[E any](hook func(func(context.Context, common.Env, E) error) common.Hook) hookSpec {
	return hookSpec{observe: func(see func(any) error) common.Hook {
		if see == nil {
			return hook(nil)
		}
		return hook(func(_ context.Context, _ common.Env, e E) error { return see(e) })
	}}
}

func emitting[E, R any](hook func(adapt.Run[E, R]) common.Hook, results map[string]*R, invalid ...*R) hookSpec {
	returning := func(res *R) func() common.Hook {
		return func() common.Hook {
			return hook(func(context.Context, common.Env, E) (*R, error) { return res, nil })
		}
	}
	spec := hookSpec{results: map[string]func() common.Hook{}}
	spec.observe = observeOnly(func(run func(context.Context, common.Env, E) error) common.Hook {
		if run == nil {
			return hook(nil)
		}
		return hook(func(ctx context.Context, env common.Env, e E) (*R, error) { return nil, run(ctx, env, e) })
	}).observe
	for name, res := range results {
		spec.results[name] = returning(res)
	}
	for _, res := range invalid {
		spec.invalid = append(spec.invalid, returning(res))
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

func checkHook(t *testing.T, spec hookSpec, manifest common.Manifest, rows []HookCase) {
	t.Helper()
	hook := func(see func(any) error) common.Hook { return resolve(spec.observe(see), manifest) }
	targets := hook(nil).Targets()
	if len(targets) == 0 {
		t.Fatal("the hook targets nothing")
	}
	var want []string
	for _, row := range rows {
		want = append(want, targets[0].Agent+"/"+row.Native)
	}
	requireTargets(t, hook(nil), want...)
	for _, row := range rows {
		t.Run(row.Native, func(t *testing.T) {
			c := nativeCase{Target: targetNamed(t, targets, row.Native), Payload: row.Payload}
			contract(t, c, hook)
			if row.Event != "" {
				var got any
				invoke(t, hook(func(event any) error { got = event; return nil }), c)
				requireEvent(t, got, row.Event)
			}
			checkResults(t, spec, manifest, c, row.Responses)
		})
	}
}

func checkResults(t *testing.T, spec hookSpec, manifest common.Manifest, c nativeCase, want map[string]Response) {
	t.Helper()
	if len(want) != len(spec.results) {
		t.Fatalf("%d expected responses for %d results", len(want), len(spec.results))
	}
	for name, build := range spec.results {
		expected, ok := want[name]
		if !ok {
			t.Fatalf("no expected response for result %q", name)
		}
		if got := invoke(t, resolve(build(), manifest), c); got != expected {
			t.Fatalf("response to %q = %+v, want %+v", name, got, expected)
		}
	}
	for _, build := range spec.invalid {
		out, err := resolve(build(), manifest).Invoke(context.Background(), fakeEnv{}, c.Target, decode(t, c))
		if err == nil || out != nil {
			t.Fatalf("invalid result: Invoke = (%v, %v), want an error", out, err)
		}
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

// nativeCase is a native event, its Target and a payload that decodes with it.
type nativeCase struct {
	Target  common.Target
	Payload string
}

func (c nativeCase) name() string { return c.Target.Agent + "/" + c.Target.Event }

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

type fakeEnv struct{}

// Root returns a fixed repository root.
func (fakeEnv) Root() string { return "/repo" }

// Checks reports a clean repository.
func (fakeEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }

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
	out, err := h.Invoke(context.Background(), fakeEnv{}, c.Target, decode(t, c))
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

func requireTargets(t *testing.T, h common.Hook, want ...string) {
	t.Helper()
	var got []string
	for _, target := range h.Targets() {
		got = append(got, target.Agent+"/"+target.Event)
	}
	slices.Sort(got)
	want = slices.Sorted(slices.Values(want))
	if !slices.Equal(got, want) {
		t.Errorf("targets = %v, want %v", got, want)
	}
}

// requireEvent requires that the JSON encoding of ev is want. It pins every
// exported field of a portable Event without a literal of the Go value.
func requireEvent(t *testing.T, ev any, want string) {
	t.Helper()
	got, err := json.Marshal(ev)
	if err != nil {
		t.Fatalf("marshal %T: %v", ev, err)
	}
	if string(got) != want {
		t.Errorf("event = %s, want %s", got, want)
	}
}

// observed is what a portable hook's Run saw: the agent and native event name
// of the Event it received. Every portable Event embeds both from
// model.Envelope.
type observed struct{ Agent, Name string }

func identify(t *testing.T, event any) observed {
	t.Helper()
	raw, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("marshal %T: %v", event, err)
	}
	var o observed
	if err := json.Unmarshal(raw, &o); err != nil {
		t.Fatalf("unmarshal %T: %v", event, err)
	}
	return o
}

// contract checks what every portable hook shares for the native event c: a
// nil Result gives a nil Output, Run's error is returned with a nil Output, a
// nil Run is an error, Run sees the Event of c's agent and native name, and an
// event of no route is an error.
func contract(t *testing.T, c nativeCase, hook func(see func(any) error) common.Hook) {
	t.Helper()
	boom := errors.New("boom")
	ev := decode(t, c)
	var seen []observed
	h := hook(func(event any) error { seen = append(seen, identify(t, event)); return nil })
	out, err := h.Invoke(context.Background(), fakeEnv{}, c.Target, ev)
	if err != nil || out != nil {
		t.Fatalf("nil Result: Invoke = (%v, %v), want (nil, nil)", out, err)
	}
	if want := (observed{Agent: c.Target.Agent, Name: c.Target.Event}); !slices.Equal(seen, []observed{want}) {
		t.Fatalf("Run saw %v, want %v once", seen, want)
	}

	out, err = hook(func(any) error { return boom }).Invoke(context.Background(), fakeEnv{}, c.Target, ev)
	if !errors.Is(err, boom) || out != nil {
		t.Fatalf("Run error: Invoke = (%v, %v), want (nil, boom)", out, err)
	}

	if out, err = hook(nil).Invoke(context.Background(), fakeEnv{}, c.Target, ev); err == nil || out != nil {
		t.Fatalf("nil Run: Invoke = (%v, %v), want an error", out, err)
	}

	if out, err = h.Invoke(context.Background(), fakeEnv{}, c.Target, foreignEvent{}); err == nil || out != nil {
		t.Fatalf("foreign event: Invoke = (%v, %v), want an error", out, err)
	}
}

type foreignEvent struct{}

// EventName returns a name no agent uses.
func (foreignEvent) EventName() string { return "Foreign" }

// unknownPortable is a portable hook of an event no agent knows.
type unknownPortable struct{ adapt.Unresolved }

// CheckAgentManifest requires that manifest adopts every portable hook into a
// native hook that targets agent alone, and adopts no hook of an unknown event.
func CheckAgentManifest(t *testing.T, agent string, manifest common.Manifest) {
	t.Helper()
	hooks := []common.Hook{
		sessionstart.Hook{},
		sessionend.Hook{},
		userprompt.Hook{},
		pretool.Hook{},
		posttool.Hook{},
		posttoolfailure.Hook{},
		subagentstart.Hook{},
		subagentstop.Hook{},
		stop.Hook{},
		precompact.Hook{},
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
