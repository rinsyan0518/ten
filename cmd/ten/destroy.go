package main

import (
	"fmt"
	"os"

	"github.com/rinsyan0518/ten/internal/apply"
	"github.com/rinsyan0518/ten/internal/inspect"
	"github.com/rinsyan0518/ten/internal/pathresolve"
	"github.com/rinsyan0518/ten/internal/plan"
	"github.com/rinsyan0518/ten/internal/state"
	"github.com/spf13/cobra"
)

func newDestroyCmd() *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "destroy",
		Args:  cobra.NoArgs,
		Short: "Remove all resources ten currently manages",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runDestroy(cmd, dryRun)
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print the plan without changing anything")
	return cmd
}

func runDestroy(cmd *cobra.Command, dryRun bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("destroy: resolve home dir: %w", err)
	}

	env := pathresolve.FromOS(home)
	st, statePath, err := loadBootstrap(env)
	if err != nil {
		return fmt.Errorf("destroy: %w", err)
	}

	dp, err := plan.BuildDestroy(st, inspect.OS())
	if err != nil {
		return fmt.Errorf("destroy: %w", err)
	}

	// --dry-run stops at the plan; see runApply.
	if dryRun {
		_, _ = fmt.Fprint(cmd.OutOrStdout(), formatDestroyDryRun(dp))
		return nil
	}

	result, remaining, runErr := apply.ExecuteDestroy(apply.DestroyExecParams{
		Plan:      dp,
		Current:   st,
		BackupDir: backupDirFor(env),
		Out:       cmd.OutOrStdout(),
		Executor:  apply.NewOSExecutor(),
	})
	_, _ = fmt.Fprint(cmd.OutOrStdout(), formatDestroyPlan(result))

	// apply.ExecuteDestroy's returned state carries LastApplied over from
	// Current but not the bootstrap fields (it doesn't know about
	// them) — restore them explicitly before saving, same reasoning
	// as runApply.
	remaining.DotfilesRoot = st.DotfilesRoot
	remaining.Profile = st.Profile
	if saveErr := state.Save(statePath, remaining); saveErr != nil {
		if runErr != nil {
			return fmt.Errorf("%w (also failed to save partial state: %v)", runErr, saveErr)
		}
		return fmt.Errorf("destroy: save state: %w", saveErr)
	}
	return runErr
}
