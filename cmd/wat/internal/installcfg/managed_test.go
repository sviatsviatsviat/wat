package installcfg

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestParseWatFlags(t *testing.T) {
	agent, event, ok := ParseWatFlags("/usr/bin/wat hook --agent claude --event PreToolUse")
	if !ok || agent != "claude" || event != "PreToolUse" {
		t.Fatalf("got %q %q %v", agent, event, ok)
	}
}

func TestWatHookCommand_quotesPathsWithSpaces(t *testing.T) {
	watAbs := filepath.Join("C:", "Program Files", "wat", "wat.exe")
	got := watHookCommand(watAbs, "claude", "PreToolUse")
	if !strings.HasPrefix(got, claudeRootPrefix+`"`) || !strings.Contains(got, `" hook --agent claude --event PreToolUse`) {
		t.Fatalf("watHookCommand = %q", got)
	}
	if !IsWatManagedCommand(got, "claude", "PreToolUse", watAbs) {
		t.Fatalf("quoted command not recognized as managed: %q", got)
	}
	plain := watHookCommand(`/usr/bin/wat`, "cursor", "sessionStart")
	if plain != `/usr/bin/wat hook --agent cursor --event sessionStart` {
		t.Fatalf("plain watHookCommand = %q", plain)
	}
}

func TestWatHookCommand_escapesShellMetacharacters(t *testing.T) {
	tests := []struct {
		name   string
		watAbs string
		want   string
	}{
		{
			name:   "dollar",
			watAbs: `/opt/$HOME/wat`,
			want:   `"/opt/\$HOME/wat" hook --agent claude --event PreToolUse`,
		},
		{
			name:   "backticks",
			watAbs: "/tmp/wat`id`.bin",
			want:   "\"/tmp/wat\\`id\\`.bin\" hook --agent claude --event PreToolUse",
		},
		{
			name:   "windows backslashes",
			watAbs: `C:\Tools\wat\wat.exe`,
			want:   `"C:\\Tools\\wat\\wat.exe" hook --agent claude --event PreToolUse`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := watHookCommand(tt.watAbs, "claude", "PreToolUse")
			if got != claudeRootPrefix+tt.want {
				t.Fatalf("watHookCommand = %q, want %q", got, tt.want)
			}
			if !IsWatManagedCommand(got, "claude", "PreToolUse", tt.watAbs) {
				t.Fatalf("escaped command not recognized as managed: %q", got)
			}
		})
	}
}

func TestIsWatManagedCommand_exactEvent(t *testing.T) {
	watAbs := "/usr/bin/wat"
	if !IsWatManagedCommand(watAbs+" hook --agent claude --event PostToolUse", "claude", "PostToolUse", watAbs) {
		t.Fatal("expected match for PostToolUse")
	}
	if IsWatManagedCommand(watAbs+" hook --agent claude --event PostToolUseFailure", "claude", "PostToolUse", watAbs) {
		t.Fatal("PostToolUseFailure must not match PostToolUse")
	}
	if IsWatManagedCommand(watAbs+" hook --agent claude --event PostToolUse && echo", "claude", "PostToolUse", watAbs) {
		t.Fatal("trailing shell tokens must not match")
	}
}

func TestIsWatManagedAgentCommand_ignoresEvent(t *testing.T) {
	watAbs := "/usr/bin/wat"
	if !IsWatManagedAgentCommand(watAbs+" hook --agent cursor --event beforeShellExecution", "cursor", watAbs) {
		t.Fatal("expected cursor command to match regardless of event")
	}
	if IsWatManagedAgentCommand(watAbs+" hook --agent claude --event PreToolUse", "cursor", watAbs) {
		t.Fatal("command for another agent must not match")
	}
}

func TestIsWatManagedCommand_recognizesQuotedAndBasename(t *testing.T) {
	watAbs := `/usr/local/bin/wat`
	tests := []struct {
		name    string
		command string
		want    bool
	}{
		{
			name:    "quoted absolute path",
			command: `"/usr/local/bin/wat" hook --agent claude --event PreToolUse`,
			want:    true,
		},
		{
			name:    "quoted path with spaces",
			command: `"C:\Program Files\wat\wat.exe" hook --agent claude --event PreToolUse`,
			want:    true,
		},
		{
			name:    "basename with exe suffix",
			command: `Wat.EXE hook --agent claude --event PreToolUse`,
			want:    true,
		},
		{
			name:    "from the Claude Code project root",
			command: `cd "$CLAUDE_PROJECT_DIR" && /usr/local/bin/wat hook --agent claude --event PreToolUse`,
			want:    true,
		},
		{
			name:    "from another directory",
			command: `cd /tmp && /usr/local/bin/wat hook --agent claude --event PreToolUse`,
			want:    false,
		},
		{
			name:    "other wat subcommand",
			command: `/usr/local/bin/wat check --agent claude --event PreToolUse`,
			want:    false,
		},
		{
			name:    "other path with wat basename",
			command: `/other/wat hook --agent claude --event PreToolUse`,
			want:    true,
		},
		{
			name:    "non-wat basename",
			command: `/usr/bin/hook hook --agent claude --event PreToolUse`,
			want:    false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := IsWatManagedCommand(tt.command, "claude", "PreToolUse", watAbs)
			if got != tt.want {
				t.Fatalf("IsWatManagedCommand(%q) = %v, want %v", tt.command, got, tt.want)
			}
			gotAgent := IsWatManagedAgentCommand(tt.command, "claude", watAbs)
			if gotAgent != tt.want {
				t.Fatalf("IsWatManagedAgentCommand(%q) = %v, want %v", tt.command, gotAgent, tt.want)
			}
		})
	}
}

func TestMentionsWatCommand(t *testing.T) {
	for command, want := range map[string]bool{
		"/usr/bin/wat hook --agent claude --event Stop": true,
		"echo unrelated":     false,
		"/usr/bin/wat check": false,
	} {
		if got := MentionsWatCommand(command); got != want {
			t.Fatalf("MentionsWatCommand(%q) = %v, want %v", command, got, want)
		}
	}
}
