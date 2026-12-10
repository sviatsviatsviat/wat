package docs

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"testing"
	"testing/fstest"

	"github.com/sviatsviatsviat/wat/internal/checksapi"
	"github.com/sviatsviatsviat/wat/internal/hooktest"
	"github.com/sviatsviatsviat/wat/internal/setting/settingtest"
)

const (
	moduleName = "docs"
	checkName  = "links"
	docFile    = "docs/doc.md"
)

// finding is a finding of the links check in docFile at line.
func finding(line, message string) checksapi.Finding {
	return checksapi.Finding{Module: moduleName, Check: checkName, Where: fmt.Sprintf("%s:%s", docFile, line), Message: message}
}

// linkRepo is a Repo whose git lists the Markdown file doc.md in a tree that
// also holds the files links may point to.
func linkRepo(t *testing.T, markdown string) *checksapi.Repo {
	t.Helper()
	repo := checksapi.NewRepo("/r", moduleName, checkName)
	repo.FS = fstest.MapFS{
		"README.md":         {Data: []byte("# readme")},
		docFile:             {Data: []byte(markdown)},
		"docs/guide.md":     {Data: []byte("# guide")},
		"docs/my file.md":   {Data: []byte("# spaced")},
		"docs/img/logo.png": {Data: []byte("png")},
		"docs/dangling":     {Data: []byte("nowhere"), Mode: fs.ModeSymlink},
	}
	repo.UnignoredFiles = func(context.Context) ([]string, error) {
		return []string{"docs/doc.md", "docs/img/logo.png", "docs/deleted.md"}, nil
	}
	return repo
}

func TestCheckLinks(t *testing.T) {
	tests := []struct {
		name     string
		markdown string
		want     []checksapi.Finding
	}{
		{
			name: "links that resolve",
			markdown: `[g](guide.md) [g](./guide.md#intro) [t](guide.md "Title") ![l](img/logo.png)
[r](../README.md) [root](/README.md) [s](my%20file.md) [d](dangling) [dir](img/)
`,
		},
		{
			name:     "links that leave the file or the repository by URL",
			markdown: "[w](https://example.com/x.md) [h](http://x) [m](mailto:a@b.c) [a](#anchor)\n",
		},
		{
			name:     "code blocks are not read",
			markdown: "```\n[x](missing.md)\n```\n",
		},
		{
			name:     "broken links at their lines",
			markdown: "# t\n\n```md\n[x](in-code.md)\n```\n[a](missing.md) and [b](guide.md/x)\n[c](/nope.md#top)\n",
			want: []checksapi.Finding{
				finding("6", "broken link missing.md"),
				finding("6", "broken link guide.md/x"),
				finding("7", "broken link /nope.md#top"),
			},
		},
		{
			name:     "malformed and escaping links",
			markdown: "[a](bad%zz.md)\n[b](../../outside.md)\n",
			want: []checksapi.Finding{
				finding("1", "malformed link bad%zz.md"),
				finding("2", "link ../../outside.md leaves the repository"),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := linkRepo(t, tt.markdown)
			if err := checkLinks(context.Background(), repo); err != nil {
				t.Fatal(err)
			}
			if got := repo.Findings(); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("findings = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCheckLinks_gitFails(t *testing.T) {
	errGit := errors.New("not a git repository")
	repo := checksapi.NewRepo("/r", moduleName, checkName)
	repo.UnignoredFiles = func(context.Context) ([]string, error) { return nil, errGit }
	if err := checkLinks(context.Background(), repo); !errors.Is(err, errGit) {
		t.Fatalf("err = %v, want %v", err, errGit)
	}
}

func TestRegister(t *testing.T) {
	m := hooktest.Registered(t, Register, settingtest.Store{})
	if m.Name != moduleName || m.Summary == "" || len(m.Hooks) != 0 {
		t.Fatalf("module = %+v, want the docs module without hooks", m)
	}
	if len(m.Checks) != 1 || m.Checks[0].Name != checkName || !m.Checks[0].Valid() || m.Checks[0].Summary == "" {
		t.Fatalf("checks = %+v, want one valid check named links", m.Checks)
	}
}
