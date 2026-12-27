package googleoauth_test

// The sign-in record half of the FileStore contract: the record's frozen
// bytes, its empty-field omission, the legacy bare-state body, the
// missing-versus-corrupt classification, and the idempotent clear.

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
)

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

	assertWrap(t, err, googleoauth.ErrNoSignIn, fs.ErrNotExist, nil)
}

func TestFileStoreRecordCorrupt(t *testing.T) {
	t.Parallel()

	store, path := newStore(t)
	seedFile(t, path+".state", "{not json")

	_, err := store.LoadSignIn(t.Context())

	// A corrupt record also wraps ErrNoSignIn; the cause (a json error, not
	// fs.ErrNotExist) tells it from an absent record.
	assertWrap(t, err, googleoauth.ErrNoSignIn, nil, fs.ErrNotExist)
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
