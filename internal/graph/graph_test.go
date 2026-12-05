package graph_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/rinsyan0518/ten/internal/config"
	"github.com/rinsyan0518/ten/internal/graph"
)

func disabled() *bool {
	f := false
	return &f
}

func TestSort(t *testing.T) {
	t.Run("given a dependency, it orders the dependency first", func(t *testing.T) {
		merged := config.Merged{Tools: map[string]config.Tool{
			"git":      {},
			"git-work": {DependsOn: []string{"git"}},
			"nvim":     {},
		}}

		order, err := graph.Sort(merged)
		if err != nil {
			t.Fatalf("Sort: %v", err)
		}
		if len(order) != 3 || slices.Index(order, "git") > slices.Index(order, "git-work") {
			t.Fatalf("want git before git-work, got %v", order)
		}
	})

	t.Run("given a disabled tool, it leaves it out", func(t *testing.T) {
		merged := config.Merged{Tools: map[string]config.Tool{"git": {}, "nvim": {Enabled: disabled()}}}

		order, err := graph.Sort(merged)
		if err != nil {
			t.Fatalf("Sort: %v", err)
		}
		if !slices.Equal(order, []string{"git"}) {
			t.Fatalf("want [git], got %v", order)
		}
	})

	failures := []struct {
		name  string
		tools map[string]config.Tool
		want  string
	}{
		{
			name:  "given a dependency on a disabled tool, it fails",
			tools: map[string]config.Tool{"git": {Enabled: disabled()}, "nvim": {DependsOn: []string{"git"}}},
			want:  "not enabled",
		},
		{
			name:  "given a dependency on an undefined tool, it fails",
			tools: map[string]config.Tool{"nvim": {DependsOn: []string{"ghost"}}},
			want:  "not defined",
		},
		{
			name:  "given a cycle, it fails",
			tools: map[string]config.Tool{"a": {DependsOn: []string{"b"}}, "b": {DependsOn: []string{"a"}}},
			want:  "cycle",
		},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := graph.Sort(config.Merged{Tools: tt.tools}); err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("want error containing %q, got %v", tt.want, err)
			}
		})
	}
}
