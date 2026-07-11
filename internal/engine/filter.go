package engine

import (
	"path/filepath"
	"strings"

	"synchronizer/internal/port"
)

type FilterMatcher struct {
	rules []port.FilterRule
}

func NewFilterMatcher(rules []port.FilterRule) *FilterMatcher {
	return &FilterMatcher{rules: rules}
}

// ShouldDescend returns false if the directory matches an exclude rule that applies to directories.
func (m *FilterMatcher) ShouldDescend(relDir string) bool {
	normalizedDir := filepath.ToSlash(relDir)
	
	// A directory is skipped if an exclude rule matches it.
	for _, r := range m.rules {
		//nolint:staticcheck
			if r.Mode == "exclude" {
			if m.matches(normalizedDir, r, true) {
				return false
			}
		}
	}
	return true
}

// ShouldInclude returns true if the file should be included in the sync.
func (m *FilterMatcher) ShouldInclude(relFile string) bool {
	normalizedFile := filepath.ToSlash(relFile)
	
	included := true
	for _, r := range m.rules {
		if m.matches(normalizedFile, r, false) {
			//nolint:staticcheck
			if r.Mode == "exclude" {
				included = false
			} else if r.Mode == "include" {
				included = true
			}
		}
	}
	return included
}

func (m *FilterMatcher) matches(path string, r port.FilterRule, isDir bool) bool {
	switch r.Kind {
	case "dir_anywhere":
		// This applies primarily to folders, but if we are checking a file inside an excluded folder,
		// ShouldDescend usually catches it. However, if checking a file directly (e.g. for ShouldInclude),
		// we still check if any of its parent segments match.
		segments := strings.Split(path, "/")
		for _, seg := range segments {
			if seg == r.Pattern {
				return true
			}
		}
		return false
		
	case "glob":
		// Globs generally apply to the basename (e.g. "*.txt")
		// But it might also apply to directories if isDir is true.
		base := filepath.Base(path)
		matched, _ := filepath.Match(r.Pattern, base)
		if matched {
			return true
		}
		
		// Also try matching the full relative path in case they used something like "build/*"
		matchedFull, _ := filepath.Match(r.Pattern, path)
		if matchedFull {
			return true
		}
		return false
		
	case "anchored_path":
		// Exact match on relative path
		return path == r.Pattern
	}
	
	return false
}
