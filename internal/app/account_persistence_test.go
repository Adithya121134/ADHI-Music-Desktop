package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"github.com/EchoMusicApp/Echo-Music/internal/secretfile"
	"github.com/EchoMusicApp/Echo-Music/internal/youtube"
)

func TestSessionPersistenceAndOfflineRestore(t *testing.T) {
	dir := t.TempDir()
	store := &secretfile.File{
		Path:     filepath.Join(dir, "cookie.txt"),
		Keychain: secretfile.NoKeychain{},
		Name:     "test-creds",
	}

	// Simulate saving a session and profile metadata.
	a := newTestApp(t)
	a.saver.Path = filepath.Join(dir, "settings.json")
	a.account.creds.store = store
	if err := store.Save(context.Background(), "SAPISID=test_sapisid_value; SID=test_sid"); err != nil {
		t.Fatal(err)
	}
	a.settings.Volume = 65
	a.settings.AccountName = "Adithya"
	a.settings.AccountEmail = "adithya@example.com"
	a.settings.AccountAvatar = "https://example.com/avatar.png"
	a.settings.AccountChannelID = "UC123"
	a.saveSettings()

	// Offline / unreachable server at startup.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "offline", http.StatusServiceUnavailable)
	}))
	srv.Close()

	a2 := newTestApp(t)
	a2.saver.Path = a.saver.Path
	a2.settings = a.settings
	a2.account.creds.store = store
	a2.account.newClient = func(auth *youtube.CookieAuth) *youtube.Client {
		return youtube.NewClient(youtube.Options{BaseURL: srv.URL, CookieAuth: auth})
	}

	a2.restoreAccount()
	if a2.account.session == nil {
		t.Fatal("expected cached session to be hydrated immediately on startup")
	}
	if a2.account.session.details.Name != "Adithya" || a2.account.session.details.Email != "adithya@example.com" {
		t.Fatalf("unexpected cached profile: %+v", a2.account.session.details)
	}

	// Logout clears session, cookie, and profile metadata, while preserving volume.
	a2.signOut()
	if a2.account.session != nil {
		t.Fatal("expected session to be nil after signOut")
	}
	if a2.settings.AccountEmail != "" || a2.settings.AccountName != "" {
		t.Fatalf("expected profile metadata cleared on signOut, got %+v", a2.settings)
	}
	if a2.settings.Volume != 65 {
		t.Fatalf("expected user volume preference preserved after signOut, got %v", a2.settings.Volume)
	}
}
