package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyUserDataCopiesOnlyMissingFilesAndMarksDone(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "Echo Music")
	target := filepath.Join(root, "ADHI Music")
	if err := os.MkdirAll(filepath.Join(legacy, "Downloads"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "settings.json"), []byte(`{"volume":55}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "history.json"), []byte(`["a"]`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "Downloads", "song.m4a"), []byte("audio"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Pre-existing file in target must not be overwritten.
	if err := os.WriteFile(filepath.Join(target, "settings.json"), []byte(`{"volume":80}`), 0o600); err != nil {
		t.Fatal(err)
	}

	migrateLegacyUserData(target)

	gotSettings, err := os.ReadFile(filepath.Join(target, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotSettings) != `{"volume":80}` {
		t.Fatalf("existing settings.json overwritten: got %q", gotSettings)
	}
	gotHistory, err := os.ReadFile(filepath.Join(target, "history.json"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotHistory) != `["a"]` {
		t.Fatalf("history.json not migrated: got %q", gotHistory)
	}
	gotDownload, err := os.ReadFile(filepath.Join(target, "Downloads", "song.m4a"))
	if err != nil {
		t.Fatal(err)
	}
	if string(gotDownload) != "audio" {
		t.Fatalf("Downloads/song.m4a not migrated: got %q", gotDownload)
	}
	// Marker file created and legacy source files preserved.
	if _, err := os.Stat(filepath.Join(target, migrationMarkerFile)); err != nil {
		t.Fatalf("expected migration marker file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(legacy, "history.json")); err != nil {
		t.Fatalf("legacy history.json was removed: %v", err)
	}
}

func TestMigrateLegacyCacheDirs(t *testing.T) {
	cacheRoot := filepath.Join(t.TempDir(), "ADHI Music")
	legacyAudio := filepath.Join(cacheRoot, "Echo Music Audio Cache")
	if err := os.MkdirAll(legacyAudio, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacyAudio, "vid1.opus"), []byte("opusdata"), 0o600); err != nil {
		t.Fatal(err)
	}

	migrateLegacyCacheDirs(cacheRoot)

	got, err := os.ReadFile(filepath.Join(cacheRoot, "ADHI Music Audio Cache", "vid1.opus"))
	if err != nil || string(got) != "opusdata" {
		t.Fatalf("expected cached audio migrated, err=%v got=%q", err, got)
	}
}
