//go:build !windows

package proc

import (
	"os"
	"path/filepath"
	"runtime"
)

func extendPlatformPath() {
	if runtime.GOOS != "darwin" {
		return
	}
	home, _ := os.UserHomeDir()
	user := os.Getenv("USER")
	extra := []string{
		"/opt/homebrew/bin",
		"/opt/homebrew/sbin",
		"/usr/local/bin",
		"/opt/local/bin",
		"/run/current-system/sw/bin",
		"/nix/var/nix/profiles/default/bin",
	}
	if user != "" {
		extra = append(extra, "/etc/profiles/per-user/"+user+"/bin")
	}
	if home != "" {
		extra = append(extra,
			filepath.Join(home, ".nix-profile/bin"),
			filepath.Join(home, ".local/bin"),
			filepath.Join(home, ".bun/bin"))
	}
	os.Setenv("PATH", extendedPath(os.Getenv("PATH"), extra))
}
