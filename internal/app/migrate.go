package app

import (
	"io"
	"log"
	"os"
	"path/filepath"
)

var legacyUserDataFiles = []string{
	"settings.json",
	"colors.json",
	"cookie.txt",
	"history.json",
	"playback.json",
	"lastfm-session.txt",
	"lastfm-pending.json",
	"lastfm-app.json",
	"credits.json",
	"echo_connect_playlists.json",
}

// migrateLegacyUserData safely copies user configuration and state files from
// prior Echo Music directories into the ADHI Music user data directory when
// destination files do not yet exist. Source files are never deleted or modified.
func migrateLegacyUserData(targetDir string) {
	if targetDir == "" {
		return
	}
	parent := filepath.Dir(targetDir)
	candidates := []string{
		filepath.Join(parent, "Echo Music"),
		filepath.Join(parent, "echo.music.iad1tya"),
		filepath.Join(parent, "echomusic"),
	}
	if cfgDir, err := os.UserConfigDir(); err == nil && cfgDir != "" {
		candidates = append(candidates,
			filepath.Join(cfgDir, "Echo Music"),
			filepath.Join(cfgDir, "echo.music.iad1tya"),
		)
	}
	for _, srcDir := range candidates {
		if srcDir == "" || srcDir == targetDir {
			continue
		}
		if info, err := os.Stat(srcDir); err != nil || !info.IsDir() {
			continue
		}
		migrateFilesFromDir(srcDir, targetDir, legacyUserDataFiles)
	}
}

func migrateFilesFromDir(srcDir, dstDir string, files []string) {
	for _, name := range files {
		dst := filepath.Join(dstDir, name)
		if _, err := os.Stat(dst); err == nil {
			continue
		}
		src := filepath.Join(srcDir, name)
		info, err := os.Stat(src)
		if err != nil || info.IsDir() {
			continue
		}
		if err := copyFileIfMissing(src, dst, info.Mode().Perm()); err != nil {
			log.Printf("migrating %s: %v", name, err)
		}
	}
}

func copyFileIfMissing(src, dst string, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(dst), 0o700); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.OpenFile(dst, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		if os.IsExist(err) {
			return nil
		}
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		_ = os.Remove(dst)
		return err
	}
	return out.Close()
}
