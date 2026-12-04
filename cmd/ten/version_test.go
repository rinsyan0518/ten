package main

import (
	"runtime/debug"
	"testing"
)

func TestResolveVersion(t *testing.T) {
	const rev = "0123456789abcdef0123456789abcdef01234567"

	tests := []struct {
		name     string
		override string
		bi       *debug.BuildInfo
		ok       bool
		want     string
	}{
		{
			name:     "override wins over module version",
			override: "(devel)+0123456789ab",
			bi:       &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}},
			ok:       true,
			want:     "(devel)+0123456789ab",
		},
		{
			name:     "override used without build info",
			override: "v9.9.9",
			ok:       false,
			want:     "v9.9.9",
		},
		{
			name: "no build info",
			ok:   false,
			want: "unknown",
		},
		{
			name: "module version",
			bi:   &debug.BuildInfo{Main: debug.Module{Version: "v1.2.3"}},
			ok:   true,
			want: "v1.2.3",
		},
		{
			name: "devel with clean revision",
			bi: &debug.BuildInfo{
				Main:     debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: rev}},
			},
			ok:   true,
			want: "(devel)+0123456789ab",
		},
		{
			name: "devel with dirty revision",
			bi: &debug.BuildInfo{
				Main: debug.Module{Version: "(devel)"},
				Settings: []debug.BuildSetting{
					{Key: "vcs.revision", Value: rev},
					{Key: "vcs.modified", Value: "true"},
				},
			},
			ok:   true,
			want: "(devel)+0123456789ab-dirty",
		},
		{
			name: "devel without revision",
			bi:   &debug.BuildInfo{Main: debug.Module{Version: "(devel)"}},
			ok:   true,
			want: "(devel)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resolveVersion(tt.override, tt.bi, tt.ok); got != tt.want {
				t.Fatalf("resolveVersion() = %q, want %q", got, tt.want)
			}
		})
	}
}
