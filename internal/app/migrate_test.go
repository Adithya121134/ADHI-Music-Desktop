package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateLegacyUserDataCopiesOnlyMissingFiles(t *testing.T) {
	root := t.TempDir()
	legacy := filepath.Join(root, "Echo Music")
	target := filepath.Join(root, "ADHI Music")
	if err := os.MkdirAll(legacy, 0o755); err != nil {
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
	// Source files must remain intact.
	if _, err := os.Stat(filepath.Join(legacy, "history.json")); err != nil {
		t.Fatalf("legacy history.json was removed: %v", err)
	}
}
