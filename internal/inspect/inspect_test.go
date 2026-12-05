package inspect_test

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/rinsyan0518/ten/internal/inspect"
	"github.com/rinsyan0518/ten/internal/state"
)

func TestOS_Inspect(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	mustWrite(t, file, "content")
	link := filepath.Join(dir, "link")
	if err := os.Symlink(file, link); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
		want inspect.Entry
	}{
		{"given a regular file, it reports a regular entry", file, inspect.Entry{Exists: true, IsRegular: true}},
		{"given a directory, it reports neither regular nor symlink", dir, inspect.Entry{Exists: true}},
		{"given a symlink, it reports its destination without following it", link, inspect.Entry{Exists: true, IsSymlink: true, LinkDest: file}},
		{"given a missing path, it reports nothing there", filepath.Join(dir, "missing"), inspect.Entry{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := inspect.OS().Inspect(tt.path)
			if err != nil {
				t.Fatalf("Inspect: %v", err)
			}
			if got != tt.want {
				t.Fatalf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestDisowned(t *testing.T) {
	const source = "/dotfiles/git/.gitconfig"
	written := "what ten wrote"
	template := state.Resource{Type: "template", Source: "/dotfiles/tmpl", ContentHash: state.HashContent([]byte(written))}

	tests := []struct {
		name  string
		setup func(t *testing.T, path string)
		res   state.Resource
		owned bool
	}{
		{
			name:  "given ten's symlink, it is owned",
			setup: func(t *testing.T, path string) { mustSymlink(t, source, path) },
			res:   state.Resource{Type: "symlink", Source: source},
			owned: true,
		},
		{
			name:  "given ten's symlink spelled differently, it is owned",
			setup: func(t *testing.T, path string) { mustSymlink(t, "/dotfiles/git/../git/.gitconfig", path) },
			res:   state.Resource{Type: "symlink", Source: source},
			owned: true,
		},
		{
			name:  "given a symlink pointing elsewhere, it is disowned",
			setup: func(t *testing.T, path string) { mustSymlink(t, "/elsewhere", path) },
			res:   state.Resource{Type: "symlink", Source: source},
		},
		{
			name:  "given a regular file where ten's symlink was, it is disowned",
			setup: func(t *testing.T, path string) { mustWrite(t, path, "mine") },
			res:   state.Resource{Type: "symlink", Source: source},
		},
		{
			name:  "given ten's unmodified template output, it is owned",
			setup: func(t *testing.T, path string) { mustWrite(t, path, written) },
			res:   template,
			owned: true,
		},
		{
			name:  "given template output edited by the user, it is disowned",
			setup: func(t *testing.T, path string) { mustWrite(t, path, "edited") },
			res:   template,
		},
		{
			name:  "given a pre-hashing template record over a regular file, it is owned",
			setup: func(t *testing.T, path string) { mustWrite(t, path, "anything") },
			res:   state.Resource{Type: "template", Source: "/dotfiles/tmpl"},
			owned: true,
		},
		{
			name:  "given a directory where template output was, it is disowned",
			setup: func(t *testing.T, path string) { mustMkdir(t, path) },
			res:   state.Resource{Type: "template", Source: "/dotfiles/tmpl"},
		},
		{
			name: "given a FIFO where template output was, it is disowned without blocking",
			setup: func(t *testing.T, path string) {
				if err := syscall.Mkfifo(path, 0o600); err != nil {
					t.Fatal(err)
				}
			},
			res: template,
		},
		{
			name:  "given an unknown resource type, it is disowned",
			setup: func(t *testing.T, path string) { mustMkdir(t, path) },
			res:   state.Resource{Type: "bogus"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "target")
			tt.setup(t, path)
			entry, err := inspect.OS().Inspect(path)
			if err != nil {
				t.Fatalf("Inspect: %v", err)
			}

			reason, err := inspect.Disowned(inspect.OS(), path, entry, tt.res)
			if err != nil {
				t.Fatalf("Disowned: %v", err)
			}
			if owned := reason == ""; owned != tt.owned {
				t.Fatalf("owned = %v (reason %q), want %v", owned, reason, tt.owned)
			}
		})
	}
}

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func mustSymlink(t *testing.T, dest, path string) {
	t.Helper()
	if err := os.Symlink(dest, path); err != nil {
		t.Fatal(err)
	}
}

func mustMkdir(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(path, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
}
