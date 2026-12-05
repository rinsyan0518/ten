package apply_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rinsyan0518/ten/internal/apply"
)

func TestRenderTemplate_BackupsOfTheSameTargetNeverOverwriteEachOther(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "tmpl")
	target := filepath.Join(dir, "home", ".gitconfig.local")
	backupDir := filepath.Join(dir, "backup")
	if err := os.WriteFile(source, []byte("rendered\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		t.Fatal(err)
	}

	// Given two backups of the same target taken back to back
	var backups []string
	for _, content := range []string{"first\n", "second\n"} {
		if err := os.WriteFile(target, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		result, err := apply.RenderTemplate(target, source, nil, apply.SystemInfo{}, backupDir, apply.Foreign)
		if err != nil {
			t.Fatalf("RenderTemplate: %v", err)
		}
		backups = append(backups, result.BackupPath)
	}

	// Then each backup keeps its own content
	for i, want := range []string{"first\n", "second\n"} {
		if got, err := os.ReadFile(backups[i]); err != nil || string(got) != want {
			t.Fatalf("backup %d at %s = %q, %v; want %q", i, backups[i], got, err, want)
		}
	}
}
