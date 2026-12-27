package googleoauth_test

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"golang.org/x/oauth2"
)

// newStore returns a FileStore whose token file lives in a nested directory,
// so directory creation is exercised, together with the token path.
func newStore(t *testing.T) (googleoauth.FileStore, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "google", "token.json")

	return googleoauth.NewFileStore(path), path
}

// seedFile writes content to path, for tests that stage a store by hand.
func seedFile(t *testing.T, path, content string) {
	t.Helper()

	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatalf("create directory %s: %v", filepath.Dir(path), err)
	}

	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// assertPerms checks that path is a file of wantFilePerm inside a directory
// of wantDirPerm.
func assertPerms(t *testing.T, path string, wantFilePerm fs.FileMode, dir string, wantDirPerm fs.FileMode) {
	t.Helper()

	for _, tt := range []struct {
		path string
		want fs.FileMode
	}{{path, wantFilePerm}, {dir, wantDirPerm}} {
		info, err := os.Stat(tt.path)
		if err != nil {
			t.Fatalf("stat %s: %v", tt.path, err)
		}

		if got := info.Mode().Perm(); got != tt.want {
			t.Errorf("%s mode = %o, want %o", tt.path, got, tt.want)
		}
	}
}

// assertWrap checks a store error: err wraps want, keeps cause (when not
// nil), and does not match absent (when not nil).
func assertWrap(t *testing.T, err error, want, cause, absent error) {
	t.Helper()

	if err == nil {
		t.Fatalf("succeeded, want error wrapping %v", want)
	}

	if want != nil && !errors.Is(err, want) {
		t.Errorf("error = %v, want errors.Is(%v)", err, want)
	}

	if cause != nil && !errors.Is(err, cause) {
		t.Errorf("error = %v, want cause errors.Is(%v)", err, cause)
	}

	if absent != nil && errors.Is(err, absent) {
		t.Errorf("error = %v, want it to NOT match errors.Is(%v)", err, absent)
	}
}

func TestFileStoreGrantRoundTrip(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)
	token := &oauth2.Token{
		AccessToken:  "access-1",
		TokenType:    "Bearer",
		RefreshToken: "refresh-1",
		Expiry:       time.Now().Add(time.Hour).Round(0),
	}

	if err := store.SaveGrant(t.Context(), token); err != nil {
		t.Fatalf("SaveGrant failed: %v", err)
	}

	loaded, err := store.LoadGrant(t.Context())
	if err != nil {
		t.Fatalf("LoadGrant failed: %v", err)
	}

	if loaded.AccessToken != token.AccessToken || loaded.TokenType != token.TokenType ||
		loaded.RefreshToken != token.RefreshToken || !loaded.Expiry.Equal(token.Expiry) {
		t.Errorf("LoadGrant = %+v, want %+v", loaded, token)
	}

	want, err := json.Marshal(token)
	if err != nil {
		t.Fatalf("marshal token: %v", err)
	} else if body, err := os.ReadFile(path); err != nil {
		t.Fatalf("read grant file: %v", err)
	} else if !bytes.Equal(body, want) {
		t.Errorf("grant file = %s, want %s", body, want)
	}

	assertPerms(t, path, 0o600, filepath.Dir(path), 0o700)
}

func TestFileStoreLoadGrantMissing(t *testing.T) {
	t.Parallel()

	store, _ := newStore(t)

	_, err := store.LoadGrant(t.Context())

	assertWrap(t, err, googleoauth.ErrNoGrant, fs.ErrNotExist, nil)
}

func TestFileStoreLoadGrantCorrupt(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)
	seedFile(t, path, "this file is not json")

	_, err := store.LoadGrant(t.Context())

	assertWrap(t, err, googleoauth.ErrNoGrant, nil, fs.ErrNotExist)
}

func TestFileStoreSaveGrantNilToken(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)

	err := store.SaveGrant(t.Context(), nil)
	if err == nil {
		t.Fatal("SaveGrant(nil) succeeded, want error")
	}

	if _, statErr := os.Stat(path); !errors.Is(statErr, fs.ErrNotExist) {
		t.Errorf("grant file exists after a failed save: %v", statErr)
	}
}

func TestFileStoreSaveGrantReplacesWithoutPartial(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)

	if err := store.SaveGrant(t.Context(), &oauth2.Token{AccessToken: "one"}); err != nil {
		t.Fatalf("first SaveGrant failed: %v", err)
	}

	if err := store.SaveGrant(t.Context(), &oauth2.Token{AccessToken: "two"}); err != nil {
		t.Fatalf("second SaveGrant failed: %v", err)
	}

	entries, err := os.ReadDir(filepath.Dir(path))
	if err != nil {
		t.Fatalf("read store directory: %v", err)
	}

	if len(entries) != 1 || entries[0].Name() != filepath.Base(path) {
		t.Errorf("store directory holds %d entries, want exactly %s", len(entries), filepath.Base(path))
	}

	loaded, err := store.LoadGrant(t.Context())
	if err != nil {
		t.Fatalf("LoadGrant failed: %v", err)
	}

	if loaded.AccessToken != "two" {
		t.Errorf("loaded grant = %q, want two", loaded.AccessToken)
	}
}
