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
				r.Add(m)
			}
			if got := r.Adopt(nativeHook{}); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("Adopt = %#v, want %#v", got, tt.want)
			}
		})
	}
}

// nativeHook is a hook of one agent's events that does nothing.
type nativeHook Target

func (h nativeHook) Targets() []Target { return []Target{Target(h)} }

func (nativeHook) Invoke(context.Context, Env, Target, Event) (Output, error) { return nil, nil }
