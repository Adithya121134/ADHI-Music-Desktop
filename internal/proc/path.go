package proc

import (
	"os"
	"path/filepath"
	"strings"
)

func ExtendPath() {
	extendPlatformPath()
}

func extendedPath(path string, extra []string) string {
	have := map[string]bool{}
	for _, dir := range filepath.SplitList(path) {
		have[dir] = true
	}
	parts := []string{}
	if path != "" {
		parts = append(parts, path)
	}
	for _, dir := range extra {
		if have[dir] {
			continue
		}
		if info, err := os.Stat(dir); err != nil || !info.IsDir() {
			continue
		}
		have[dir] = true
		parts = append(parts, dir)
	}
	return strings.Join(parts, string(os.PathListSeparator))
}
