package plan_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rinsyan0518/ten/internal/config"
	"github.com/rinsyan0518/ten/internal/inspect"
	"github.com/rinsyan0518/ten/internal/pathresolve"
	"github.com/rinsyan0518/ten/internal/plan"
	"github.com/rinsyan0518/ten/internal/state"
)

// fakeInspector is a read-only filesystem double: entries maps a path to
// what Lstat would see, files maps a path to its regular-file content.
// Paths absent from entries simply don't exist.
type fakeInspector struct {
	entries map[string]inspect.Entry
	files   map[string][]byte
}

func (f *fakeInspector) Inspect(path string) (inspect.Entry, error) {
	return f.entries[path], nil
}

func (f *fakeInspector) ReadFile(path string) ([]byte, error) {
	content, ok := f.files[path]
	if !ok {
		return nil, fmt.Errorf("fakeInspector: no file at %s", path)
	}
	return content, nil
}

func testBuildEnv() pathresolve.Env {
	return pathresolve.Env{Home: "/home/taro", XDGConfigHome: "/home/taro/.config"}
}

func TestBuild_OrdersToolsByDependencyWithHooks(t *testing.T) {
	merged := config.Merged{
		DotfilesRoot: "/dotfiles",
		Tools: map[string]config.Tool{
			"git": {Links: map[string]string{"home:.gitconfig": "git/.gitconfig"}, After: "echo git-done"},
			"git-work": {
				DependsOn: []string{"git"},
				Before:    "echo work-start",
				Templates: map[string]string{"home:.gitconfig.local": "git/gitconfig.local.tmpl"},
			},
		},
		Enabled: map[string]bool{"git": true, "git-work": true},
	}
	fx := &fakeInspector{entries: map[string]inspect.Entry{}}

	p, err := plan.Build(plan.BuildParams{Merged: merged, Current: state.State{ManagedResources: map[string]state.Resource{}}, Env: testBuildEnv(), Inspector: fx})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if len(p.Tools) != 2 || p.Tools[0].Tool != "git" || p.Tools[1].Tool != "git-work" {
		t.Fatalf("expected git before git-work, got %+v", p.Tools)
	}
	if p.Tools[0].After != "echo git-done" || p.Tools[1].Before != "echo work-start" {
		t.Fatalf("hooks not carried into the plan: %+v", p.Tools)
	}
	if len(p.Tools[0].Links) != 1 || p.Tools[0].Links[0].Action != plan.ActionCreate {
		t.Fatalf("expected a create link step for git, got %+v", p.Tools[0].Links)
	}
	if len(p.Tools[1].Templates) != 1 || p.Tools[1].Templates[0].Action != plan.ActionCreate {
		t.Fatalf("expected a create template step for git-work, got %+v", p.Tools[1].Templates)
	}
}

func TestBuild_LinkActions(t *testing.T) {
	target := "/home/taro/.gitconfig"
	source := "/dotfiles/git/.gitconfig"
	tests := []struct {
		name  string
		entry inspect.Entry
		want  plan.Action
	}{
		{name: "missing target is created", entry: inspect.Entry{}, want: plan.ActionCreate},
		{name: "correct symlink is a noop", entry: inspect.Entry{Exists: true, IsSymlink: true, LinkDest: source}, want: plan.ActionNoop},
		{name: "symlink differing only in path spelling is a noop", entry: inspect.Entry{Exists: true, IsSymlink: true, LinkDest: "/dotfiles/git/../git/.gitconfig"}, want: plan.ActionNoop},
		{name: "symlink elsewhere is replaced", entry: inspect.Entry{Exists: true, IsSymlink: true, LinkDest: "/elsewhere"}, want: plan.ActionReplace},
		{name: "regular file is replaced", entry: inspect.Entry{Exists: true}, want: plan.ActionReplace},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := config.Merged{
				DotfilesRoot: "/dotfiles",
				Tools:        map[string]config.Tool{"git": {Links: map[string]string{"home:.gitconfig": "git/.gitconfig"}}},
				Enabled:      map[string]bool{"git": true},
			}
			fx := &fakeInspector{entries: map[string]inspect.Entry{target: tt.entry}}

			p, err := plan.Build(plan.BuildParams{Merged: merged, Current: state.State{ManagedResources: map[string]state.Resource{}}, Env: testBuildEnv(), Inspector: fx})
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if len(p.Tools) != 1 || len(p.Tools[0].Links) != 1 {
				t.Fatalf("expected one link step, got %+v", p.Tools)
			}
			if got := p.Tools[0].Links[0].Action; got != tt.want {
				t.Fatalf("action = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuild_MissingLinkSourceIsNotAPlanError(t *testing.T) {
	// A tool's before hook may generate its link source at execution
	// time, so a source missing at plan time must still plan a create;
	// Link itself guards against dangling symlinks during execution.
	merged := config.Merged{
		DotfilesRoot: "/dotfiles",
		Tools:        map[string]config.Tool{"git": {Links: map[string]string{"home:.gitconfig": "git/.gitconfig"}}},
		Enabled:      map[string]bool{"git": true},
	}
	fx := &fakeInspector{entries: map[string]inspect.Entry{}}

	p, err := plan.Build(plan.BuildParams{Merged: merged, Current: state.State{ManagedResources: map[string]state.Resource{}}, Env: testBuildEnv(), Inspector: fx})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(p.Tools) != 1 || len(p.Tools[0].Links) != 1 || p.Tools[0].Links[0].Action != plan.ActionCreate {
		t.Fatalf("expected a create step despite the missing source, got %+v", p.Tools)
	}
}

func TestBuild_TemplateActions(t *testing.T) {
	target := "/home/taro/.gitconfig.local"
	written := []byte("rendered by ten\n")
	managed := state.Resource{Tool: "git", Type: "template", Source: "/dotfiles/git/tmpl", ContentHash: state.HashContent(written)}
	regular := inspect.Entry{Exists: true, IsRegular: true}
	tests := []struct {
		name    string
		entry   inspect.Entry
		content []byte
		prev    *state.Resource
		want    plan.Action
	}{
		{name: "given no file at the target, it creates", entry: inspect.Entry{}, want: plan.ActionCreate},
		{name: "given an unmanaged file, it replaces with a backup", entry: regular, content: written, want: plan.ActionReplace},
		{name: "given ten's unmodified output, it updates in place", entry: regular, content: written, prev: &managed, want: plan.ActionUpdate},
		{name: "given ten's output edited by the user, it replaces with a backup", entry: regular, content: []byte("hand edited\n"), prev: &managed, want: plan.ActionReplace},
		{name: "given a pre-hashing record, it updates in place", entry: regular, content: []byte("anything\n"), prev: &state.Resource{Tool: "git", Type: "template"}, want: plan.ActionUpdate},
		{name: "given a managed target that is now a symlink, it replaces with a backup", entry: inspect.Entry{Exists: true, IsSymlink: true, LinkDest: "/dotfiles/git/x"}, prev: &managed, want: plan.ActionReplace},
		{name: "given an unmanaged symlink, it replaces with a backup", entry: inspect.Entry{Exists: true, IsSymlink: true, LinkDest: "/dotfiles/git/x"}, want: plan.ActionReplace},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := config.Merged{
				DotfilesRoot: "/dotfiles",
				Tools:        map[string]config.Tool{"git": {Templates: map[string]string{"home:.gitconfig.local": "git/tmpl"}}},
				Enabled:      map[string]bool{"git": true},
			}
			current := state.State{ManagedResources: map[string]state.Resource{}}
			if tt.prev != nil {
				current.ManagedResources[target] = *tt.prev
			}
			fx := &fakeInspector{entries: map[string]inspect.Entry{target: tt.entry}, files: map[string][]byte{target: tt.content}}

			p, err := plan.Build(plan.BuildParams{Merged: merged, Current: current, Env: testBuildEnv(), Inspector: fx})
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if len(p.Tools) != 1 || len(p.Tools[0].Templates) != 1 {
				t.Fatalf("expected one template step, got %+v", p.Tools)
			}
			if got := p.Tools[0].Templates[0].Action; got != tt.want {
				t.Fatalf("action = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuild_OnceEligibility(t *testing.T) {
	tracked := state.State{ManagedResources: map[string]state.Resource{
		"/home/taro/.gitconfig": {Tool: "git", Type: "symlink", Source: "/dotfiles/git/.gitconfig"},
	}}
	tests := []struct {
		name    string
		tool    config.Tool
		current state.State
		want    string
	}{
		{
			name:    "untracked target arms once",
			tool:    config.Tool{Links: map[string]string{"home:.gitconfig": "git/.gitconfig"}, Once: "echo first"},
			current: state.State{ManagedResources: map[string]state.Resource{}},
			want:    "echo first",
		},
		{
			name:    "already tracked target does not arm once",
			tool:    config.Tool{Links: map[string]string{"home:.gitconfig": "git/.gitconfig"}, Once: "echo first"},
			current: tracked,
			want:    "",
		},
		{
			name: "once-pending tracked target re-arms once",
			tool: config.Tool{Links: map[string]string{"home:.gitconfig": "git/.gitconfig"}, Once: "echo first"},
			current: state.State{ManagedResources: map[string]state.Resource{
				"/home/taro/.gitconfig": {Tool: "git", Type: "symlink", Source: "/dotfiles/git/.gitconfig", OncePending: true},
			}},
			want: "echo first",
		},
		{
			name:    "hooks-only tool never arms once",
			tool:    config.Tool{Before: "echo b", Once: "echo first", After: "echo a"},
			current: state.State{ManagedResources: map[string]state.Resource{}},
			want:    "",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := config.Merged{
				DotfilesRoot: "/dotfiles",
				Tools:        map[string]config.Tool{"git": tt.tool},
				Enabled:      map[string]bool{"git": true},
			}
			fx := &fakeInspector{entries: map[string]inspect.Entry{}}

			p, err := plan.Build(plan.BuildParams{Merged: merged, Current: tt.current, Env: testBuildEnv(), Inspector: fx})
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if len(p.Tools) != 1 {
				t.Fatalf("expected one tool plan, got %+v", p.Tools)
			}
			if got := p.Tools[0].Once; got != tt.want {
				t.Fatalf("Once = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuild_PruneActions(t *testing.T) {
	target := "/home/taro/.config/old"
	source := "/dotfiles/old/x"
	tests := []struct {
		name       string
		res        state.Resource
		entries    map[string]inspect.Entry
		files      map[string][]byte
		want       plan.Action
		wantReason string
		wantErr    string
	}{
		{
			name:    "owned template with matching content hash is removed",
			res:     state.Resource{Tool: "old", Type: "template", Source: source, ContentHash: state.HashContent([]byte("rendered"))},
			entries: map[string]inspect.Entry{target: {Exists: true, IsRegular: true}},
			files:   map[string][]byte{target: []byte("rendered")},
			want:    plan.ActionRemove,
		},
		{
			name:       "template whose content changed since ten wrote it is skipped",
			res:        state.Resource{Tool: "old", Type: "template", Source: source, ContentHash: state.HashContent([]byte("rendered"))},
			entries:    map[string]inspect.Entry{target: {Exists: true, IsRegular: true}},
			files:      map[string][]byte{target: []byte("edited by the user")},
			want:       plan.ActionSkip,
			wantReason: "content changed",
		},
		{
			name:       "template target replaced by a symlink is skipped",
			res:        state.Resource{Tool: "old", Type: "template", Source: source, ContentHash: state.HashContent([]byte("rendered"))},
			entries:    map[string]inspect.Entry{target: {Exists: true, IsSymlink: true, LinkDest: "/elsewhere"}},
			want:       plan.ActionSkip,
			wantReason: "no longer a regular file",
		},
		{
			name:    "legacy template record without a hash is removed unverified",
			res:     state.Resource{Tool: "old", Type: "template", Source: source},
			entries: map[string]inspect.Entry{target: {Exists: true, IsRegular: true}},
			files:   map[string][]byte{target: []byte("anything")},
			want:    plan.ActionRemove,
		},
		{
			name:       "legacy template record whose target is now a directory is skipped",
			res:        state.Resource{Tool: "old", Type: "template", Source: source},
			entries:    map[string]inspect.Entry{target: {Exists: true}},
			want:       plan.ActionSkip,
			wantReason: "no longer a regular file",
		},
		{
			// A FIFO is neither a symlink nor a directory; reading it would
			// block forever, so it must be skipped before ReadFile. No
			// files entry: the fake errors if ReadFile is reached.
			name:       "hashed template record whose target is now a FIFO is skipped unread",
			res:        state.Resource{Tool: "old", Type: "template", Source: source, ContentHash: state.HashContent([]byte("rendered"))},
			entries:    map[string]inspect.Entry{target: {Exists: true}},
			want:       plan.ActionSkip,
			wantReason: "no longer a regular file",
		},
		{
			name:       "record of an unknown resource type is skipped",
			res:        state.Resource{Tool: "old", Type: "bogus", Source: source},
			entries:    map[string]inspect.Entry{target: {Exists: true}},
			want:       plan.ActionSkip,
			wantReason: "unknown resource type",
		},
		{
			name:    "owned symlink with no backup is removed",
			res:     state.Resource{Tool: "old", Type: "symlink", Source: source},
			entries: map[string]inspect.Entry{target: {Exists: true, IsSymlink: true, LinkDest: source}},
			want:    plan.ActionRemove,
		},
		{
			name:    "owned symlink differing only in path spelling is still owned",
			res:     state.Resource{Tool: "old", Type: "symlink", Source: source},
			entries: map[string]inspect.Entry{target: {Exists: true, IsSymlink: true, LinkDest: "/dotfiles/old/../old/x"}},
			want:    plan.ActionRemove,
		},
		{
			name: "owned symlink with backup is restored",
			res:  state.Resource{Tool: "old", Type: "symlink", Source: source, BackupPath: "/home/taro/.ten_backup/x"},
			entries: map[string]inspect.Entry{
				target:                     {Exists: true, IsSymlink: true, LinkDest: source},
				"/home/taro/.ten_backup/x": {Exists: true},
			},
			want: plan.ActionRestore,
		},
		{
			name:       "symlink replaced by a real file is skipped",
			res:        state.Resource{Tool: "old", Type: "symlink", Source: source},
			entries:    map[string]inspect.Entry{target: {Exists: true}},
			want:       plan.ActionSkip,
			wantReason: "no longer a symlink",
		},
		{
			name:       "symlink now pointing elsewhere is skipped",
			res:        state.Resource{Tool: "old", Type: "symlink", Source: source},
			entries:    map[string]inspect.Entry{target: {Exists: true, IsSymlink: true, LinkDest: "/elsewhere"}},
			want:       plan.ActionSkip,
			wantReason: "points at",
		},
		{
			name:    "missing target with no backup still removes the record",
			res:     state.Resource{Tool: "old", Type: "symlink", Source: source},
			entries: map[string]inspect.Entry{},
			want:    plan.ActionRemove,
		},
		{
			// Backup existence is deliberately checked at execution time
			// (fail-fast with partial progress), not at plan time, so one
			// missing backup can't block the whole run from starting.
			name:    "recorded backup missing on disk still plans a restore",
			res:     state.Resource{Tool: "old", Type: "symlink", Source: source, BackupPath: "/home/taro/.ten_backup/gone"},
			entries: map[string]inspect.Entry{target: {Exists: true, IsSymlink: true, LinkDest: source}},
			want:    plan.ActionRestore,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			merged := config.Merged{
				DotfilesRoot: "/dotfiles",
				Tools:        map[string]config.Tool{},
				Enabled:      map[string]bool{},
			}
			current := state.State{ManagedResources: map[string]state.Resource{target: tt.res}}
			fx := &fakeInspector{entries: tt.entries, files: tt.files}

			p, err := plan.Build(plan.BuildParams{Merged: merged, Current: current, Env: testBuildEnv(), Inspector: fx})
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("expected error mentioning %q, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			if len(p.Prunes) != 1 {
				t.Fatalf("expected one prune step, got %+v", p.Prunes)
			}
			step := p.Prunes[0]
			if step.Action != tt.want {
				t.Fatalf("action = %q, want %q", step.Action, tt.want)
			}
			if tt.wantReason != "" && !strings.Contains(step.SkipReason, tt.wantReason) {
				t.Fatalf("SkipReason = %q, want it to contain %q", step.SkipReason, tt.wantReason)
			}
		})
	}
}

func TestBuild_OmitsToolsWithNothingToDo(t *testing.T) {
	merged := config.Merged{
		DotfilesRoot: "/dotfiles",
		Tools:        map[string]config.Tool{"empty": {}},
		Enabled:      map[string]bool{"empty": true},
	}
	fx := &fakeInspector{entries: map[string]inspect.Entry{}}

	p, err := plan.Build(plan.BuildParams{Merged: merged, Current: state.State{ManagedResources: map[string]state.Resource{}}, Env: testBuildEnv(), Inspector: fx})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if len(p.Tools) != 0 {
		t.Fatalf("expected a tool with no hooks and no resources to be omitted, got %+v", p.Tools)
	}
}

func TestBuild_StepsCarryTheCurrentRecord(t *testing.T) {
	tracked := state.Resource{Tool: "git", Type: "symlink", Source: "/dotfiles/git/.gitconfig", BackupPath: "/b/1/.gitconfig"}
	pending := state.Resource{Tool: "git", Type: "template", Source: "/dotfiles/git/tmpl", OncePending: true}
	stale := state.Resource{Tool: "old", Type: "symlink", Source: "/dotfiles/old", BackupPath: "/b/1/.old"}
	current := state.State{ManagedResources: map[string]state.Resource{
		"/home/taro/.gitconfig":       tracked,
		"/home/taro/.gitconfig.local": pending,
		"/home/taro/.old":             stale,
	}}
	merged := config.Merged{
		DotfilesRoot: "/dotfiles",
		Tools: map[string]config.Tool{"git": {
			Links:     map[string]string{"home:.gitconfig": "git/.gitconfig", "home:.gitignore": "git/.gitignore"},
			Templates: map[string]string{"home:.gitconfig.local": "git/tmpl"},
			Once:      "echo setup",
		}},
		Enabled: map[string]bool{"git": true},
	}

	p, err := plan.Build(plan.BuildParams{Merged: merged, Current: current, Env: testBuildEnv(), Inspector: &fakeInspector{}})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	links, tmpls := p.Tools[0].Links, p.Tools[0].Templates

	t.Run("given a fully tracked target, its step carries the record and does not arm once", func(t *testing.T) {
		if links[0].Prev != tracked || links[0].ArmsOnce {
			t.Fatalf("got %+v", links[0])
		}
	})
	t.Run("given an untracked target, its step arms once", func(t *testing.T) {
		if links[1].Prev != (state.Resource{}) || !links[1].ArmsOnce {
			t.Fatalf("got %+v", links[1])
		}
	})
	t.Run("given a once-pending target, its step carries the record and arms once", func(t *testing.T) {
		if tmpls[0].Prev != pending || !tmpls[0].ArmsOnce {
			t.Fatalf("got %+v", tmpls[0])
		}
	})
	t.Run("given a target no longer desired, its prune step carries the record", func(t *testing.T) {
		if len(p.Prunes) != 1 || p.Prunes[0].Resource != stale {
			t.Fatalf("got %+v", p.Prunes)
		}
	})
}
