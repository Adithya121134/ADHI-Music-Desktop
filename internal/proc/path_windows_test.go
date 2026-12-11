//go:build windows

package proc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWindowsWinGetToolDiscovery(t *testing.T) {
	local := t.TempDir()
	ffDir := filepath.Join(local, "Microsoft", "WinGet", "Packages", "Gyan.FFmpeg_test", "ffmpeg-9.1-full_build", "bin")
	ytDir := filepath.Join(local, "Microsoft", "WinGet", "Packages", "yt-dlp.yt-dlp_test")
	if err := os.MkdirAll(ffDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(ytDir, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("LOCALAPPDATA", local)

	dirs := windowsExtraPathDirs()
	joined := strings.Join(dirs, ";")
	if !strings.Contains(joined, ffDir) {
		t.Fatalf("expected WinGet FFmpeg dir %q in %v", ffDir, dirs)
	}
	if !strings.Contains(joined, ytDir) {
		t.Fatalf("expected WinGet yt-dlp dir %q in %v", ytDir, dirs)
	}
}
