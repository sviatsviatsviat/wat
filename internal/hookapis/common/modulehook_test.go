package common

import (
	"context"
	"errors"
	"reflect"
	"testing"
)

func TestModuleHook_Invoke(t *testing.T) {
	boom := errors.New("boom")
	tests := []struct {
		name, want string
		err        error
	}{
		{name: "success"},
		{name: "the module and event come before the hook's error", err: boom, want: "module gh: Ping: boom"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := ModuleHook{Module: "gh", Hook: ResultHook[pingEvent, pingOutput]{Run: func(context.Context, Env, pingEvent) (pingOutput, error) {
				return nil, tt.err
			}}}

			out, err := h.Invoke(context.Background(), fakeEnv{}, testTarget, pingEvent{})

			if out != nil || !errors.Is(err, tt.err) || (err != nil && err.Error() != tt.want) {
				t.Fatalf("Invoke = (%v, %v), want no output and the error %q", out, err, tt.want)
			}
		})
	}
}

func TestModuleHook_adoption(t *testing.T) {
	native := stubHook{targets: []Target{{Event: pingEventName}}}
	tests := []struct {
		name     string
		manifest Manifest
		want     Hook
	}{
		{name: "the manifest sees the module's hook", manifest: adoptingManifest{native}, want: ModuleHook{Module: "gh", Hook: native}},
		{name: "not adopted", manifest: adoptingManifest{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := adopt(tt.manifest, ModuleHook{Module: "gh", Hook: stubHook{}})

			if !reflect.DeepEqual(got, tt.want) || ok != (tt.want != nil) {
				t.Fatalf("adopt = (%#v, %t), want %#v", got, ok, tt.want)
			}
		})
	}
}
