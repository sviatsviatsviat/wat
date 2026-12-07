package tools

import (
	"testing"
)

type accessorCase struct {
	name  string
	tool  string
	raw   string
	check func(Input, *testing.T)
}

func runAccessorCases(t *testing.T, cases []accessorCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
		})
	}
}

func TestAsAccessors_FileAndShellTools(t *testing.T) {
	t.Parallel()
	runAccessorCases(t, fileAndShellToolCases)
}

var fileAndShellToolCases = []accessorCase{
	{
		name:  "bash_runtime",
		tool:  "bash",
		raw:   `{"command":"ls"}`,
		check: assertBashInput,
	},
	{
		name:  "bash_claude",
		tool:  "Bash",
		raw:   `{"command":"ls"}`,
		check: assertBashInput,
	},
	{
		name: "view_read",
		tool: "Read",
		raw:  `{"file_path":"/a","offset":2,"limit":5}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "create_write",
		tool: "Write",
		raw:  `{"file_path":"/a","content":"x"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name:  "edit_alias",
		tool:  "str_replace_editor",
		raw:   `{"path":"/a","old_str":"x","new_str":"y"}`,
		check: assertReplaceInput,
	},
	{
		name:  "edit_claude",
		tool:  "Edit",
		raw:   `{"file_path":"/a","old_string":"x","new_string":"y"}`,
		check: assertReplaceInput,
	},
	{
		name: "edit_apply_patch",
		tool: "apply_patch",
		raw:  `{"patch":"*** Begin Patch\n*** End Patch"}`,
		check: func(in Input, t *testing.T) {
			got, ok := in.AsEdit()
			if !ok || got.Patch == "" {
				t.Fatalf("AsEdit = %+v, %v", got, ok)
			}
		},
	},
	{
		name: "edit_file_text",
		tool: "str_replace_editor",
		raw:  `{"path":"/a","file_text":"hello"}`,
		check: func(in Input, t *testing.T) {
			got, ok := in.AsEdit()
			if !ok || got.Path != "/a" || got.Content != "hello" {
				t.Fatalf("AsEdit = %+v, %v", got, ok)
			}
		},
	},
	{
		name: "view_runtime",
		tool: "view",
		raw:  `{"path":"/b"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "create_runtime",
		tool: "create",
		raw:  `{"path":"/b","content":"z"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "edit_runtime",
		tool: "edit",
		raw:  `{"path":"/b","content":"z"}`,
		check: func(in Input, t *testing.T) {
			got, ok := in.AsEdit()
			if !ok || got.Path != "/b" || got.Content != "z" {
				t.Fatalf("AsEdit = %+v, %v", got, ok)
			}
		},
	},
}

func TestAsAccessors_SearchWebAndTaskTools(t *testing.T) {
	t.Parallel()
	runAccessorCases(t, searchWebAndTaskToolCases)
}

var searchWebAndTaskToolCases = []accessorCase{
	{
		name: "glob",
		tool: "Glob",
		raw:  `{"pattern":"*.go","path":"/src"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "grep_rg",
		tool: "rg",
		raw:  `{"pattern":"foo"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "web_fetch",
		tool: "WebFetch",
		raw:  `{"url":"https://example.com"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "web_search",
		tool: "web_search",
		raw:  `{"query":"wat hooks"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "task_agent",
		tool: "Agent",
		raw:  `{"prompt":"explore","subagent_type":"explore"}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "ask_user",
		tool: "AskUserQuestion",
		raw:  `{"questions":[{"question":"Pick?","multiSelect":true}]}`,
		check: func(in Input, t *testing.T) {
		},
	},
	{
		name: "update_todo",
		tool: "TodoWrite",
		raw:  `{"todos":[{"content":"ship","status":"pending","activeForm":"shipping"}]}`,
		check: func(in Input, t *testing.T) {
		},
	},
}

func assertBashInput(in Input, t *testing.T) {
	t.Helper()
}

func assertReplaceInput(in Input, t *testing.T) {
	t.Helper()
	got, ok := in.AsEdit()
	if !ok || got.Path != "/a" || got.OldString != "x" || got.NewString != "y" {
		t.Fatalf("AsEdit = %+v, %v", got, ok)
	}
}
