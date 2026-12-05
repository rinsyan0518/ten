package main

import (
	"fmt"
	"path/filepath"

	"github.com/rinsyan0518/ten/internal/pathresolve"
	"github.com/rinsyan0518/ten/internal/state"
)

// statePathFor returns the fixed XDG state location of ten.state.json
// for the given resolved environment.
func statePathFor(env pathresolve.Env) string {
	return filepath.Join(env.XDGStateHome, "ten", "ten.state.json")
}

// backupDirFor returns the root under which apply stores backups of
// files it displaces. It lives next to ten.state.json — whose
// backup_path entries are the only index into it, so the two share a
// lifecycle — and deliberately not in $HOME, which ten manages but
// should never litter with its own artifacts. Backups recorded under an
// older root keep restoring fine: state stores absolute paths.
func backupDirFor(env pathresolve.Env) string {
	return filepath.Join(env.XDGStateHome, "ten", "backup")
}

// loadBootstrap reads ten.state.json from its fixed XDG state location
// and returns it along with the path it was read from (so callers can
// save back to the same place). It errors if dotfiles_root has never
// been set, i.e. `ten init` has not been run.
func loadBootstrap(env pathresolve.Env) (st state.State, statePath string, err error) {
	statePath = statePathFor(env)
	st, err = state.Load(statePath)
	if err != nil {
		return state.State{}, statePath, fmt.Errorf("load state %s: %w", statePath, err)
	}
	if st.DotfilesRoot == "" {
		return state.State{}, statePath, fmt.Errorf("dotfiles_root is not set; run `ten init` inside your dotfiles repository")
	}
	return st, statePath, nil
}
