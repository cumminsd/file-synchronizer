package engine_test

import (
	"testing"

	"synchronizer/internal/engine"
	"synchronizer/internal/port"
)

func TestFilterMatcher_ShouldDescend(t *testing.T) {
	rules := []port.FilterRule{
		{
			Mode:    "exclude",
			Kind:    "dir_anywhere",
			Pattern: "node_modules",
		},
		{
			Mode:    "exclude",
			Kind:    "dir_anywhere",
			Pattern: ".git",
		},
	}

	matcher := engine.NewFilterMatcher(rules, "sensitive")

	tests := []struct {
		relDir   string
		expected bool
	}{
		{"src/app", true},
		{"node_modules", false},
		{"src/node_modules", false},
		{"src/node_modules/foo", false},
		{".git", false},
		{"my_node_modules", true}, // Exact segment match required
	}

	for _, tc := range tests {
		result := matcher.ShouldDescend(tc.relDir)
		if result != tc.expected {
			t.Errorf("ShouldDescend(%q) = %v; want %v", tc.relDir, result, tc.expected)
		}
	}
}

func TestFilterMatcher_ShouldInclude(t *testing.T) {
	rules := []port.FilterRule{
		{
			Mode:    "exclude",
			Kind:    "glob",
			Pattern: "*.log",
		},
		{
			Mode:    "exclude",
			Kind:    "anchored_path",
			Pattern: "temp/cache.tmp",
		},
		{
			Mode:    "include", // Include overrides exclude if it's evaluated after
			Kind:    "glob",
			Pattern: "important.log",
		},
	}

	matcher := engine.NewFilterMatcher(rules, "sensitive")

	tests := []struct {
		relFile  string
		expected bool
	}{
		{"app.go", true},
		{"debug.log", false},
		{"logs/error.log", false},
		{"important.log", true},
		{"temp/cache.tmp", false},
		{"temp/other.tmp", true},
	}

	for _, tc := range tests {
		result := matcher.ShouldInclude(tc.relFile)
		if result != tc.expected {
			t.Errorf("ShouldInclude(%q) = %v; want %v", tc.relFile, result, tc.expected)
		}
	}
}
