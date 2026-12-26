package googleoauth_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"golang.org/x/oauth2"
)

func TestLoadGrantFileRoundTrip(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "google", "token.json")
	token := &oauth2.Token{
		AccessToken:  "at",
		TokenType:    "Bearer",
		RefreshToken: "rt",
		Expiry:       time.Now().Add(time.Hour).Round(0),
	}

	if err := googleoauth.SaveGrantFile(path, token); err != nil {
		t.Fatalf("SaveGrantFile failed: %v", err)
	}

	loaded, err := googleoauth.LoadGrantFile(path)
	if err != nil {
		t.Fatalf("LoadGrantFile failed: %v", err)
	}

	if loaded.AccessToken != token.AccessToken || loaded.TokenType != token.TokenType ||
		loaded.RefreshToken != token.RefreshToken || !loaded.Expiry.Equal(token.Expiry) {
		t.Errorf("LoadGrantFile = %+v, want %+v", loaded, token)
	}

	assertPerms(t, path, 0o600, filepath.Dir(path), 0o700)
}

func TestLoadGrantFileMissing(t *testing.T) {
	t.Parallel()

	_, err := googleoauth.LoadGrantFile(filepath.Join(t.TempDir(), "absent.json"))

	assertWrap(t, err, googleoauth.ErrNoGrant, fs.ErrNotExist, nil, "")
}

func TestLoadGrantFileCorrupt(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "token.json")
	seedFile(t, path, "this file is not json")

	_, err := googleoauth.LoadGrantFile(path)

	assertWrap(t, err, googleoauth.ErrNoGrant, nil, fs.ErrNotExist, "")
}

func TestSaveGrantFileNilToken(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "token.json")

	err := googleoauth.SaveGrantFile(path, nil)
	if err == nil {
		t.Fatal("SaveGrantFile(nil) succeeded, want error")
	}

	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("grant file exists after a failed save: %v", statErr)
	}
}
