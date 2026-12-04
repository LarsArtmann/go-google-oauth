package googletest_test

import (
	"encoding/json/v2"
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// testConfig returns an OAuth config pointing at the fake endpoint, with the
// fixture client, the given redirect URI and auth style.
func testConfig(server *googletest.TokenServer, redirect string, style oauth2.AuthStyle) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     "test-client",
		ClientSecret: "test-secret",
		Endpoint: oauth2.Endpoint{
			AuthURL:   server.HTTP.URL + "/auth",
			TokenURL:  server.HTTP.URL + "/token",
			AuthStyle: style,
		},
		RedirectURL: redirect,
	}
}

// exchangeCode exchanges code with the given options and fails the test on any error.
func exchangeCode(t *testing.T, config *oauth2.Config, code string, opts ...oauth2.AuthCodeOption) *oauth2.Token {
	t.Helper()

	token, err := config.Exchange(t.Context(), code, opts...)
	if err != nil {
		t.Fatalf("Exchange(%s) failed: %v", code, err)
	}

	return token
}

// oauthErrorCode checks that a failed token request carries the OAuth error code want.
func oauthErrorCode(t *testing.T, err error, want string) {
	t.Helper()

	var retrieve *oauth2.RetrieveError
	if !errors.As(err, &retrieve) {
		t.Fatalf("error is not an *oauth2.RetrieveError: %v", err)

		return
	}

	if retrieve.ErrorCode != want {
		t.Errorf("error code = %q, want %q", retrieve.ErrorCode, want)
	}
}

// refreshSeed refreshes a seeded grant and checks the given OAuth error code.
func refreshSeed(t *testing.T, server *googletest.TokenServer, want string) {
	t.Helper()

	config := testConfig(server, "", oauth2.AuthStyleAutoDetect)
	expired := &oauth2.Token{RefreshToken: "seed-refresh", Expiry: time.Now().Add(-time.Minute)}

	_, err := config.TokenSource(t.Context(), expired).Token()
	if err == nil {
		t.Fatal("refresh succeeded, want a failure")
	}

	oauthErrorCode(t, err, want)
}

func TestAuthorizationCodeGrantVerifiesPKCE(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	config := testConfig(server, "http://localhost/cb", oauth2.AuthStyleAutoDetect)
	verifier := oauth2.GenerateVerifier()

	code := server.BindCode(oauth2.S256ChallengeFromVerifier(verifier))
	token := exchangeCode(t, config, code, oauth2.VerifierOption(verifier))

	if token.AccessToken != "access-1" || token.RefreshToken != "refresh-1" {
		t.Errorf("token = %q/%q, want access-1/refresh-1", token.AccessToken, token.RefreshToken)
	}

	want := []googletest.Exchange{{Code: code, Verifier: verifier, RedirectURI: "http://localhost/cb"}}
	if got := server.Exchanges(); !slices.Equal(got, want) {
		t.Errorf("Exchanges() = %v, want %v", got, want)
	}

	for _, tt := range []struct{ code, verifier string }{
		{server.BindCode(oauth2.S256ChallengeFromVerifier(verifier)), "wrong-verifier"},
		{code, verifier},
	} {
		t.Run(tt.verifier, func(t *testing.T) {
			t.Parallel()

			_, err := config.Exchange(t.Context(), tt.code, oauth2.VerifierOption(tt.verifier))
			if err == nil {
				t.Fatal("exchange succeeded, want invalid_grant")
			}

			oauthErrorCode(t, err, "invalid_grant")
		})
	}
}

func TestAuthorizationCodeGrantLegacyRecord(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	config := testConfig(server, "http://localhost/cb", oauth2.AuthStyleInParams)

	code := server.BindCode("")
	exchangeCode(t, config, code)

	want := []googletest.Exchange{{Code: code, Verifier: "", RedirectURI: "http://localhost/cb"}}
	if got := server.Exchanges(); !slices.Equal(got, want) {
		t.Errorf("Exchanges() = %v, want %v", got, want)
	}

	_, err := config.Exchange(t.Context(), server.BindCode(""), oauth2.VerifierOption("verifier-x"))
	if err == nil {
		t.Fatal("legacy code exchanged with a verifier, want invalid_grant")
	}

	oauthErrorCode(t, err, "invalid_grant")
}

func TestAuthorizationCodeGrantBothAuthStyles(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)

	tests := []struct {
		name      string
		useHeader bool
		secret    string
		status    int
		errCode   string
	}{
		{name: "basic header credentials", useHeader: true, secret: "test-secret", status: http.StatusOK},
		{name: "form credentials", secret: "test-secret", status: http.StatusOK},
		{
			name: "wrong basic secret", useHeader: true, secret: "other-secret",
			status: http.StatusUnauthorized, errCode: "invalid_client",
		},
		{
			name: "wrong form secret", secret: "other-secret",
			status: http.StatusUnauthorized, errCode: "invalid_client",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {"seed-" + tt.name}}
			if !tt.useHeader {
				form.Set("client_id", "test-client")
				form.Set("client_secret", tt.secret)
			}

			request, err := http.NewRequestWithContext(
				t.Context(), http.MethodPost, server.HTTP.URL+"/token", strings.NewReader(form.Encode()),
			)
			if err != nil {
				t.Fatalf("build token request: %v", err)
			}

			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

			if tt.useHeader {
				request.SetBasicAuth("test-client", tt.secret)
			}

			response, err := http.DefaultClient.Do(request)
			if err != nil {
				t.Fatalf("token request failed: %v", err)
			}

			var answer struct {
				AccessToken string `json:"access_token"` //nolint:tagliatelle // RFC 6749 spells it access_token
				Error       string `json:"error"`
			}

			if err := json.UnmarshalRead(response.Body, &answer); err != nil {
				t.Fatalf("decode token answer: %v", err)
			}

			_ = response.Body.Close()

			if response.StatusCode != tt.status {
				t.Errorf("status = %d, want %d", response.StatusCode, tt.status)
			}

			if answer.Error != tt.errCode || (tt.errCode == "" && answer.AccessToken == "") {
				t.Errorf("answer = %q/%q, want err %q", answer.AccessToken, answer.Error, tt.errCode)
			}
		})
	}
}

func TestRefreshGrant(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	config := testConfig(server, "", oauth2.AuthStyleAutoDetect)
	expired := &oauth2.Token{RefreshToken: "seed-refresh", Expiry: time.Now().Add(-time.Minute)}

	token, err := config.TokenSource(t.Context(), expired).Token()
	if err != nil {
		t.Fatalf("refresh failed: %v", err)
	}

	if token.AccessToken != "access-1" {
		t.Errorf("access token = %q, want access-1", token.AccessToken)
	}

	want := []googletest.Refresh{{RefreshToken: "seed-refresh"}}
	if got := server.Refreshes(); !slices.Equal(got, want) {
		t.Errorf("Refreshes() = %v, want %v", got, want)
	}
}

func TestRevoke(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	server.Revoke()

	refreshSeed(t, server, "invalid_grant")
}

func TestFailWith(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	server.FailWith("slow_down")

	refreshSeed(t, server, "slow_down")
}

func TestWithholdRefreshToken(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	server.WithholdRefreshToken()

	config := testConfig(server, "http://localhost/cb", oauth2.AuthStyleAutoDetect)

	token := exchangeCode(t, config, server.BindCode(""))

	if token.RefreshToken != "" {
		t.Errorf("refresh token = %q, want none", token.RefreshToken)
	}
}

func TestUnsupportedGrantType(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)

	form := url.Values{
		"grant_type":    {"client_credentials"},
		"client_id":     {"test-client"},
		"client_secret": {"test-secret"},
	}

	request, err := http.NewRequestWithContext(
		t.Context(), http.MethodPost, server.HTTP.URL+"/token", strings.NewReader(form.Encode()),
	)
	if err != nil {
		t.Fatalf("build token request: %v", err)
	}

	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("token request failed: %v", err)
	}

	var answer struct {
		Error string `json:"error"`
	}
	if err := json.UnmarshalRead(response.Body, &answer); err != nil {
		t.Fatalf("decode token answer: %v", err)
	}

	_ = response.Body.Close()

	if response.StatusCode != http.StatusBadRequest || answer.Error != "unsupported_grant_type" {
		t.Errorf("status/error = %d/%q, want 400/unsupported_grant_type", response.StatusCode, answer.Error)
	}
}
