package apply_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/rinsyan0518/ten/internal/apply"
	"github.com/rinsyan0518/ten/internal/config"
	"github.com/rinsyan0518/ten/internal/inspect"
	"github.com/rinsyan0518/ten/internal/pathresolve"
	"github.com/rinsyan0518/ten/internal/plan"
	"github.com/rinsyan0518/ten/internal/state"
)

// run plans and executes one apply against the real filesystem.
func run(t *testing.T, merged config.Merged, env pathresolve.Env, current state.State) (plan.Plan, state.State, error) {
	t.Helper()
	pl, err := plan.Build(plan.BuildParams{Merged: merged, Current: current, Env: env, Inspector: inspect.OS()})
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	_, next, err := apply.Execute(apply.ExecParams{
		Plan: pl, Current: current, BackupDir: filepath.Join(env.Home, "backup"), HookDir: merged.DotfilesRoot, Executor: apply.NewOSExecutor(),
	})
	return pl, next, err
}

func TestApply_OnceHookAcrossRuns(t *testing.T) {
	dir := t.TempDir()
	root := filepath.Join(dir, "dotfiles")
	env := pathresolve.Env{Home: filepath.Join(dir, "home"), XDGConfigHome: filepath.Join(dir, "home", ".config")}
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(name), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	tool := func(links map[string]string, once string) config.Merged {
		return config.Merged{DotfilesRoot: root, Tools: map[string]config.Tool{"git": {Links: links, Once: once}}}
	}
	a, b := filepath.Join(env.Home, ".a"), filepath.Join(env.Home, ".b")

	// Given .a is already applied and fully tracked
	_, current, err := run(t, tool(map[string]string{"home:.a": "a"}, ""), env, state.State{})
	if err != nil {
		t.Fatalf("initial apply: %v", err)
	}

	t.Run("given a new target and a failing once, only the new target is left pending", func(t *testing.T) {
		_, next, err := run(t, tool(map[string]string{"home:.a": "a", "home:.b": "b"}, "exit 1"), env, current)
		if err == nil {
			t.Fatal("expected the once failure to propagate")
		}
		if next.ManagedResources[a].OncePending || !next.ManagedResources[b].OncePending {
			t.Fatalf("want only .b pending, got %+v", next.ManagedResources)
		}
		current = next
	})

	t.Run("given a pending target, the next run fires once again and clears it", func(t *testing.T) {
		pl, next, err := run(t, tool(map[string]string{"home:.a": "a", "home:.b": "b"}, "true"), env, current)
		if err != nil {
			t.Fatalf("apply: %v", err)
		}
		if len(pl.Tools) != 1 || pl.Tools[0].Once != "true" {
			t.Fatalf("expected once armed, got %+v", pl.Tools)
		}
		for target, res := range next.ManagedResources {
			if res.OncePending {
				t.Fatalf("%s still pending", target)
			}
		}
		current = next
	})

	t.Run("given every target tracked, once is not armed", func(t *testing.T) {
		pl, _, err := run(t, tool(map[string]string{"home:.a": "a", "home:.b": "b"}, "true"), env, current)
		if err != nil {
			t.Fatalf("apply: %v", err)
		}
		if len(pl.Tools) != 1 || pl.Tools[0].Once != "" {
			t.Fatalf("expected once not armed, got %+v", pl.Tools)
		}
	})
}
