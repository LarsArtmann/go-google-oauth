package googleoauth_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// errWriteFailed is the error the print test's failing writer answers.
var errWriteFailed = errors.New("the printer is out of paper")

// loopbackOut is the flow's output: a bytes.Buffer behind a mutex, so the flow goroutine may write while the test polls it.
type loopbackOut struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (o *loopbackOut) Write(p []byte) (int, error) {
	o.mu.Lock()
	defer o.mu.Unlock()

	return o.buf.Write(p)
}

func (o *loopbackOut) String() string {
	o.mu.Lock()
	defer o.mu.Unlock()

	return o.buf.String()
}

// failingWriter fails every write, so the flow's URL printing fails.
type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errWriteFailed
}

// startLoopback starts the flow in a goroutine against a fresh fake Google and client, returning
// the server, the store with its token path, and the channel the flow's error arrives on.
func startLoopback(t *testing.T, opts googleoauth.SignInOptions, out io.Writer,
) (*googletest.TokenServer, googleoauth.FileStore, string, <-chan error) {
	t.Helper()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server)

	store, tokenPath := newStore(t)
	errc := make(chan error, 1)

	go func() { errc <- client.RunLoopbackSignIn(t.Context(), store, opts, out) }()

	return server, store, tokenPath, errc
}

// awaitAuthURL polls the flow's output until the sign-in URL is printed.
func awaitAuthURL(t *testing.T, out *loopbackOut) (string, googletest.IssuedAuth) {
	t.Helper()

	header := "Open this URL in a browser and grant access:\n\n"
	deadline := time.Now().Add(10 * time.Second)

	for time.Now().Before(deadline) && !strings.Contains(out.String(), header) {
		time.Sleep(10 * time.Millisecond)
	}

	_, rest, found := strings.Cut(out.String(), header)
	if !found {
		t.Fatalf("no sign-in URL printed within 10s: %q", out.String())
	}

	authURL, _, _ := strings.Cut(rest, "\n")

	issued, err := googletest.ParseAuthURL(authURL)
	if err != nil {
		t.Fatalf("ParseAuthURL failed: %v", err)
	}

	return authURL, issued
}

// browserGet follows the redirect address as the browser would.
func browserGet(t *testing.T, redirectURL string) (int, string) {
	t.Helper()

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, redirectURL, nil)
	if err != nil {
		t.Fatalf("build request %s: %v", redirectURL, err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", redirectURL, err)
	}

	defer func() { _ = response.Body.Close() }()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read the answer from %s: %v", redirectURL, err)
	}

	return response.StatusCode, string(body)
}

func TestRunLoopbackSignInFullDance(t *testing.T) {
	t.Parallel()

	out := &loopbackOut{}
	server, store, tokenPath, errc := startLoopback(t, signOpts(""), out)

	authURL, issued := awaitAuthURL(t, out)
	redirect, err := url.Parse(issued.RedirectURI)

	if err != nil || redirect.Scheme != "http" || redirect.Hostname() != "127.0.0.1" ||
		redirect.Port() == "" || redirect.Path != "" {
		t.Errorf("redirect URI %s, want the bare http://127.0.0.1:<port> origin", issued.RedirectURI)
	}

	if issued.Challenge == "" || authQuery(t, authURL).Get("code_challenge_method") != "S256" {
		t.Errorf("authorization URL carries challenge %q, want a challenge with method S256", issued.Challenge)
	}

	code := server.BindCode(issued.Challenge)

	status, page := browserGet(t, googletest.RedirectURL(issued, code))
	if status != http.StatusOK || !strings.Contains(page, "Granted") {
		t.Errorf("browser answer = %d %q, want 200 with the granted page", status, page)
	}

	if err := <-errc; err != nil {
		t.Fatalf("RunLoopbackSignIn failed: %v", err)
	}

	token, err := store.LoadGrant(t.Context())
	if err != nil {
		t.Fatalf("LoadGrant failed: %v", err)
	}

	if token.RefreshToken != "refresh-1" {
		t.Errorf("stored refresh token = %q, want the fake's first", token.RefreshToken)
	}

	exchange := server.Exchanges()[0]
	sum := sha256.Sum256([]byte(exchange.Verifier))
	challenge := base64.RawURLEncoding.EncodeToString(sum[:])

	if challenge != issued.Challenge || exchange.RedirectURI != issued.RedirectURI {
		t.Errorf("exchange verifier %s redirect %s, want challenge %s and %s",
			challenge, exchange.RedirectURI, issued.Challenge, issued.RedirectURI)
	}

	assertMissing(t, tokenPath+".state", true)
}

func TestRunLoopbackSignInStateMismatchAnswers403(t *testing.T) {
	t.Parallel()

	out := &loopbackOut{}
	server, _, tokenPath, errc := startLoopback(t, signOpts(""), out)

	_, issued := awaitAuthURL(t, out)
	code := server.BindCode(issued.Challenge)

	status, _ := browserGet(t, issued.RedirectURI+"/?code="+code+"&state=not-the-minted-state")

	if status != http.StatusForbidden {
		t.Errorf("forged redirect answer = %d, want 403", status)
	}

	select {
	case err := <-errc:
		t.Fatalf("flow returned on a forged redirect: %v", err)
	case <-time.After(200 * time.Millisecond):
	}

	status, page := browserGet(t, googletest.RedirectURL(issued, code))
	if status != http.StatusOK || !strings.Contains(page, "Granted") {
		t.Errorf("right redirect answer = %d %q, want 200 with the granted page", status, page)
	}

	if err := <-errc; err != nil {
		t.Fatalf("RunLoopbackSignIn failed: %v", err)
	}

	assertMissing(t, tokenPath+".state", true)
}

func TestRunLoopbackSignInDeclined(t *testing.T) {
	t.Parallel()

	out := &loopbackOut{}
	_, _, tokenPath, errc := startLoopback(t, signOpts(""), out)

	_, issued := awaitAuthURL(t, out)
	status, page := browserGet(t, googletest.RedirectURL(issued, ""))

	if status != http.StatusOK || !strings.Contains(page, "not granted") {
		t.Errorf("declined answer = %d %q, want 200 with the not granted page", status, page)
	}

	assertError(t, <-errc, googleoauth.ErrRedirectNoCode, nil, "the sign-in was declined")
	assertMissing(t, tokenPath+".state", true)
	assertMissing(t, tokenPath, true)
}

func TestRunLoopbackSignInTimeout(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t))
	store, tokenPath := newStore(t)
	out := &loopbackOut{}
	ctx, cancel := context.WithCancel(t.Context())

	defer cancel()

	errc := make(chan error, 1)
	go func() { errc <- client.RunLoopbackSignIn(ctx, store, signOpts(""), out) }()

	awaitAuthURL(t, out)
	cancel()

	assertError(t, <-errc, googleoauth.ErrLoopback, context.Canceled, "wait for the sign-in redirect")
	assertMissing(t, tokenPath+".state", true)
}

func TestRunLoopbackSignInPrintFailure(t *testing.T) {
	t.Parallel()

	writer := &failingWriter{}
	_, _, tokenPath, errc := startLoopback(t, signOpts(""), writer)

	assertError(t, <-errc, googleoauth.ErrLoopback, errWriteFailed, "print sign-in URL")

	// The deferred shutdown ran inside the flow goroutine before it sent the error, and it
	// closes the listener before it clears the record: the cleared record proves the listener
	// closed with no goroutine left.
	assertMissing(t, tokenPath+".state", true)
}

func TestRunLoopbackSignInWebClientRefused(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	endpoint := server.Endpoint()
	credentials := fmt.Sprintf(`{"web":{"client_id":"test-client","client_secret":"test-secret","auth_uri":%q,`+
		`"token_uri":%q,"redirect_uris":["https://example.invalid/oauth/received"]}}`, endpoint.AuthURL, endpoint.TokenURL)

	path := filepath.Join(t.TempDir(), "client_secret.json")
	writeFile(t, path, credentials)

	client, err := googleoauth.LoadClient(path)
	if err != nil {
		t.Fatalf("LoadClient failed: %v", err)
	}

	store, _ := newStore(t)

	assertError(t, client.RunLoopbackSignIn(t.Context(), store, signOpts(""), io.Discard),
		googleoauth.ErrNoRedirectURI, nil, "web client cannot use loopback")
}

func TestRunLoopbackSignInLoginHintAndScopes(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t))
	store, _ := newStore(t)
	out := &loopbackOut{}
	opts := signOpts("")
	opts.LoginHint = "user@example.com"

	errc := make(chan error, 1)
	go func() { errc <- client.RunLoopbackSignIn(t.Context(), store, opts, out) }()

	authURL, _ := awaitAuthURL(t, out)
	query := authQuery(t, authURL)

	for name, want := range map[string]string{"login_hint": "user@example.com", "scope": strings.Join(signScopes, " ")} {
		if got := query.Get(name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}
