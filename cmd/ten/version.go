package main

import "runtime/debug"

// buildVersion can be set at link time (-ldflags "-X main.buildVersion=...")
// by builds that can't rely on Go's automatic VCS stamping, e.g. Nix, whose
// build sandbox has no .git directory. It is deliberately not named
// main.version: goreleaser injects -X main.version by default, and release
// builds should keep reporting the module version Go stamps from the tag.
var buildVersion string

// version reports a version string for --version.
func version() string {
	bi, ok := debug.ReadBuildInfo()
	return resolveVersion(buildVersion, bi, ok)
}

// resolveVersion picks the version to report, in order of preference:
//
//  1. override, when a build injected one via -ldflags -X.
//  2. The main module version Go stamps automatically: set by
//     `go install .../ten@version`, and by `go build` in a checkout of a
//     tagged commit.
//  3. "(devel)+<revision>" from the VCS revision Go also stamps for a local
//     `go build`, so builds are still traceable to a commit without a
//     separate release/ldflags pipeline.
func resolveVersion(override string, bi *debug.BuildInfo, ok bool) string {
	if override != "" {
		return override
	}
	if !ok || bi == nil {
		return "unknown"
	}
	if bi.Main.Version != "" && bi.Main.Version != "(devel)" {
		return bi.Main.Version
	}

	var revision string
	var dirty bool
	for _, s := range bi.Settings {
		switch s.Key {
		case "vcs.revision":
			revision = s.Value
		case "vcs.modified":
			dirty = s.Value == "true"
		}
	}
	if revision == "" {
		return "(devel)"
	}
	if len(revision) > 12 {
		revision = revision[:12]
	}
	if dirty {
		return "(devel)+" + revision + "-dirty"
	}
	return "(devel)+" + revision
}
