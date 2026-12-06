package googleoauth_test

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path/filepath"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// This file pins the error contract beyond the single flows: what each
// sentinel reports, the fix its message names, and the cause Cause hands
// over (errors_cause_test.go).

// The fix clauses the failure messages end with.
const (
	credentialsFileFix = "client_secret.json downloaded from the Cloud Console"
	noCredentialsFix   = "download the file again from the Cloud Console"
	revokedFix         = "a fresh sign-in restores it"
	rejectedFix        = "check the OAuth client in the Cloud Console"
)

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

// loadFailure pins one LoadClient failure: the sentinel it answers, the
// sentinel it must not answer, the fragments its message names, and whether
// a cause travels beside the sentinel.
type loadFailure struct {
	name      string
	path      string
	content   string
	wantErr   error
	absentErr error
	wantCause error
	wantTexts []string
	joined    bool
}

func TestLoadClientFailuresNameSentinelAndFix(t *testing.T) {
	t.Parallel()

	loopbackURIs := `["http://localhost"]`
	missing := filepath.Join(t.TempDir(), "absent.json")

	tests := []loadFailure{
		{
			name: "a missing file", path: missing,
			wantErr: googleoauth.ErrCredentialsLoad, absentErr: googleoauth.ErrNoCredentials, wantCause: fs.ErrNotExist,
			wantTexts: []string{missing, credentialsFileFix}, joined: true,
		},
		{
			name: "an undecodable file", content: "this file is not json",
			wantErr: googleoauth.ErrCredentialsLoad, absentErr: googleoauth.ErrNoCredentials,
			wantTexts: []string{"decode", credentialsFileFix}, joined: true,
		},
		{
			name: "a file without an entry", content: "{}",
			wantErr: googleoauth.ErrNoCredentials, absentErr: googleoauth.ErrCredentialsLoad,
			wantTexts: []string{"no installed or web entry", noCredentialsFix},
		},
		{
			name:    "a file with an empty client_secret",
			content: credentialsJSON("installed", "inst-id", "", loopbackURIs, googleAuthURI, googleTokenURI),
			wantErr: googleoauth.ErrNoCredentials, absentErr: googleoauth.ErrCredentialsLoad,
			wantTexts: []string{"empty client_id or client_secret", noCredentialsFix},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			path := tt.path
			if path == "" {
				path = writeCredentials(t, "client_secret.json", tt.content)
			}

			_, err := googleoauth.LoadClient(path)

			assertError(t, err, tt.wantErr, tt.wantCause, tt.wantTexts...)

			if errors.Is(err, tt.absentErr) {
				t.Errorf("LoadClient(%s) error = %v, want it NOT to match %v", path, err, tt.absentErr)
			}

			cause := googleoauth.Cause(err, tt.wantErr)
			if tt.joined && errors.Is(cause, tt.wantErr) {
				t.Errorf("Cause(%v, %v) = %v, want a cause beside the sentinel", err, tt.wantErr, cause)
			}
		})
	}
}

func TestZeroClientNamesTheFix(t *testing.T) {
	t.Parallel()

	store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

	_, beginErr := (googleoauth.Client{}).BeginSignIn(context.Background(), store, signOpts(""))
	_, loadErr := (googleoauth.Client{}).LoadGrant(context.Background(), store)

	for _, err := range []error{beginErr, loadErr} {
		assertError(t, err, googleoauth.ErrNoCredentials, nil, "the Client is zero", "LoadClient")
	}
}

// refreshFailure pins how a refresh failure is classified by the answer
// Google gave: its sentinel, the fix its message names and the Google error
// code its cause carries ("" when the failure carries no sentinel).
type refreshFailure struct {
	name     string
	force    func(*googletest.TokenServer)
	wantErr  error
	wantText string
	wantCode string
}

func TestTokenSourceClassifiesTheRefreshFailure(t *testing.T) {
	t.Parallel()

	tests := []refreshFailure{
		{
			name: "invalid_grant is a dead grant",
			force: func(server *googletest.TokenServer) {
				server.FailWith("invalid_grant")
			},
			wantErr: googleoauth.ErrGrantRevoked, wantText: revokedFix, wantCode: "invalid_grant",
		},
		{
			name: "invalid_client is a refused client",
			force: func(server *googletest.TokenServer) {
				server.FailWith("invalid_client")
			},
			wantErr: googleoauth.ErrClientRejected, wantText: rejectedFix, wantCode: "invalid_client",
		},
		{
			name: "unauthorized_client is a refused client",
			force: func(server *googletest.TokenServer) {
				server.FailWith("unauthorized_client")
			},
			wantErr: googleoauth.ErrClientRejected, wantText: rejectedFix, wantCode: "unauthorized_client",
		},
		{
			name: "slow_down is neither",
			force: func(server *googletest.TokenServer) {
				server.FailWith("slow_down")
			},
		},
		{
			name: "a closed endpoint is neither",
			force: func(server *googletest.TokenServer) {
				server.HTTP.Close()
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			fixture := newGrant(t, context.Background(), expiredSeed())
			tt.force(fixture.server)

			_, err := fixture.grant.TokenSource().Token()
			if err == nil {
				t.Fatal("Token() succeeded, want a failure")
			}

			if tt.wantErr != nil {
				assertError(t, err, tt.wantErr, nil, tt.wantText)
			}

			for _, refused := range []error{googleoauth.ErrGrantRevoked, googleoauth.ErrClientRejected} {
				if errors.Is(err, refused) && !errors.Is(tt.wantErr, refused) {
					t.Errorf("Token() error = %v, want it NOT to match %v", err, refused)
				}
			}

			if tt.wantErr == nil {
				return
			}

			retrieve, ok := errors.AsType[*oauth2.RetrieveError](googleoauth.Cause(err, tt.wantErr))
			if !ok || retrieve.ErrorCode != tt.wantCode {
				t.Errorf("Cause(%v, %v) = %v, want the %s RetrieveError", err, tt.wantErr, err, tt.wantCode)
			}
		})
	}
}

func TestCauseReachesTheCauseThroughAnHTTPClient(t *testing.T) {
	t.Parallel()

	fixture := newGrant(t, context.Background(), expiredSeed())
	fixture.server.FailWith("invalid_client")

	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, fixture.server.HTTP.URL+"/labels", nil)
	if err != nil {
		t.Fatalf("build request: %v", err)
	}

	response, err := fixture.grant.HTTPClient(nil).Do(request)
	if response != nil {
		_ = response.Body.Close()
	}

	assertError(t, err, googleoauth.ErrClientRejected, nil, rejectedFix)

	retrieve, ok := errors.AsType[*oauth2.RetrieveError](googleoauth.Cause(err, googleoauth.ErrClientRejected))
	if !ok || retrieve.ErrorCode != "invalid_client" {
		t.Errorf("Cause(%v, ErrClientRejected) = %v, want the invalid_client RetrieveError", err, err)
	}
}
