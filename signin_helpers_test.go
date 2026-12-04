package googleoauth_test

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// signScopes are the scopes the sign-in tests ask consent for.
var signScopes = []string{"https://www.googleapis.com/auth/gmail.modify", "https://www.googleapis.com/auth/contacts"}

// wantState matches a minted sign-in state: 32 random bytes, hex encoded.
var wantState = regexp.MustCompile(`^[0-9a-f]{64}$`)

// errBoom is the error the failing stores answer their writes with.
var errBoom = errors.New("the disk is full")

// failingSignInStore is a Store stub whose SaveSignIn fails; the embedded
// interface covers the methods BeginSignIn never reaches on that path.
type failingSignInStore struct {
	googleoauth.Store
}

func (failingSignInStore) SaveSignIn(_ context.Context, _ googleoauth.SignInRecord) error {
	return errBoom
}

// failingGrantStore wraps a real store and fails every grant save, while
// record reads and clears still go through the wrapped store.
type failingGrantStore struct {
	googleoauth.FileStore
}

func (failingGrantStore) SaveGrant(_ context.Context, _ *oauth2.Token) error {
	return errBoom
}

// boundSignin carries a started paste flow sign-in, its bound authorization
// code and the on-disk paths, so completion tests check what was kept or
// consumed.
type boundSignin struct {
	client     googleoauth.Client
	store      googleoauth.FileStore
	signin     googleoauth.SignIn
	issued     googletest.IssuedAuth
	verifier   string
	code       string
	recordPath string
	tokenPath  string
}

// newSignClient loads a client from the fixture credentials file the fake
// Google writes, registered for the given redirect URIs.
func newSignClient(t *testing.T, server *googletest.TokenServer, redirectURIs ...string) googleoauth.Client {
	t.Helper()

	path := server.WriteCredentials(t, redirectURIs...)

	client, err := googleoauth.LoadClient(path)
	if err != nil {
		t.Fatalf("LoadClient(%s) failed: %v", path, err)
	}

	return client
}

// signOpts builds sign-in options for callback with the sign scopes.
func signOpts(callback string) googleoauth.SignInOptions {
	return googleoauth.SignInOptions{Scopes: signScopes, CallbackURL: callback}
}

// beginSign starts a sign-in and fails the test on an error, returning the
// minted sign-in.
func beginSign(
	t *testing.T,
	client googleoauth.Client,
	store googleoauth.Store,
	opts googleoauth.SignInOptions,
) googleoauth.SignIn {
	t.Helper()

	signin, err := client.BeginSignIn(context.Background(), store, opts)
	if err != nil {
		t.Fatalf("BeginSignIn failed: %v", err)
	}

	return signin
}

// authQuery is the parsed query of an authorization URL.
func authQuery(t *testing.T, authURL string) url.Values {
	t.Helper()

	parsed, err := url.Parse(authURL)
	if err != nil {
		t.Fatalf("parse auth URL %s: %v", authURL, err)
	}

	return parsed.Query()
}

// assertError fails the test unless err carries the want sentinel, the want
// cause and, when given, every wantText fragment.
func assertError(t *testing.T, err error, want, wantCause error, texts ...string) {
	t.Helper()

	if want != nil && (err == nil || !errors.Is(err, want)) {
		t.Errorf("error = %v, want errors.Is(%v)", err, want)
	}

	if wantCause != nil && (err == nil || !errors.Is(err, wantCause)) {
		t.Errorf("error = %v, want the cause %v", err, wantCause)
	}

	for _, text := range texts {
		if err == nil || !strings.Contains(err.Error(), text) {
			t.Errorf("error = %v, want it to contain %q", err, text)
		}
	}
}

// assertMissing fails the test when the file at path exists but wantMissing
// is true, or is gone but wantMissing is false.
func assertMissing(t *testing.T, path string, wantMissing bool) {
	t.Helper()

	_, err := os.Stat(path)

	if wantMissing != errors.Is(err, fs.ErrNotExist) {
		t.Errorf("stat %s = %v, want missing = %v", path, err, wantMissing)
	}
}

// writeFile writes body to path, failing the test on an error.
func writeFile(t *testing.T, path, body string) {
	t.Helper()

	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

// beginBoundSignin starts a paste flow sign-in registered for redirectURIs
// against the fake Google, reads back the record BeginSignIn stored and
// binds a single use code to its PKCE challenge.
func beginBoundSignin(t *testing.T, redirectURIs ...string) (*googletest.TokenServer, boundSignin) {
	t.Helper()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, redirectURIs...)

	tokenPath := filepath.Join(t.TempDir(), "token.json")
	store := googleoauth.NewFileStore(tokenPath)
	signin := beginSign(t, client, store, signOpts(""))

	record, err := store.LoadSignIn(context.Background())
	if err != nil {
		t.Fatalf("LoadSignIn failed: %v", err)
	}

	issued, err := googletest.ParseAuthURL(signin.AuthURL)
	if err != nil {
		t.Fatalf("ParseAuthURL failed: %v", err)
	}

	return server, boundSignin{
		client: client, store: store, signin: signin, issued: issued,
		verifier: record.Verifier, code: server.BindCode(issued.Challenge),
		recordPath: tokenPath + ".state", tokenPath: tokenPath,
	}
}

// checkAuthShape asserts the shape of a minted sign-in: the callback is the
// bare loopback origin, the state is fresh hex reused by the record, and the
// authorization URL carries every required parameter, with the PKCE
// challenge computed over the stored verifier.
func checkAuthShape(t *testing.T, signin googleoauth.SignIn, record googleoauth.SignInRecord) {
	t.Helper()

	if signin.CallbackURL != "http://localhost:8099" {
		t.Errorf("CallbackURL = %q, want the bare loopback origin", signin.CallbackURL)
	}

	if !wantState.MatchString(signin.State) || record.State != signin.State {
		t.Errorf("State = %q (record %q), want 64 hex characters, reused by the record", signin.State, record.State)
	}

	sum := sha256.Sum256([]byte(record.Verifier))
	wants := map[string]string{
		"client_id":             "test-client",
		"redirect_uri":          "http://localhost:8099",
		"response_type":         "code",
		"scope":                 strings.Join(signScopes, " "),
		"state":                 signin.State,
		"access_type":           "offline",
		"prompt":                "consent",
		"code_challenge_method": "S256",
		"code_challenge":        base64.RawURLEncoding.EncodeToString(sum[:]),
	}

	for name, want := range wants {
		if got := authQuery(t, signin.AuthURL).Get(name); got != want {
			t.Errorf("query %s = %q, want %q", name, got, want)
		}
	}
}
