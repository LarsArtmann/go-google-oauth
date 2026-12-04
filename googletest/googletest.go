// Package googletest is a fake Google token endpoint for tests of
// googleoauth and its consumers. It never contacts Google.
package googletest

import (
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"testing"

	"golang.org/x/oauth2"
)

// credentialsPerm keeps a written credentials file private to the owner.
const credentialsPerm = 0o600

// The fixed fixture OAuth client every written credentials file describes.
const (
	testClientID     = "test-client"
	testClientSecret = "test-secret"
)

// TokenServer is a fake Google token endpoint: an httptest server that
// answers OAuth token requests the way Google does, records every grant it
// answers, and can be driven into failure modes. Create one with
// NewTokenServer; every accessor returns a copy.
type TokenServer struct {
	// HTTP is the fake endpoint. The authorization URL is HTTP.URL + "/auth"
	// and the token endpoint is HTTP.URL + "/token"; the token handler
	// accepts a POST on any path.
	HTTP *httptest.Server

	mu        sync.Mutex
	bound     map[string]string
	used      map[string]bool
	exchanges []Exchange
	refreshes []Refresh
	issued    []string
	failWith  string
	withhold  bool
}

// NewTokenServer starts the fake Google token endpoint and registers its
// shutdown with tb.Cleanup. Answers are numbered in issue order: the first
// token issued is access-1, the first bound code is code-1.
func NewTokenServer(tb testing.TB) *TokenServer {
	tb.Helper()

	server := &TokenServer{ //nolint:exhaustruct_v5 // recording state starts zeroed; HTTP is wired right after
		bound: make(map[string]string),
		used:  make(map[string]bool),
	}
	server.HTTP = httptest.NewServer(http.HandlerFunc(server.serveToken))

	tb.Cleanup(server.HTTP.Close)

	return server
}

// Endpoint returns the OAuth endpoint of the fake server: the authorization
// URL is HTTP.URL + "/auth" and the token URL is HTTP.URL + "/token".
func (s *TokenServer) Endpoint() oauth2.Endpoint {
	return oauth2.Endpoint{
		AuthURL:  s.HTTP.URL + "/auth",
		TokenURL: s.HTTP.URL + "/token",
	}
}

// credentialsFile is the JSON shape of a Cloud Console client_secret.json
// file, as googleoauth.LoadClient decodes it.
type credentialsFile struct {
	Installed *credentialsEntry `json:"installed"`
}

// credentialsEntry is the installed client entry of a credentials file, in
// Google's own JSON shape.
//
//nolint:tagliatelle // Google's client_secret.json spells its keys snake_case
type credentialsEntry struct {
	ClientID     string   `json:"client_id"`
	ClientSecret string   `json:"client_secret"`
	AuthURI      string   `json:"auth_uri"`
	TokenURI     string   `json:"token_uri"`
	RedirectURIs []string `json:"redirect_uris"`
}

// WriteCredentials writes the fixture credentials file into tb.TempDir() and
// returns its path: an installed client with the fixed test-client and
// test-secret pair, the given endpoint and the given redirect URIs. Feed the
// path to googleoauth.LoadClient when the endpoint is not a TokenServer.
func WriteCredentials(tb testing.TB, endpoint oauth2.Endpoint, redirectURIs ...string) string {
	tb.Helper()

	entry := credentialsEntry{
		ClientID:     testClientID,
		ClientSecret: testClientSecret,
		AuthURI:      endpoint.AuthURL,
		TokenURI:     endpoint.TokenURL,
		RedirectURIs: redirectURIs,
	}

	body, err := json.Marshal(credentialsFile{Installed: &entry})
	if err != nil {
		tb.Fatalf("marshal credentials: %v", err)
	}

	path := filepath.Join(tb.TempDir(), "client_secret.json")
	if err := os.WriteFile(path, body, credentialsPerm); err != nil {
		tb.Fatalf("write credentials %s: %v", path, err)
	}

	return path
}

// WriteCredentials writes the fixture credentials file into tb.TempDir() and
// returns its path: an installed client with the fixed test-client and
// test-secret pair, this server's endpoints and the given redirect URIs.
// Feed the path to googleoauth.LoadClient.
func (s *TokenServer) WriteCredentials(tb testing.TB, redirectURIs ...string) string {
	tb.Helper()

	return WriteCredentials(tb, s.Endpoint(), redirectURIs...)
}

// FailWith makes every grant answer 400 {"error": errorCode} from now on,
// for example "slow_down" or "invalid_grant" (the latter is Revoke). An
// unsupported grant type keeps answering unsupported_grant_type.
func (s *TokenServer) FailWith(errorCode string) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.failWith = errorCode
}

// Revoke makes every grant answer invalid_grant from now on, as if the user
// had revoked the grant: a shortcut for FailWith("invalid_grant").
func (s *TokenServer) Revoke() {
	s.FailWith("invalid_grant")
}

// WithholdRefreshToken makes consent grants answer no refresh_token from now
// on, so a completion cannot save a grant that renews itself.
func (s *TokenServer) WithholdRefreshToken() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.withhold = true
}

// Exchanges returns the answered authorization_code grants, in answer order.
func (s *TokenServer) Exchanges() []Exchange {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.exchanges)
}

// Refreshes returns the answered refresh_token grants, in answer order.
func (s *TokenServer) Refreshes() []Refresh {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.refreshes)
}

// Issued returns the access tokens the server issued, in issue order.
func (s *TokenServer) Issued() []string {
	s.mu.Lock()
	defer s.mu.Unlock()

	return slices.Clone(s.issued)
}
