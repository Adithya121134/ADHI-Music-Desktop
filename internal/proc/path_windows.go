//go:build windows

package proc

import (
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows/registry"
)

func extendPlatformPath() {
	extra := windowsExtraPathDirs()
	if len(extra) == 0 {
		return
	}
	os.Setenv("PATH", extendedPath(os.Getenv("PATH"), extra))
}

func windowsExtraPathDirs() []string {
	var extra []string
	for _, root := range []struct {
		key  registry.Key
		path string
	}{
		{registry.CURRENT_USER, `Environment`},
		{registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Session Manager\Environment`},
	} {
		k, err := registry.OpenKey(root.key, root.path, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		if val, _, err := k.GetStringValue("Path"); err == nil && val != "" {
			for _, dir := range filepath.SplitList(val) {
				if dir = strings.TrimSpace(os.ExpandEnv(dir)); dir != "" {
					extra = append(extra, dir)
				}
			}
		}
		_ = k.Close()
	}

	if localAppData := os.Getenv("LOCALAPPDATA"); localAppData != "" {
		extra = append(extra, filepath.Join(localAppData, "Microsoft", "WinGet", "Links"))
		pkgRoot := filepath.Join(localAppData, "Microsoft", "WinGet", "Packages")
		extra = append(extra, globExistingDirs(
			filepath.Join(pkgRoot, "Gyan.FFmpeg*", "*", "bin"),
			filepath.Join(pkgRoot, "yt-dlp.yt-dlp*"),
		)...)
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		extra = append(extra, filepath.Join(home, "scoop", "shims"))
	}
	extra = append(extra, `C:\ProgramData\chocolatey\bin`)
	return extra
}

func globExistingDirs(patterns ...string) []string {
	var dirs []string
	for _, pattern := range patterns {
		matches, err := filepath.Glob(pattern)
		if err != nil {
			continue
		}
		for _, m := range matches {
			if info, err := os.Stat(m); err == nil && info.IsDir() {
				dirs = append(dirs, m)
			}
		}
	}
	return dirs
}
