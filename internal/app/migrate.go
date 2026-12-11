package app

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"path/filepath"
	"time"
)

const migrationMarkerFile = ".adhi-migrated-v1.json"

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

type migrationRecord struct {
	CompletedAt int64    `json:"completedAt"`
	Migrated    []string `json:"migrated,omitempty"`
}

// migrateLegacyUserData performs a verified one-time migration of user data
// and downloads from legacy Echo Music directories into ADHI Music's user data
// directory. Existing ADHI files and legacy source files are never overwritten or deleted.
func migrateLegacyUserData(targetDir string) {
	if targetDir == "" {
		return
	}
	marker := filepath.Join(targetDir, migrationMarkerFile)
	if _, err := os.Stat(marker); err == nil {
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

	var migrated []string
	allOK := true
	for _, srcDir := range candidates {
		if srcDir == "" || srcDir == targetDir {
			continue
		}
		if info, err := os.Stat(srcDir); err != nil || !info.IsDir() {
			continue
		}
		copied, ok := migrateFilesFromDir(srcDir, targetDir, legacyUserDataFiles)
		migrated = append(migrated, copied...)
		if !ok {
			allOK = false
		}
		dlSrc := filepath.Join(srcDir, "Downloads")
		if info, err := os.Stat(dlSrc); err == nil && info.IsDir() {
			dlCopied, dlOK := copyDirMissing(dlSrc, filepath.Join(targetDir, "Downloads"))
			migrated = append(migrated, dlCopied...)
			if !dlOK {
				allOK = false
			}
		}
	}

	if allOK {
		_ = os.MkdirAll(targetDir, 0o700)
		data, _ := json.Marshal(migrationRecord{CompletedAt: time.Now().Unix(), Migrated: migrated})
		_ = os.WriteFile(marker, data, 0o600)
	}
}

// migrateLegacyCacheDirs safely migrates legacy Echo Music cache folders into
// their ADHI Music equivalents without overwriting existing ADHI cache entries.
func migrateLegacyCacheDirs(cacheRoot string) {
	if cacheRoot == "" {
		return
	}
	pairs := [][2]string{
		{filepath.Join(cacheRoot, "Echo Music Audio Cache"), filepath.Join(cacheRoot, "ADHI Music Audio Cache")},
		{filepath.Join(cacheRoot, "Echo Music Artwork Cache"), filepath.Join(cacheRoot, "ADHI Music Artwork Cache")},
		{filepath.Join(filepath.Dir(cacheRoot), "Echo Music", "feeds"), filepath.Join(cacheRoot, "feeds")},
	}
	for _, pair := range pairs {
		src, dst := pair[0], pair[1]
		if info, err := os.Stat(src); err != nil || !info.IsDir() {
			continue
		}
		_, _ = copyDirMissing(src, dst)
	}
}

func migrateFilesFromDir(srcDir, dstDir string, files []string) ([]string, bool) {
	var copied []string
	allOK := true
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
		if err := copyFileIfMissing(src, dst, info.Size(), info.Mode().Perm()); err != nil {
			log.Printf("migrating %s: %v", name, err)
			allOK = false
			continue
		}
		copied = append(copied, name)
	}
	return copied, allOK
}

func copyDirMissing(srcDir, dstDir string) ([]string, bool) {
	var copied []string
	allOK := true
	err := filepath.WalkDir(srcDir, func(path string, d os.DirEntry, walkErr error) error {
		if walkErr != nil {
			allOK = false
			return nil
		}
		rel, err := filepath.Rel(srcDir, path)
		if err != nil || rel == "." {
			return nil
		}
		dst := filepath.Join(dstDir, rel)
		if d.IsDir() {
			if err := os.MkdirAll(dst, 0o700); err != nil {
				allOK = false
			}
			return nil
		}
		if _, err := os.Stat(dst); err == nil {
			return nil
		}
		info, err := d.Info()
		if err != nil {
			allOK = false
			return nil
		}
		if err := copyFileIfMissing(path, dst, info.Size(), info.Mode().Perm()); err != nil {
			log.Printf("migrating %s: %v", rel, err)
			allOK = false
			return nil
		}
		copied = append(copied, rel)
		return nil
	})
	if err != nil {
		allOK = false
	}
	return copied, allOK
}

func copyFileIfMissing(src, dst string, expectedSize int64, perm os.FileMode) error {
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
	written, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil || written != expectedSize {
		_ = os.Remove(dst)
		if copyErr != nil {
			return copyErr
		}
		if closeErr != nil {
			return closeErr
		}
		return io.ErrShortWrite
	}
	return nil
}
