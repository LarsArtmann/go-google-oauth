package googleoauth_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

func TestBeginSignInURLShape(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, "http://localhost")
	store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))
	signin := beginSign(t, client, store, signOpts("http://localhost:8099/oauth/received"))

	record, err := store.LoadSignIn(context.Background())
	if err != nil {
		t.Fatalf("LoadSignIn failed: %v", err)
	}

	checkAuthShape(t, signin, record)
}

func TestBeginSignInLoginHint(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, "http://localhost")
	store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

	opts := signOpts("http://localhost:9000")
	opts.LoginHint = "user@example.com"

	hinted := beginSign(t, client, store, opts)

	if got := authQuery(t, hinted.AuthURL).Get("login_hint"); got != "user@example.com" {
		t.Errorf("login_hint = %q, want the hint asked for", got)
	}

	bare := beginSign(t, client, store, signOpts("http://localhost:9000"))

	if got := authQuery(t, bare.AuthURL).Get("login_hint"); got != "" {
		t.Errorf("login_hint = %q, want none without a hint", got)
	}
}

// checkPasteFlow asserts the paste flow's shape: nothing is asked for
// automatically, the URL carries the file's default redirect and the record
// keeps the frozen empty redirect_uri.
func checkPasteFlow(t *testing.T, signin googleoauth.SignIn, record googleoauth.SignInRecord) {
	t.Helper()

	if signin.CallbackURL != "" {
		t.Errorf("CallbackURL = %q, want empty for the paste flow", signin.CallbackURL)
	}

	if got := authQuery(t, signin.AuthURL).Get("redirect_uri"); got != "http://localhost" {
		t.Errorf("redirect_uri = %q, want the file's first registered URI", got)
	}

	if record.RedirectURI != "" {
		t.Errorf("record redirect_uri = %q, want empty in the frozen format", record.RedirectURI)
	}
}

func TestBeginSignInPasteFlowKeepsDefaultRedirect(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, "http://localhost")
	store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))
	signin := beginSign(t, client, store, signOpts(""))

	record, err := store.LoadSignIn(context.Background())
	if err != nil {
		t.Fatalf("LoadSignIn failed: %v", err)
	}

	checkPasteFlow(t, signin, record)
}

// beginCase pins one BeginSignIn failure expectation; the store is fresh
// per row, and failingStore swaps it for one whose writes fail.
type beginCase struct {
	name         string
	client       googleoauth.Client
	opts         googleoauth.SignInOptions
	failingStore bool
	wantErr      error
	wantCause    error
	wantText     string
}

// beginErrorCases builds the BeginSignIn failure table against fresh
// fixtures: a normal client and one without redirect URIs.
func beginErrorCases(t *testing.T) []beginCase {
	t.Helper()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, "http://localhost")
	bareClient := newSignClient(t, server)

	return []beginCase{
		{name: "zero client", client: googleoauth.Client{}, opts: signOpts(""), wantErr: googleoauth.ErrNoCredentials},
		{name: "no scopes", client: client, opts: googleoauth.SignInOptions{}, wantErr: googleoauth.ErrNoScopes},
		{
			name: "no redirect anywhere", client: bareClient, opts: signOpts(""),
			wantErr: googleoauth.ErrNoRedirectURI, wantText: "register http://localhost",
		},
		{
			name: "record write fails", client: client, opts: signOpts(""), failingStore: true,
			wantErr: googleoauth.ErrStoreWrite, wantCause: errBoom,
		},
	}
}

// runBeginCase asserts one BeginSignIn failure row.
func runBeginCase(t *testing.T, tt beginCase) {
	t.Helper()

	var store googleoauth.Store = googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))
	if tt.failingStore {
		store = failingSignInStore{}
	}

	_, err := tt.client.BeginSignIn(context.Background(), store, tt.opts)
	assertError(t, err, tt.wantErr, tt.wantCause, tt.wantText)
}

func TestBeginSignInErrors(t *testing.T) {
	t.Parallel()

	for _, tt := range beginErrorCases(t) {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			runBeginCase(t, tt)
		})
	}
}

// readRecordFile reads and decodes the sign-in record file at path.
func readRecordFile(t *testing.T, path string) googleoauth.SignInRecord {
	t.Helper()

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read record file: %v", err)
	}

	var record googleoauth.SignInRecord
	if err := json.UnmarshalRead(bytes.NewReader(body), &record); err != nil {
		t.Fatalf("decode record file: %v", err)
	}

	return record
}

func TestBeginSignInWritesRecord(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, "http://localhost")
	tokenPath := filepath.Join(t.TempDir(), "token.json")

	signin := beginSign(t, client, googleoauth.NewFileStore(tokenPath), signOpts(""))
	record := readRecordFile(t, tokenPath+".state")

	if record.State != signin.State || record.Verifier == "" {
		t.Errorf("record = %+v, want state %q and a PKCE verifier", record, signin.State)
	}
}

// matchCase pins one MatchesSignIn expectation: the bare-state record body
// planted ("" plants nothing) and the state asked about.
type matchCase struct {
	name     string
	record   string
	state    string
	nilStore bool
	want     bool
}

// runMatchCase asserts one MatchesSignIn row against a fresh store.
func runMatchCase(t *testing.T, tt matchCase) {
	t.Helper()

	tokenPath := filepath.Join(t.TempDir(), "token.json")

	var target googleoauth.Store = googleoauth.NewFileStore(tokenPath)

	if tt.nilStore {
		target = nil
	}

	if tt.record != "" {
		writeFile(t, tokenPath+".state", tt.record)
	}

	if got := googleoauth.MatchesSignIn(context.Background(), target, tt.state); got != tt.want {
		t.Errorf("MatchesSignIn(%q) = %v, want %v", tt.state, got, tt.want)
	}
}

// matchCases pins the MatchesSignIn table: the bare-state record body
// planted ("" plants nothing) and the state asked about.
func matchCases() []matchCase {
	return []matchCase{
		{name: "matching state", record: "0123456789abcdef", state: "0123456789abcdef", want: true},
		{name: "wrong state", record: "0123456789abcdef", state: "forged", want: false},
		{name: "empty state", record: "0123456789abcdef", state: "", want: false},
		{name: "missing record", state: "whatever", want: false},
		{name: "nil store", record: "0123456789abcdef", state: "0123456789abcdef", nilStore: true, want: false},
	}
}

func TestMatchesSignIn(t *testing.T) {
	t.Parallel()

	for _, tt := range matchCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			runMatchCase(t, tt)
		})
	}
}

// redirectCase pins one ParseRedirect expectation; wantText names an extra
// fragment the error must carry.
