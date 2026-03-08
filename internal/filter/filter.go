package filter

import (
	"path/filepath"
	"strings"
)

// Filter decides whether a given path should be watched / trigger a rebuild.
type Filter struct {
	ignoredDirs  map[string]struct{}
	ignoredExts  map[string]struct{}
	ignoredNames map[string]struct{}
}

// New returns a Filter with sensible defaults.
func New() *Filter {
	return &Filter{
		ignoredDirs: map[string]struct{}{
			".git":        {},
			"node_modules": {},
			"vendor":      {},
			".idea":       {},
			".vscode":     {},
			"dist":        {},
			"build":       {},
			"bin":         {},
			"__pycache__": {},
			".cache":      {},
			"tmp":         {},
			"temp":        {},
			".tmp":        {},
		},
		ignoredExts: map[string]struct{}{
			".swp":    {},
			".swo":    {},
			".swn":    {},
			".tmp":    {},
			".bak":    {},
			".orig":   {},
			".o":      {},
			".a":      {},
			".so":     {},
			".dylib":  {},
			".exe":    {},
			".log":    {},
			".DS_Store": {},
		},
		ignoredNames: map[string]struct{}{
			".DS_Store": {},
			"Thumbs.db": {},
		},
	}
}

// ShouldWatchDir returns true if the directory should be watched.
func (f *Filter) ShouldWatchDir(path string) bool {
	base := filepath.Base(path)
	if strings.HasPrefix(base, ".") {
		return false
	}
	_, ignored := f.ignoredDirs[base]
	return !ignored
}

// ShouldTrigger returns true if a change to path should trigger a rebuild.
func (f *Filter) ShouldTrigger(path string) bool {
	base := filepath.Base(path)

	if strings.HasPrefix(base, ".") {
		return false
	}
	if strings.HasSuffix(base, "~") {
		return false
	}
	if _, ignored := f.ignoredNames[base]; ignored {
		return false
	}
	ext := strings.ToLower(filepath.Ext(base))
	if _, ignored := f.ignoredExts[ext]; ignored {
		return false
	}
	return true
}
