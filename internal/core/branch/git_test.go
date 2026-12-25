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
			if _, _, err := g.ReadFile(context.Background(), tt.base, keepFile); !errors.Is(err, ErrNoBase) {
				t.Errorf("ReadFile error = %v, want ErrNoBase", err)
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
	writeFile(t, root, untrackedFile, "u\n")

	got, err := Git{Root: root}.Changes(context.Background(), mainBranch)
	if err != nil {
		t.Fatal(err)
	}
	want := []Change{
		{Path: editFile, Old: oneText, New: "two\n", OldExists: true, NewExists: true},
		{Path: untrackedFile, New: "u\n", NewExists: true},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Changes = %+v, want %+v", got, want)
	}
}

func TestGit_Changes_headIgnoresCommittedChanges(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{keepFile: keepText})
	newBranch(t, root)
	commitFiles(t, root, map[string]string{branchFile: bText})

	got, err := Git{Root: root}.Changes(context.Background(), "HEAD")
	if err != nil || len(got) != 0 {
		t.Errorf("Changes = %+v, %v, want none", got, err)
	}
}

const (
	untrackedFile = "untracked.txt"
	branchFile    = "branch.txt"
	mainFile      = "main.txt"
	nestedFile    = "proj/dir/in.txt"
)

func leftBehind(t *testing.T, root string) {
	newBranch(t, root)
	commitFiles(t, root, map[string]string{branchFile: bText})
	switchTo(t, root, mainBranch)
	commitFiles(t, root, map[string]string{mainFile: mText})
	switchTo(t, root, featureBranch)
}

func mergedBase(t *testing.T, root string) {
	leftBehind(t, root)
	runGit(t, root, "merge", "--quiet", "--no-ff", "-m", "merge", mainBranch)
	commitFiles(t, root, map[string]string{editFile: "after merge\n"})
}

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

func TestGit_ReadFile(t *testing.T) {
	top := newRepo(t)
	commitFiles(t, top, map[string]string{"in-top.txt": xText, nestedFile: xText, "proj/with space.txt": xText, "proj/empty.txt": ""})
	newBranch(t, top)
	commitFiles(t, top, map[string]string{nestedFile: bText, "proj/branch-only.txt": xText})

	for _, tt := range []struct {
		path, want string
		exists     bool
	}{
		{path: "dir/in.txt", want: xText, exists: true},
		{path: "with space.txt", want: xText, exists: true},
		{path: "empty.txt", exists: true},
		{path: "in-top.txt"},
		{path: nestedFile},
		{path: "branch-only.txt"},
	} {
		t.Run(tt.path, func(t *testing.T) {
			got, exists, err := Git{Root: filepath.Join(top, subRoot)}.ReadFile(context.Background(), mainBranch, tt.path)
			if err != nil || got != tt.want || exists != tt.exists {
				t.Errorf("ReadFile = %q, %v, %v; want %q, %v", got, exists, err, tt.want, tt.exists)
			}
		})
	}
}

func TestGit_ReadFile_rejects(t *testing.T) {
	root := newRepo(t)
	commitFiles(t, root, map[string]string{keepFile: "k\n", "image.bin": "a\x00b", "dir/in.txt": xText})
	for _, tt := range []struct{ name, base, path string }{
		{"newline in path", mainBranch, "a\nb"},
		{"option as base", "-x", keepFile},
		{"a binary file", mainBranch, "image.bin"},
		{"a directory", mainBranch, "dir"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			_, _, err := Git{Root: root}.ReadFile(context.Background(), tt.base, tt.path)
			if err == nil || errors.Is(err, ErrNoBase) {
				t.Errorf("error = %v, want one other than ErrNoBase", err)
			}
		})
	}
}

const subRoot = "proj"

const (
	twoText   = "one\ntwo\n"
	byeText   = "bye\n"
	addedText = "added\n"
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
