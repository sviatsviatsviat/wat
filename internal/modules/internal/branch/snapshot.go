package branch

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// binarySniffLen is how many leading bytes git inspects for a NUL byte to
// call a file binary.
const binarySniffLen = 8000

// snapshot is a file's text at one point in time.
type snapshot struct {
	text   string
	exists bool
	// skip marks what Changes does not report: a binary file or something
	// that is not a file, such as a directory or a submodule.
	skip bool
}

// newSnapshot returns the snapshot of content, which is skipped when binary.
func newSnapshot(content []byte) snapshot {
	head := content[:min(len(content), binarySniffLen)]
	if bytes.IndexByte(head, 0) >= 0 {
		return snapshot{exists: true, skip: true}
	}
	return snapshot{text: string(content), exists: true}
}

// readBase returns, for each of paths in order, the snapshot of the file in
// the commit at ref, reading them with one git process. The paths are
// relative to Root and already validated to hold no newline.
func (g Git) readBase(ctx context.Context, ref string, paths []string) ([]snapshot, error) {
	if len(paths) == 0 {
		return nil, nil
	}
	prefix, err := g.prefix(ctx)
	if err != nil {
		return nil, err
	}
	var in strings.Builder
	for _, path := range paths {
		in.WriteString(ref + ":" + prefix + path + "\n")
	}
	cmd := exec.CommandContext(ctx, "git", "cat-file", "--batch")
	out, err := g.run(cmd, in.String())
	if err != nil {
		return nil, err
	}
	snapshots := make([]snapshot, 0, len(paths))
	for _, path := range paths {
		var snap snapshot
		snap, out, err = parseObject(out)
		if err != nil {
			return nil, fmt.Errorf("reading %q at %s: %w", path, ref, err)
		}
		snapshots = append(snapshots, snap)
	}
	return snapshots, nil
}

// parseObject reads one answer of "git cat-file --batch" from the start of
// out and returns it with the rest of out. An answer is either
// "<name> missing\n" or "<id> <type> <size>\n<size bytes>\n".
func parseObject(out []byte) (snapshot, []byte, error) {
	header, rest, found := bytes.Cut(out, []byte("\n"))
	if !found {
		return snapshot{}, nil, errors.New("git ended before the answer did")
	}
	if bytes.HasSuffix(header, []byte(" missing")) {
		return snapshot{}, rest, nil
	}
	fields := strings.Fields(string(header))
	if len(fields) != 3 {
		return snapshot{}, nil, fmt.Errorf("unexpected answer %q", header)
	}
	size, err := strconv.Atoi(fields[2])
	if err != nil || size < 0 || len(rest) < size+1 {
		return snapshot{}, nil, fmt.Errorf("unexpected answer %q", header)
	}
	content, rest := rest[:size], rest[size+1:]
	if fields[1] != "blob" {
		return snapshot{exists: true, skip: true}, rest, nil
	}
	return newSnapshot(content), rest, nil
}

// readCheckout returns the snapshot of the file at path in root as it is now.
// A path that names nothing is absent. A symbolic link is read as its target,
// which is what git stores for it. root confines the read to the working tree.
func readCheckout(root *os.Root, path string) (snapshot, error) {
	name := filepath.FromSlash(path)
	info, err := root.Lstat(name)
	if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
		return snapshot{}, nil
	}
	if err != nil {
		return snapshot{}, err
	}
	var content []byte
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		target, err := root.Readlink(name)
		if err != nil {
			return snapshot{}, err
		}
		content = []byte(filepath.ToSlash(target))
	case info.Mode().IsRegular():
		content, err = root.ReadFile(name)
		if err != nil {
			return snapshot{}, err
		}
	default:
		return snapshot{exists: true, skip: true}, nil
	}
	return newSnapshot(content), nil
}
