package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/rinsyan0518/ten/internal/inspect"
	"github.com/rinsyan0518/ten/internal/state"
)

// UnlinkRequest is one managed resource to take back out of ten's
// control, with the state record that identifies it.
type UnlinkRequest struct {
	Target   string
	Resource state.Resource
	// BackupRoot bounds the empty-directory cleanup after a restore;
	// empty disables it.
	BackupRoot string
}

// UnlinkResult describes the outcome of removing or restoring a single
// managed resource.
type UnlinkResult struct {
	Target   string
	Restored bool
	// Skipped is set when the target is no longer the resource ten
	// recorded (e.g. the user replaced ten's symlink with a real file);
	// nothing is touched and SkipReason explains why.
	Skipped    bool
	SkipReason string
}

// Unlink restores the recorded backup over req.Target, or deletes it when
// there is none. A target that is no longer ten's resource is left alone
// (Skipped).
func Unlink(req UnlinkRequest) (UnlinkResult, error) {
	ins := inspect.OS()
	entry, err := ins.Inspect(req.Target)
	if err != nil {
		return UnlinkResult{}, fmt.Errorf("apply: %w", err)
	}
	if entry.Exists {
		reason, err := inspect.Disowned(ins, req.Target, entry, req.Resource)
		if err != nil {
			// Unverifiable means not provably ten's: leave it alone.
			reason = fmt.Sprintf("could not verify it is ten's (%v)", err)
		}
		if reason != "" {
			return UnlinkResult{Target: req.Target, Skipped: true, SkipReason: reason}, nil
		}
	}
	exists := entry.Exists

	if backupPath := req.Resource.BackupPath; backupPath != "" {
		// Verify the backup before removing the target it would replace.
		if _, statErr := os.Lstat(backupPath); statErr != nil {
			return UnlinkResult{}, fmt.Errorf("apply: restore backup %s -> %s: %w", backupPath, req.Target, statErr)
		}
		// os.Rename can't replace a non-empty directory or swap file/dir.
		if exists {
			if err := os.RemoveAll(req.Target); err != nil {
				return UnlinkResult{}, fmt.Errorf("apply: remove %s before restore: %w", req.Target, err)
			}
		}
		if err := os.MkdirAll(filepath.Dir(req.Target), 0o755); err != nil {
			return UnlinkResult{}, fmt.Errorf("apply: mkdir for restore %s: %w", req.Target, err)
		}
		if err := os.Rename(backupPath, req.Target); err != nil {
			return UnlinkResult{}, fmt.Errorf("apply: restore backup %s -> %s: %w", backupPath, req.Target, err)
		}
		// Best effort: sweep backup dirs the restore left empty.
		if req.BackupRoot != "" {
			pruneEmptyDirs(filepath.Dir(backupPath), req.BackupRoot)
		}
		return UnlinkResult{Target: req.Target, Restored: true}, nil
	}

	if err := os.RemoveAll(req.Target); err != nil {
		return UnlinkResult{}, fmt.Errorf("apply: remove %s: %w", req.Target, err)
	}
	return UnlinkResult{Target: req.Target}, nil
}

// pruneEmptyDirs removes dir and then each parent in turn, stopping at
// the first directory that isn't empty (os.Remove refuses non-empty
// directories) and never climbing past root. root itself is removed too
// when it ends up empty.
func pruneEmptyDirs(dir, root string) {
	root = filepath.Clean(root)
	for dir = filepath.Clean(dir); ; dir = filepath.Dir(dir) {
		rel, err := filepath.Rel(root, dir)
		if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			return // outside root — never touch anything up here
		}
		if err := os.Remove(dir); err != nil {
			return // not empty (or already gone with a non-empty parent)
		}
		if dir == root {
			return
		}
	}
}
