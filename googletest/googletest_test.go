package googletest_test

import (
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

func TestWriteCredentials(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)

	client, err := googleoauth.LoadClient(server.WriteCredentials(t, "http://localhost"))
	if err != nil {
		t.Fatalf("LoadClient failed: %v", err)
	}

	if got := client.CallbackFor("http://localhost:4711/cb"); got != "http://localhost:4711" {
		t.Errorf("CallbackFor = %q, want %q", got, "http://localhost:4711")
	}
}

func TestWriteCredentialsArbitraryEndpoint(t *testing.T) {
	t.Parallel()

	fake := httptest.NewServer(http.NotFoundHandler())
	t.Cleanup(fake.Close)

	tests := []struct {
		name     string
		endpoint oauth2.Endpoint
		redirect []string
	}{
		{
			name: "example endpoints",
			endpoint: oauth2.Endpoint{
				AuthURL:  "https://login.example.com/o/oauth2/auth",
				TokenURL: "https://token.example.com/token",
			},
			redirect: []string{"http://localhost"},
		},
		{
			name:     "test server endpoints",
			endpoint: oauth2.Endpoint{AuthURL: fake.URL + "/authz", TokenURL: fake.URL + "/tokenize"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := googletest.WriteCredentials(t, tt.endpoint, tt.redirect...)

			client, err := googleoauth.LoadClient(path)
			if err != nil {
				t.Fatalf("LoadClient(%s) failed: %v", path, err)
			}

			store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

			opts := googleoauth.SignInOptions{
				Scopes:      []string{"https://www.googleapis.com/auth/gmail.readonly"},
				CallbackURL: "http://127.0.0.1:9",
			}

			signin, err := client.BeginSignIn(context.Background(), store, opts)
			if err != nil {
				t.Fatalf("BeginSignIn failed: %v", err)
			}

			if !strings.HasPrefix(signin.AuthURL, tt.endpoint.AuthURL) {
				t.Errorf("AuthURL = %q, want it to start with %q", signin.AuthURL, tt.endpoint.AuthURL)
			}

			file := readCredentialsEntry(t, path)
			entry := file.Installed

			if entry.ClientID != "test-client" || entry.ClientSecret != "test-secret" {
				t.Errorf("client = %q/%q, want the fixture pair", entry.ClientID, entry.ClientSecret)
			}

			if entry.AuthURI != tt.endpoint.AuthURL || entry.TokenURI != tt.endpoint.TokenURL {
				t.Errorf("endpoints = %q/%q, want %q/%q",
					entry.AuthURI, entry.TokenURI, tt.endpoint.AuthURL, tt.endpoint.TokenURL)
			}

			if !slices.Equal(entry.RedirectURIs, tt.redirect) {
				t.Errorf("redirects = %v, want %v", entry.RedirectURIs, tt.redirect)
			}
		})
	}
}

func TestParseAuthURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		authURL string
		want    googletest.IssuedAuth
		broken  bool
	}{
		{
			name: "full auth URL",
			authURL: "https://accounts.google.com/o/oauth2/auth?client_id=x&state=st-1" +
				"&redirect_uri=http%3A%2F%2Flocalhost%3A9%2Fcb&code_challenge=ch-1",
			want: googletest.IssuedAuth{State: "st-1", Challenge: "ch-1", RedirectURI: "http://localhost:9/cb"},
		},
		{
			name:    "no challenge",
			authURL: "https://auth.example.com/?state=st-2",
			want:    googletest.IssuedAuth{State: "st-2"},
		},
		{
			name:    "no state",
			authURL: "https://auth.example.com/?code_challenge=ch",
			want:    googletest.IssuedAuth{Challenge: "ch"},
		},
		{name: "broken URL", authURL: "://no-scheme", broken: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			issued, err := googletest.ParseAuthURL(tt.authURL)

			if (err != nil) != tt.broken {
				t.Fatalf("ParseAuthURL(%s) error = %v, want broken = %t", tt.authURL, err, tt.broken)
			}

			if !tt.broken && issued != tt.want {
				t.Errorf("ParseAuthURL = %+v, want %+v", issued, tt.want)
			}
		})
	}
}

func TestRedirectURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		issued googletest.IssuedAuth
		code   string
		want   string
	}{
		{
			issued: googletest.IssuedAuth{State: "st", RedirectURI: "http://localhost:9/cb"},
			code:   "cd-1",
			want:   "http://localhost:9/cb/?code=cd-1&state=st",
		},
		{
			issued: googletest.IssuedAuth{State: "st&=x", RedirectURI: "https://web.example.com/cb"},
			code:   "cd 2",
			want:   "https://web.example.com/cb/?code=cd+2&state=st%26%3Dx",
		},
	}

	for _, tt := range tests {
		if got := googletest.RedirectURL(tt.issued, tt.code); got != tt.want {
			t.Errorf("RedirectURL(%+v, %s) = %q, want %q", tt.issued, tt.code, got, tt.want)
		}
	}
}

func TestIssued(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	config := testConfig(server, "http://localhost/cb", oauth2.AuthStyleAutoDetect)

	for range 3 {
		code := server.BindCode("")
		exchangeCode(t, config, code)
	}

	want := []string{"access-1", "access-2", "access-3"}
	if got := server.Issued(); !slices.Equal(got, want) {
		t.Errorf("Issued() = %v, want %v", got, want)
	}
}

// credentialsFileOnDisk is the JSON shape of a written credentials file, in
// Google's own snake_case spelling.
//
//nolint:tagliatelle // Google's client_secret.json spells its keys snake_case
type credentialsFileOnDisk struct {
	Installed struct {
		ClientID     string   `json:"client_id"`
		ClientSecret string   `json:"client_secret"`
		AuthURI      string   `json:"auth_uri"`
		TokenURI     string   `json:"token_uri"`
		RedirectURIs []string `json:"redirect_uris"`
	} `json:"installed"`
}

// readCredentialsEntry decodes the credentials file at path, failing the
// test when it cannot be read or decoded.
func readCredentialsEntry(t *testing.T, path string) credentialsFileOnDisk {
	t.Helper()

	body, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read credentials %s: %v", path, err)
	}

	var file credentialsFileOnDisk

	if err := json.Unmarshal(body, &file); err != nil {
		t.Fatalf("decode credentials: %v", err)
	}

	return file
}
