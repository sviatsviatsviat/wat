package common

import (
	"encoding/json"
	"testing"
)

func TestToolFields_BindToolInput(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		payload string
		wantErr bool
		want    ToolFields[Input, *Input]
	}{
		{
			name:    "binds tool input",
			payload: `{"tool_name":"Glob","tool_input":{"pattern":"*.go"},"tool_use_id":"tu-1"}`,
			want:    ToolFields[Input, *Input]{ToolName: "Glob", ToolInput: newInput("Glob", json.RawMessage(`{"pattern":"*.go"}`)), ToolUseID: "tu-1"},
		},
		{
			name:    "missing tool name",
			payload: `{"tool_input":{"pattern":"*.go"}}`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var got ToolFields[Input, *Input]
			if err := json.Unmarshal([]byte(tt.payload), &got); err != nil {
				t.Fatalf("Unmarshal: %v", err)
			}
			err := got.BindToolInput([]byte(tt.payload))
			if (err != nil) != tt.wantErr {
				t.Fatalf("BindToolInput error = %v, want error %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got.ToolName != tt.want.ToolName || got.ToolUseID != tt.want.ToolUseID ||
				got.ToolInput.Name() != tt.want.ToolInput.Name() || string(got.ToolInput.Raw()) != string(tt.want.ToolInput.Raw()) {
				t.Fatalf("BindToolInput = %+v, want %+v", got, tt.want)
			}
		})
	}
}
