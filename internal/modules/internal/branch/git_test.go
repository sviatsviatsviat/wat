package branch

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestGit_Changes_rejectsBadBase(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{keepFile: "k\n"})
	for _, base := range []string{"", "-x", "--all", "a b", "a\nb", "a\tb"} {
		t.Run(strings.ReplaceAll(base, "\n", `\n`), func(t *testing.T) {
			_, err := Git{Root: root}.Changes(context.Background(), base)
			if err == nil || errors.Is(err, ErrNoBase) {
				t.Fatalf("Changes(%q) error = %v, want a validation error other than ErrNoBase", base, err)
			}
		})
	}
}

func TestGit_noBase(t *testing.T) {
	empty := newRepo(t)
	withCommit := newRepo(t)
	commitFiles(t, withCommit, map[string]string{keepFile: "k\n"})

	tests := []struct {
		name, root, base string
	}{
		{"missing branch", withCommit, "nope"},
		{"repository without commits", empty, mainBranch},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := Git{Root: tt.root}
			if _, err := g.Changes(context.Background(), tt.base); !errors.Is(err, ErrNoBase) {
				t.Errorf("Changes error = %v, want ErrNoBase", err)
			}
			if _, err := g.ExistsOnBase(context.Background(), tt.base, keepFile); !errors.Is(err, ErrNoBase) {
				t.Errorf("ExistsOnBase error = %v, want ErrNoBase", err)
			}
		})
	}
}

func TestGit_Changes_branchSinceBase(t *testing.T) {
	const (
		revertFile = "revert.txt"
		goneFile   = "gone.txt"
		localFile  = "local.txt"
		newFile    = "dir/new.txt"
		addedFile  = "added.txt"
		binFile    = "image.bin"
	)
	root := newRepo(t)
	commitFiles(t, root, map[string]string{
		keepFile: keepText, editFile: oneText, revertFile: "before\n", goneFile: byeText,
		localFile: "local\n", ".gitignore": "*.log\n", "empty.txt": "", binFile: "a\x00b",
	})
	newBranch(t, root)
	commitFiles(t, root, map[string]string{
		editFile: twoText, revertFile: "during\n", addedFile: addedText, binFile: "a\x00c",
	}, goneFile)

	writeFile(t, root, revertFile, "before\n")
	writeFile(t, root, localFile, "local\nedited\n")
	writeFile(t, root, newFile, "new\n")
	writeFile(t, root, "debug.log", "ignored\n")
	writeFile(t, root, "empty.txt", "")

	got, err := Git{Root: root}.Changes(context.Background(), mainBranch)
	if err != nil {
		t.Fatal(err)
	}
	want := []Change{
		{Path: addedFile, New: addedText, NewExists: true},
		{Path: goneFile, Old: byeText, OldExists: true},
		{Path: editFile, Old: oneText, New: twoText, OldExists: true, NewExists: true},
		{Path: localFile, Old: "local\n", New: "local\nedited\n", OldExists: true, NewExists: true},
		{Path: newFile, New: "new\n", NewExists: true},
	}
	slices.SortFunc(want, func(a, b Change) int { return strings.Compare(a.Path, b.Path) })
	if !slices.Equal(got, want) {
		t.Errorf("Changes =\n%+v\nwant\n%+v", got, want)
	}
}

func TestGit_Changes_headAtBase(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{keepFile: keepText, editFile: oneText})
	writeFile(t, root, editFile, "two\n")
	writeFile(t, root, "untracked.txt", "u\n")

	got, err := Git{Root: root}.Changes(context.Background(), mainBranch)
	if err != nil {
		t.Fatal(err)
	}
	want := []Change{
		{Path: editFile, Old: oneText, New: "two\n", OldExists: true, NewExists: true},
		{Path: "untracked.txt", New: "u\n", NewExists: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Changes = %+v, want %+v", got, want)
	}
}

const (
	branchFile = "branch.txt"
	mainFile   = "main.txt"
)

// leftBehind builds a feature branch whose base moved on after it left.
func leftBehind(t *testing.T, root string) {
	newBranch(t, root)
	commitFiles(t, root, map[string]string{branchFile: bText})
	switchTo(t, root, mainBranch)
	commitFiles(t, root, map[string]string{mainFile: mText})
	switchTo(t, root, featureBranch)
}

// mergedBase builds a feature branch that merged its base after the base moved
// on, so HEAD ^base has two boundary commits.
func mergedBase(t *testing.T, root string) {
	leftBehind(t, root)
	runGit(t, root, "merge", "--quiet", "--no-ff", "-m", "merge", mainBranch)
	commitFiles(t, root, map[string]string{editFile: "after merge\n"})
}

// behindBase builds a feature branch that is an ancestor of its base.
func behindBase(t *testing.T, root string) {
	newBranch(t, root)
	switchTo(t, root, mainBranch)
	commitFiles(t, root, map[string]string{mainFile: mText})
	switchTo(t, root, featureBranch)
}

func TestGit_Changes_mergeBase(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T, root string)
		want  []string
	}{
		{"base advanced after the branch left it", leftBehind, []string{branchFile}},
		{"base merged into the branch", mergedBase, []string{branchFile, editFile}},
		{"branch behind the base", behindBase, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepo(t)
			commitFiles(t, root, map[string]string{editFile: "start\n"})
			tt.build(t, root)

			got, err := Git{Root: root}.Changes(context.Background(), mainBranch)
			if err != nil {
				t.Fatal(err)
			}
			var paths []string
			for _, c := range got {
				paths = append(paths, c.Path)
			}
			if !slices.Equal(paths, tt.want) {
				t.Errorf("changed paths = %q, want %q", paths, tt.want)
			}
		})
	}
}

func TestGit_Changes_unrelatedHistory(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{keepFile: "k\n"})
	runGit(t, root, "switch", "--quiet", "--orphan", "other")
	commitFiles(t, root, map[string]string{editFile: "e\n"})

	_, err := Git{Root: root}.Changes(context.Background(), mainBranch)
	if err == nil || errors.Is(err, ErrNoBase) || !strings.Contains(err.Error(), "share no history") {
		t.Errorf("Changes error = %v, want a no-shared-history error", err)
	}
}

func TestGit_ExistsOnBase(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{dirInFile: xText, spaceFile: xText})
	newBranch(t, root)
	commitFiles(t, root, map[string]string{branchOnlyFile: xText})
	writeFile(t, root, "untracked.txt", xText)

	tests := []existsCase{
		{dirInFile, true},
		{spaceFile, true},
		{"dir", true},
		{branchOnlyFile, false},
		{"untracked.txt", false},
		{"dir/missing.txt", false},
	}
	assertExistsOnBase(t, Git{Root: root}, tests)
}

// existsCase is a path and whether ExistsOnBase must find it on mainBranch.
type existsCase struct {
	path string
	want bool
}

func assertExistsOnBase(t *testing.T, g Git, tests []existsCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			got, err := g.ExistsOnBase(context.Background(), mainBranch, tt.path)
			if err != nil || got != tt.want {
				t.Errorf("ExistsOnBase(%q) = %v, %v; want %v", tt.path, got, err, tt.want)
			}
		})
	}
}

func TestGit_ExistsOnBase_rejects(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{keepFile: "k\n"})
	tests := []struct{ name, base, path string }{
		{"empty path", mainBranch, ""},
		{"newline in path", mainBranch, "a\nb"},
		{"option as base", "-x", keepFile},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Git{Root: root}.ExistsOnBase(context.Background(), tt.base, tt.path)
			if err == nil || errors.Is(err, ErrNoBase) {
				t.Errorf("error = %v, want a validation error other than ErrNoBase", err)
			}
		})
	}
}

func TestGit_StateDir(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{keepFile: "k\n"})
	linked := filepath.Join(t.TempDir(), "linked")
	runGit(t, root, "worktree", "add", "--quiet", "-b", featureBranch, linked)

	mainDir, err := Git{Root: root}.StateDir(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	linkedDir, err := Git{Root: linked}.StateDir(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(mainDir) || filepath.Base(mainDir) != ".git" {
		t.Errorf("StateDir of the main working tree = %q, want an absolute .git directory", mainDir)
	}
	if !filepath.IsAbs(linkedDir) || linkedDir == mainDir || !strings.Contains(linkedDir, "worktrees") {
		t.Errorf("StateDir of the linked working tree = %q, want its own directory below %q", linkedDir, mainDir)
	}
}

func TestGit_StateDir_outsideRepository(t *testing.T) {
	root := t.TempDir()
	t.Setenv("GIT_CEILING_DIRECTORIES", filepath.Dir(root))
	_, err := Git{Root: root}.StateDir(context.Background())
	if err == nil || !strings.Contains(err.Error(), "git rev-parse") {
		t.Errorf("StateDir error = %v, want one that names the git command", err)
	}
}

// subRoot is the directory of the repository that holds .wat.json in the tests of
// a project below the top of the working tree.
const subRoot = "proj"

const (
	twoText        = "one\ntwo\n"
	spaceFile      = "with space.txt"
	byeText        = "bye\n"
	addedText      = "added\n"
	dirInFile      = "dir/in.txt"
	branchOnlyFile = "branch-only.txt"
)

func TestGit_Changes_rootBelowTop(t *testing.T) {
	top := newRepo(t)
	root := filepath.Join(top, subRoot)
	commitFiles(t, top, map[string]string{
		"outside.txt": oneText, "other/outside.txt": oneText,
		"proj/keep.txt": keepText, "proj/dir/edit.txt": oneText, "proj/gone.txt": byeText,
	})
	newBranch(t, top)
	commitFiles(t, top, map[string]string{
		"outside.txt": twoText, "proj/dir/edit.txt": twoText, "proj/added.txt": addedText,
	}, "proj/gone.txt")
	writeFile(t, top, "proj/keep.txt", "keep\nedited\n")
	writeFile(t, top, "other/outside.txt", "one\nedited\n")
	writeFile(t, top, "proj/new/untracked.txt", "new\n")
	writeFile(t, top, "untracked-outside.txt", "new\n")

	got, err := Git{Root: root}.Changes(context.Background(), mainBranch)
	if err != nil {
		t.Fatal(err)
	}
	want := []Change{
		{Path: "added.txt", New: addedText, NewExists: true},
		{Path: "dir/edit.txt", Old: oneText, New: twoText, OldExists: true, NewExists: true},
		{Path: "gone.txt", Old: byeText, OldExists: true},
		{Path: keepFile, Old: keepText, New: "keep\nedited\n", OldExists: true, NewExists: true},
		{Path: "new/untracked.txt", New: "new\n", NewExists: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Changes = %+v\nwant %+v", got, want)
	}
}

func TestGit_ExistsOnBase_rootBelowTop(t *testing.T) {
	top := newRepo(t)
	commitFiles(t, top, map[string]string{
		"proj/dir/in.txt": xText, "proj/with space.txt": xText, "in-top.txt": xText,
	})
	newBranch(t, top)
	commitFiles(t, top, map[string]string{"proj/branch-only.txt": xText})

	tests := []existsCase{
		{dirInFile, true},
		{spaceFile, true},
		{"dir", true},
		{"in-top.txt", false},
		{"proj/dir/in.txt", false},
		{branchOnlyFile, false},
	}
	assertExistsOnBase(t, Git{Root: filepath.Join(top, subRoot)}, tests)
}
