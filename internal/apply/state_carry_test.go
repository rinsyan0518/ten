package apply_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/rinsyan0518/ten/internal/apply"
	"github.com/rinsyan0518/ten/internal/plan"
	"github.com/rinsyan0518/ten/internal/state"
)

func TestApplyAndDestroy_KeepInitSettingsAndLastApplied(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "dotfiles", ".gitconfig")
	if err := os.MkdirAll(filepath.Dir(source), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "home", ".gitconfig")
	lastApplied := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	current := state.State{DotfilesRoot: filepath.Join(dir, "dotfiles"), Profile: "work", LastApplied: lastApplied, ManagedResources: map[string]state.Resource{}}

	t.Run("given an apply run, the new state keeps dotfiles_root, profile and last_applied", func(t *testing.T) {
		pl := plan.Plan{Tools: []plan.ToolPlan{{Tool: "git", Links: []plan.LinkStep{{Target: target, Source: source, Action: plan.ActionCreate}}}}}

		_, next, err := apply.Execute(apply.ExecParams{Plan: pl, Current: current, Executor: apply.NewOSExecutor()})
		if err != nil {
			t.Fatalf("Execute: %v", err)
		}
		if next.DotfilesRoot != current.DotfilesRoot || next.Profile != "work" || !next.LastApplied.Equal(lastApplied) {
			t.Fatalf("fields not carried over: %+v", next)
		}
		if next.ManagedResources[target].Source != source {
			t.Fatalf("link not recorded: %+v", next.ManagedResources)
		}
		if len(current.ManagedResources) != 0 {
			t.Fatalf("current state was mutated: %+v", current.ManagedResources)
		}
		current = next
	})

	t.Run("given a destroy run, the remaining state keeps dotfiles_root, profile and last_applied", func(t *testing.T) {
		dp := plan.DestroyPlan{Tools: []plan.DestroyToolPlan{{Tool: "git", Steps: []plan.PruneStep{{Target: target, Resource: current.ManagedResources[target], Action: plan.ActionRemove}}}}}

		_, remaining, err := apply.ExecuteDestroy(apply.DestroyExecParams{Plan: dp, Current: current, Executor: apply.NewOSExecutor()})
		if err != nil {
			t.Fatalf("ExecuteDestroy: %v", err)
		}
		if remaining.DotfilesRoot != current.DotfilesRoot || remaining.Profile != "work" || !remaining.LastApplied.Equal(lastApplied) {
			t.Fatalf("fields not carried over: %+v", remaining)
		}
		if len(remaining.ManagedResources) != 0 {
			t.Fatalf("resource still tracked: %+v", remaining.ManagedResources)
		}
	})
}
