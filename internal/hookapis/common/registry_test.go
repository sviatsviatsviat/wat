package common

import (
	"context"
	"reflect"
	"testing"
)

func TestRegistry_Adopt(t *testing.T) {
	first := Group{nativeHook{Agent: "a"}}
	second := Group{nativeHook{Agent: "b"}}
	tests := []struct {
		name      string
		manifests []Manifest
		want      Group
	}{
		{name: "no agent"},
		{name: "no agent adopts it", manifests: []Manifest{adoptingManifest{}}},
		{name: "in the order they were added", manifests: []Manifest{adoptingManifest{first}, adoptingManifest{}, adoptingManifest{second}}, want: Group{first, second}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var r Registry
			for _, m := range tt.manifests {
				r.Register(Agent{Manifest: m}, 0, nil)
			}
			if got := r.Adopt(nativeHook{}); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Adopt = %#v, want %#v", got, tt.want)
			}
		})
	}
}

type nativeHook Target

func (h nativeHook) Targets() []Target { return []Target{Target(h)} }

func (nativeHook) Invoke(context.Context, Env, Target, Event) (Output, error) { return nil, nil }

func TestRegistry_Agents(t *testing.T) {
	var r Registry
	r.Register(Agent{Name: "a"}, 0, nil)
	r.Register(Agent{Name: "b"}, 0, nil)
	r.Agents()[0].Name = "changed"
	if got := r.Agents(); len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" {
		t.Fatalf("Agents = %v", got)
	}
}
