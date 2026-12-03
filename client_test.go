package googleoauth_test

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
)

const (
	googleAuthURI  = "https://accounts.google.com/o/oauth2/auth"
	googleTokenURI = "https://oauth2.googleapis.com/token"
)

// callbackPair pins one CallbackFor expectation: the callback URL asked about
// and the redirect URI wanted back.
type callbackPair struct {
	callback string
	redirect string
}

// credentialsJSON builds a client_secret.json body holding one entry of the
// given kind ("installed" or "web"); redirectURIs is a preformatted JSON
// array.
func credentialsJSON(kind, clientID, clientSecret, redirectURIs, authURI, tokenURI string) string {
	return fmt.Sprintf(
		`{"%s": {"client_id": %q, "client_secret": %q, "redirect_uris": %s, "auth_uri": %q, "token_uri": %q}}`,
		kind, clientID, clientSecret, redirectURIs, authURI, tokenURI,
	)
}

// writeCredentials writes content as a credentials file into a fresh
// temporary directory and returns its path.
func writeCredentials(t *testing.T, name, content string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write credentials file %s: %v", path, err)
	}

	return path
}

// loadCredentials writes a credentials file and loads it, failing the test on
// any load error.
func loadCredentials(t *testing.T, name, content string) googleoauth.Client {
	t.Helper()

	path := writeCredentials(t, name, content)

	client, err := googleoauth.LoadClient(path)
	if err != nil {
		t.Fatalf("LoadClient(%s) failed: %v", path, err)
	}

	return client
}

// assertLoadError checks that err is a LoadClient failure matching the wanted
// sentinel and cause, and whose message carries the wanted text and the path.
func assertLoadError(t *testing.T, err error, path string, wantErr, wantCause error, wantErrText string) {
	t.Helper()

	if err == nil {
		t.Fatalf("LoadClient(%s) succeeded, want error", path)
	}

	for _, want := range []error{wantErr, wantCause} {
		if want != nil && !errors.Is(err, want) {
			t.Errorf("LoadClient(%s) error = %v, want errors.Is(%v)", path, err, want)
		}
	}

	for _, want := range []string{wantErrText, path} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("LoadClient(%s) error = %q, want it to contain %q", path, err, want)
		}
	}
}

func TestLoadClient(t *testing.T) {
	t.Parallel()

	loopbackURIs := `["http://localhost"]`
	webURIs := `["https://web.example.com/cb"]`

	installedJSON := credentialsJSON("installed", "inst-id", "inst-secret", loopbackURIs, googleAuthURI, googleTokenURI)
	webJSON := credentialsJSON("web", "web-id", "web-secret", webURIs, googleAuthURI, googleTokenURI)
	withoutID := credentialsJSON("installed", "", "inst-secret", loopbackURIs, googleAuthURI, googleTokenURI)
	withoutSecret := credentialsJSON("installed", "inst-id", "", loopbackURIs, googleAuthURI, googleTokenURI)

	tests := []struct {
		name        string
		content     string
		missing     bool
		wantErr     error
		wantCause   error
		wantErrText string
		want        []callbackPair
	}{
		{
			name: "installed entry loads", content: installedJSON,
			want: []callbackPair{{callback: "http://localhost:9000/oauth/received", redirect: "http://localhost:9000"}},
		},
		{
			name: "web entry loads", content: webJSON,
			want: []callbackPair{
				{callback: "https://web.example.com/cb", redirect: "https://web.example.com/cb"},
				{callback: "http://localhost:9000", redirect: ""},
			},
		},
		{
			name: "both entries load, installed wins",
			content: `{"installed": {"client_id": "inst-id", "client_secret": "inst-secret",
				"redirect_uris": ["http://localhost"], "auth_uri": "` + googleAuthURI + `",
				"token_uri": "` + googleTokenURI + `"},
				"web": {"client_id": "web-id", "client_secret": "web-secret",
				"redirect_uris": ["https://web.example.com/oauth/callback"]}}`,
			want: []callbackPair{
				{callback: "http://localhost:9000/x", redirect: "http://localhost:9000"},
				{callback: "https://web.example.com/oauth/callback", redirect: ""},
			},
		},
		{name: "neither entry", content: "{}", wantErr: googleoauth.ErrNoCredentials},
		{name: "empty client_id", content: withoutID, wantErr: googleoauth.ErrNoCredentials},
		{name: "empty client_secret", content: withoutSecret, wantErr: googleoauth.ErrNoCredentials},
		{name: "missing file", missing: true, wantErrText: "read credentials file", wantCause: fs.ErrNotExist},
		{
			name: "garbage bytes decode, not ErrNoCredentials", content: "this file is not json",
			wantErrText: "decode credentials file",
		},
		{
			name:    "empty auth_uri loads",
			content: credentialsJSON("installed", "inst-id", "inst-secret", loopbackURIs, "", googleTokenURI),
		},
		{
			name: "auth_uri and token_uri from the file load",
			content: credentialsJSON("installed", "inst-id", "inst-secret", loopbackURIs,
				"https://login.example.com/o/oauth2/auth", "https://token.example.com/token"),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := writeCredentials(t, "client_secret.json", tt.content)
			if tt.missing {
				path = filepath.Join(t.TempDir(), "absent.json")
			}

			client, err := googleoauth.LoadClient(path)

			if tt.wantErr != nil || tt.wantCause != nil || tt.wantErrText != "" {
				assertLoadError(t, err, path, tt.wantErr, tt.wantCause, tt.wantErrText)

				return
			}

			if err != nil {
				t.Fatalf("LoadClient(%s) failed: %v", path, err)
			}

			for _, pair := range tt.want {
				if got := client.CallbackFor(pair.callback); got != pair.redirect {
					t.Errorf("CallbackFor(%q) = %q, want %q", pair.callback, got, pair.redirect)
				}
			}
		})
	}
}

func TestCallbackFor(t *testing.T) {
	t.Parallel()

	installed := loadCredentials(t, "installed.json",
		credentialsJSON("installed", "inst-id", "inst-secret", `["http://localhost"]`, googleAuthURI, googleTokenURI))

	web := loadCredentials(t, "web.json", credentialsJSON("web", "web-id", "web-secret",
		`["https://inbox.example.com/oauth/callback"]`, googleAuthURI, googleTokenURI))

	tests := []struct {
		name        string
		webClient   bool
		callbackURL string
		want        string
	}{
		{name: "no callback asks for the manual flow", callbackURL: "", want: ""},
		{name: "installed: localhost origin", callbackURL: "http://localhost:4711", want: "http://localhost:4711"},
		{name: "installed: IPv4 loopback", callbackURL: "http://127.0.0.1:8099", want: "http://127.0.0.1:8099"},
		{name: "installed: bare IPv6 loopback", callbackURL: "http://[::1]:8099", want: "http://[::1]:8099"},
		{
			name:        "installed: path is dropped, the receiver answers at its root",
			callbackURL: "http://localhost:8099/oauth/callback",
			want:        "http://localhost:8099",
		},
		{name: "installed: https loopback is rejected", callbackURL: "https://localhost:8099", want: ""},
		{name: "installed: public host", callbackURL: "https://inbox.example.com/oauth/callback", want: ""},
		{name: "installed: LAN hostname", callbackURL: "https://inbox.home.lan/oauth/callback", want: ""},
		{name: "installed: LAN address", callbackURL: "http://192.168.1.10:4711/oauth/callback", want: ""},
		{name: "installed: local hostname over http", callbackURL: "http://nas.home.local:8099/x", want: ""},
		{
			name: "web: the exact registered URI", webClient: true,
			callbackURL: "https://inbox.example.com/oauth/callback",
			want:        "https://inbox.example.com/oauth/callback",
		},
		{name: "web: unregistered URI", webClient: true, callbackURL: "https://other.example.com/x", want: ""},
		{name: "web: unregistered loopback", webClient: true, callbackURL: "http://localhost:4711", want: ""},
		{name: "web: different path", webClient: true, callbackURL: "https://inbox.example.com/other", want: ""},
		{name: "malformed: query string", callbackURL: "http://localhost:4711?next=/x", want: ""},
		{name: "malformed: fragment", callbackURL: "http://localhost:4711/#done", want: ""},
		{name: "malformed: userinfo", callbackURL: "http://user@localhost:4711", want: ""},
		{name: "malformed: missing host", callbackURL: "http://", want: ""},
		{name: "malformed: unparseable", callbackURL: "http://lo calhost", want: ""},
		{name: "malformed: other scheme", callbackURL: "ftp://localhost", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			client := installed
			if tt.webClient {
				client = web
			}

			if got := client.CallbackFor(tt.callbackURL); got != tt.want {
				t.Errorf("CallbackFor(%q) = %q, want %q", tt.callbackURL, got, tt.want)
			}
		})
	}
}

func TestIsLoopbackHost(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		host string
		want bool
	}{
		{name: "localhost", host: "localhost", want: true},
		{name: "localhost is case insensitive", host: "LocalHost", want: true},
		{name: "IPv4 loopback", host: "127.0.0.1", want: true},
		{name: "IPv4 loopback upper bound", host: "127.255.255.254", want: true},
		{name: "IPv6 loopback", host: "::1", want: true},
		{name: "IPv6 loopback expanded", host: "0:0:0:0:0:0:0:1", want: true},
		{name: "private IPv4 is not loopback", host: "192.168.1.10", want: false},
		{name: "unspecified IPv4 is not loopback", host: "0.0.0.0", want: false},
		{name: "link-local IPv6 is not loopback", host: "fe80::1", want: false},
		{name: "public host name", host: "inbox.example.com", want: false},
		{name: "host name containing localhost", host: "localhost.example.com", want: false},
		{name: "empty host", host: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := googleoauth.IsLoopbackHost(tt.host); got != tt.want {
				t.Errorf("IsLoopbackHost(%q) = %v, want %v", tt.host, got, tt.want)
			}
		})
	}
}

func TestGrantRevoked(t *testing.T) {
	t.Parallel()

	cause := errors.New("invalid_grant")
	revoked := fmt.Errorf("%w: %w", googleoauth.ErrGrantRevoked, cause)
	deeplyWrapped := fmt.Errorf("refresh failed: %w", revoked)

	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil error is not revoked", err: nil, want: false},
		{name: "a plain error is not revoked", err: errors.New("boom"), want: false},
		{name: "the sentinel with its cause is revoked", err: revoked, want: true},
		{name: "the sentinel wrapped further is still revoked", err: deeplyWrapped, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := googleoauth.GrantRevoked(tt.err); got != tt.want {
				t.Errorf("GrantRevoked(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
