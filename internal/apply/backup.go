package apply

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// moveToBackup moves target under backupDir/<timestamp>/<target path> and
// returns where it went. A path already taken (a second backup of the same
// target within one second) gets a numbered timestamp instead of being
// overwritten.
func moveToBackup(target, backupDir string) (string, error) {
	stamp := time.Now().Format("20060102_150405")
	rel := stripLeadingSlash(target)
	path := filepath.Join(backupDir, stamp, rel)
	for i := 1; ; i++ {
		if _, err := os.Lstat(path); os.IsNotExist(err) {
			break
		} else if err != nil {
			return "", fmt.Errorf("apply: lstat backup %s: %w", path, err)
		}
		path = filepath.Join(backupDir, fmt.Sprintf("%s.%d", stamp, i), rel)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", fmt.Errorf("apply: mkdir backup dir for %s: %w", target, err)
	}
	if err := os.Rename(target, path); err != nil {
		return "", fmt.Errorf("apply: backup %s: %w", target, err)
	}
	return path, nil
}

func stripLeadingSlash(p string) string {
	clean := filepath.Clean(p)
	if len(clean) > 0 && clean[0] == '/' {
		return clean[1:]
	}
	return clean
}
