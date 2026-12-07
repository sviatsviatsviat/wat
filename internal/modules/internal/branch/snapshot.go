package branch

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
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
