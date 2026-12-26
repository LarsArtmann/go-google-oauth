package googleoauth_test

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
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

	for _, tt := range []struct{ path string; want fs.FileMode }{{path, wantFilePerm}, {dir, wantDirPerm}} {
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
// nil), does not match absent (when not nil), and its message contains text
// (when not empty).
func assertWrap(t *testing.T, err error, want, cause, absent error, text string) {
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

	if text != "" && !strings.Contains(err.Error(), text) {
		t.Errorf("error = %q, want it to contain %q", err, text)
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

	assertWrap(t, err, googleoauth.ErrNoGrant, fs.ErrNotExist, nil, "")
}

func TestFileStoreLoadGrantCorrupt(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)
	seedFile(t, path, "this file is not json")

	_, err := store.LoadGrant(t.Context())

	assertWrap(t, err, googleoauth.ErrNoGrant, nil, fs.ErrNotExist, "")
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

func TestFileStoreRecordBytesAreFrozen(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)

	record := googleoauth.SignInRecord{State: "s", Verifier: "v", RedirectURI: "r"}
	if err := store.SaveSignIn(t.Context(), record); err != nil {
		t.Fatalf("SaveSignIn failed: %v", err)
	}

	const wantBody = `{"state":"s","verifier":"v","redirect_uri":"r"}`

	if body, err := os.ReadFile(path + ".state"); err != nil {
		t.Fatalf("read record file: %v", err)
	} else if string(body) != wantBody {
		t.Errorf("record file = %s, want %s", body, wantBody)
	}

	assertPerms(t, path+".state", 0o600, filepath.Dir(path+".state"), 0o700)
}

func TestFileStoreRecordOmitsEmptyFields(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)

	if err := store.SaveSignIn(t.Context(), googleoauth.SignInRecord{State: "abc"}); err != nil {
		t.Fatalf("SaveSignIn failed: %v", err)
	}

	const wantBody = `{"state":"abc"}`

	if body, err := os.ReadFile(path + ".state"); err != nil {
		t.Fatalf("read record file: %v", err)
	} else if string(body) != wantBody {
		t.Errorf("record file = %s, want %s", body, wantBody)
	}
}

func TestFileStoreLegacyBareStateRecord(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)
	seedFile(t, path+".state", "abc123")

	record, err := store.LoadSignIn(t.Context())
	if err != nil {
		t.Fatalf("LoadSignIn failed: %v", err)
	}

	want := googleoauth.SignInRecord{State: "abc123"}
	if record != want {
		t.Errorf("LoadSignIn = %+v, want %+v", record, want)
	}
}

func TestFileStoreRecordMissing(t *testing.T) {
	t.Parallel()

	store, _ := newStore(t)

	_, err := store.LoadSignIn(t.Context())

	assertWrap(t, err, googleoauth.ErrNoSignIn, fs.ErrNotExist, nil, "")
}

func TestFileStoreRecordCorrupt(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)
	seedFile(t, path+".state", "{not json")

	_, err := store.LoadSignIn(t.Context())

	// A corrupt record also wraps ErrNoSignIn; the cause (a json error, not
	// fs.ErrNotExist) tells it from an absent record.
	assertWrap(t, err, googleoauth.ErrNoSignIn, nil, fs.ErrNotExist, "decode sign-in record")
}

func TestFileStoreClearSignInIdempotent(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)

	if err := store.ClearSignIn(t.Context()); err != nil {
		t.Fatalf("clearing a missing record failed: %v", err)
	}

	if err := store.SaveSignIn(t.Context(), googleoauth.SignInRecord{State: "s"}); err != nil {
		t.Fatalf("SaveSignIn failed: %v", err)
	}

	if err := store.ClearSignIn(t.Context()); err != nil {
		t.Fatalf("clearing a stored record failed: %v", err)
	}

	if _, err := os.Stat(path + ".state"); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("record still present after clearing: %v", err)
	}

	if err := store.ClearSignIn(t.Context()); err != nil {
		t.Fatalf("second clearing failed: %v", err)
	}
}

func TestSignInRecordPath(t *testing.T) {
	t.Parallel()

	if got, want := googleoauth.SignInRecordPath("tokens/google.json"), "tokens/google.json.state"; got != want {
		t.Errorf("SignInRecordPath(\"tokens/google.json\") = %q, want %q", got, want)
	}

	if got, want := googleoauth.SignInRecordPath(""), ".state"; got != want {
		t.Errorf("SignInRecordPath(\"\") = %q, want %q", got, want)
	}
}
