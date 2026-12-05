// Package inspect is ten's read-only view of the filesystem, and the one
// place that decides whether a target is still the resource ten recorded.
package inspect

import (
	"fmt"
	"os"

	"github.com/rinsyan0518/ten/internal/pathresolve"
	"github.com/rinsyan0518/ten/internal/state"
)

// Entry is what Inspect saw at a path, without following symlinks.
type Entry struct {
	Exists    bool
	IsSymlink bool
	IsRegular bool
	LinkDest  string
}

// Inspector reads the filesystem and never writes.
type Inspector interface {
	Inspect(path string) (Entry, error)
	ReadFile(path string) ([]byte, error)
}

type osInspector struct{}

// OS returns the Inspector backed by the real filesystem.
func OS() Inspector { return osInspector{} }

func (osInspector) Inspect(path string) (Entry, error) {
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return Entry{}, nil
	}
	if err != nil {
		return Entry{}, fmt.Errorf("lstat %s: %w", path, err)
	}
	entry := Entry{Exists: true, IsRegular: info.Mode().IsRegular()}
	if info.Mode()&os.ModeSymlink != 0 {
		entry.IsSymlink = true
		if entry.LinkDest, err = os.Readlink(path); err != nil {
			return Entry{}, fmt.Errorf("readlink %s: %w", path, err)
		}
	}
	return entry, nil
}

func (osInspector) ReadFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

// Disowned returns why the existing entry at path is no longer the
// resource ten recorded in res, or "" if it still is.
func Disowned(ins Inspector, path string, entry Entry, res state.Resource) (string, error) {
	switch res.Type {
	case state.Symlink:
		if !entry.IsSymlink {
			return "no longer a symlink created by ten", nil
		}
		if !pathresolve.EqualPaths(entry.LinkDest, res.Source) {
			return fmt.Sprintf("symlink now points at %s, not %s", entry.LinkDest, res.Source), nil
		}
	case state.Template:
		// Checked before reading: reading a FIFO would block forever.
		if !entry.IsRegular {
			return "no longer a regular file written by ten", nil
		}
		if res.ContentHash == "" {
			return "", nil
		}
		content, err := ins.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("read %s: %w", path, err)
		}
		if state.HashContent(content) != res.ContentHash {
			return "content changed since ten wrote it", nil
		}
	default:
		return fmt.Sprintf("unknown resource type %q in state", res.Type), nil
	}
	return "", nil
}
