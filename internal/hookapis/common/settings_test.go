package common

import (
	"context"
	"strings"
	"testing"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
)

type settingsEnv struct{ value any }

func (settingsEnv) Root() string                                        { return "/r" }
func (e settingsEnv) Settings() any                                     { return e.value }
func (settingsEnv) Checks(context.Context) ([]checksapi.Finding, error) { return nil, nil }

type guardSettings struct{ Base string }

func TestSettingsOf(t *testing.T) {
	want := &guardSettings{Base: "main"}
	tests := []struct {
		name    string
		value   any
		wantErr string
	}{
		{name: "the module's settings", value: want},
		{name: "a module without settings", value: nil, wantErr: "settings are <nil>, want *common.guardSettings"},
		{name: "another type", value: &struct{ X int }{}, wantErr: "want *common.guardSettings"},
		{name: "by value", value: guardSettings{}, wantErr: "settings are common.guardSettings"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := SettingsOf[guardSettings](settingsEnv{tt.value})
			if tt.wantErr == "" {
				if err != nil || got != want {
					t.Fatalf("SettingsOf = %v, %v, want the module's settings", got, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) || got != nil {
				t.Fatalf("SettingsOf = %v, %v, want nil and an error containing %q", got, err, tt.wantErr)
			}
		})
	}
}
