package googletest_test

import (
	"encoding/json/v2"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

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

	for _, tt := range []struct {
		name    string
		prepare func(*googletest.TokenServer)
	}{
		{"plain", func(*googletest.TokenServer) {}},
		{"failWithSet", func(server *googletest.TokenServer) { server.FailWith("slow_down") }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := googletest.NewTokenServer(t)
			tt.prepare(server)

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
		})
	}
}
