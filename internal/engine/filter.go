package engine

import (
	"path/filepath"
	"strings"

	"synchronizer/internal/port"
)

type FilterMatcher struct {
	rules           []port.FilterRule
	caseSensitivity string
}

func NewFilterMatcher(rules []port.FilterRule, caseSensitivity string) *FilterMatcher {
	if caseSensitivity == "" {
		caseSensitivity = "sensitive" // Default
	}
	return &FilterMatcher{rules: rules, caseSensitivity: caseSensitivity}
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
	// Normalize path and pattern based on case sensitivity
	matchPath := path
	matchPattern := r.Pattern
	if m.caseSensitivity == "insensitive" {
		matchPath = strings.ToLower(matchPath)
		matchPattern = strings.ToLower(matchPattern)
	}

	switch r.Kind {
	case "dir_anywhere":
		// This applies primarily to folders, but if we are checking a file inside an excluded folder,
		// ShouldDescend usually catches it. However, if checking a file directly (e.g. for ShouldInclude),
		// we still check if any of its parent segments match.
		segments := strings.Split(matchPath, "/")
		for _, seg := range segments {
			if seg == matchPattern {
				return true
			}
		}
		return false
		
	case "glob":
		// Globs generally apply to the basename (e.g. "*.txt")
		// But it might also apply to directories if isDir is true.
		base := filepath.Base(matchPath)
		matched, _ := filepath.Match(matchPattern, base)
		if matched {
			return true
		}
		
		// Also try matching the full relative path in case they used something like "build/*"
		matchedFull, _ := filepath.Match(matchPattern, matchPath)
		if matchedFull {
			return true
		}
		return false
		
	case "anchored_path":
		// Exact match on relative path
		return matchPath == matchPattern
	}
	
	return false
}
