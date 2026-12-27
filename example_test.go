package googleoauth_test

// These examples are the README usage blocks, compiled verbatim: the
// function bodies are exactly the fenced Go blocks of README.md, and
// readme_test.go keeps the two in lockstep across the example files. They
// carry no Output comment, so they are compiled and vetted but never run.

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// ExampleClient_RunLoopbackSignIn runs the terminal sign-in: the library
// binds a loopback receiver, prints the authorization URL, and completes on
// Google's redirect.
//
//nolint:testableexamples // compile-only mirror of a README block; it needs a real Google consent
func ExampleClient_RunLoopbackSignIn() {
	client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
	if err != nil {
		log.Fatalf("load credentials: %v", err)
	}

	store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))

	err = client.RunLoopbackSignIn(context.Background(), store, googleoauth.SignInOptions{
		Scopes: []string{"https://www.googleapis.com/auth/gmail.modify"},
	}, os.Stdout)
	if err != nil {
		log.Fatalf("sign-in: %v", err)
	}
}

// ExampleClient_CompleteSignIn_paste mints a sign-in for a registered
// callback URL; the operator finishes by pasting the address Google
// redirected the browser to.
//
//nolint:testableexamples // compile-only mirror of a README block; it needs a real Google consent
func ExampleClient_CompleteSignIn_paste() {
	client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
	if err != nil {
		log.Fatalf("load credentials: %v", err)
	}

	store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "dashboard", "google-token.json"))

	signin, err := client.BeginSignIn(context.Background(), store, googleoauth.SignInOptions{
		Scopes:      []string{"https://www.googleapis.com/auth/gmail.modify"},
		CallbackURL: "https://dashboard.example.com/oauth/google/callback",
	})
	if err != nil {
		log.Fatalf("begin sign-in: %v", err)
	}

	fmt.Printf("Open this URL in a browser and grant access:\n\n%s\n\n", signin.AuthURL)

	// The operator pastes the address Google redirected the browser to.
	pastedRedirect := "https://dashboard.example.com/oauth/google/callback?code=4%2F0AQSTg&state=" + signin.State

	_, state, err := googleoauth.ParseRedirect(pastedRedirect)
	if err != nil {
		log.Fatalf("parse redirect: %v", err)
	}

	if !googleoauth.MatchesSignIn(context.Background(), store, state) {
		log.Fatal("no sign-in in flight for this redirect")
	}

	err = client.CompleteSignIn(context.Background(), store, pastedRedirect)
	if err != nil {
		log.Fatalf("complete sign-in: %v", err)
	}
}

// ExampleClient_RunPasteSignIn is the whole paste flow in one call: it mints
// the sign-in, prints the authorization URL, and reads the pasted redirect
// back through the function the caller hands it.
//
//nolint:testableexamples // compile-only mirror of a README block; it needs a real Google consent
func ExampleClient_RunPasteSignIn() {
	client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
	if err != nil {
		log.Fatalf("load credentials: %v", err)
	}

	store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))

	readLine := func() (string, error) {
		return bufio.NewReader(os.Stdin).ReadString('\n')
	}

	err = client.RunPasteSignIn(context.Background(), store, googleoauth.SignInOptions{
		Scopes: []string{"https://www.googleapis.com/auth/gmail.modify"},
	}, os.Stdout, readLine)
	if err != nil {
		log.Fatalf("sign-in: %v", err)
	}
}

// ExampleGrant_HTTPClient loads the stored grant and issues API requests
// through its client: expired access tokens are refreshed and persisted, a
// revoked grant is named as the one failure only a fresh sign-in fixes, and
// a client Google rejects as the one fixed in the Cloud Console.
//
//nolint:testableexamples // compile-only mirror of a README block; it needs a real Google consent
func ExampleGrant_HTTPClient() {
	client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
	if err != nil {
		log.Fatalf("load credentials: %v", err)
	}

	store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))

	grant, err := client.LoadGrant(context.Background(), store)
	if err != nil {
		log.Fatalf("load grant: %v", err)
	}

	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
		"https://gmail.googleapis.com/gmail/v1/users/me/labels", nil)
	if err != nil {
		log.Fatalf("build request: %v", err)
	}

	response, err := grant.HTTPClient(nil).Do(request)
	if err != nil {
		// A revoked grant is the one failure only a fresh sign-in fixes.
		if googleoauth.GrantRevoked(err) {
			log.Fatal("grant revoked; run a fresh sign-in")
		}

		// A client Google rejects is fixed in the Cloud Console; Cause hands over
		// Google's answer beside the sentinel.
		if errors.Is(err, googleoauth.ErrClientRejected) {
			log.Fatalf("Google rejected the OAuth client: %v", googleoauth.Cause(err, googleoauth.ErrClientRejected))
		}

		log.Fatalf("request failed: %v", err)
	}

	_, err = io.Copy(os.Stdout, response.Body)

	_ = response.Body.Close()

	if err != nil {
		log.Fatalf("read response: %v", err)
	}
}

// Example_endToEnd runs the whole flow against a throwaway token endpoint:
// load a client, begin a sign-in with PKCE, read Google's consent request
// off the authorization URL, send the browser's redirect back, and use the
// stored grant, whose expired access token is refreshed and persisted.

//nolint:gocritic // exitAfterDefer: log.Fatalf ends the process, so a skipped cleanup leaks only a temp dir
func Example_endToEnd() {
	dir, err := os.MkdirTemp("", "googleoauth-example")
	if err != nil {
		log.Fatalf("create temp dir: %v", err)
	}

	defer func() { _ = os.RemoveAll(dir) }()

	google := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		accessToken := "access-1"

		if request.FormValue("grant_type") == "refresh_token" {
			accessToken = "access-2"
		}

		writer.Header().Set("Content-Type", "application/json")

		answer := `{"access_token":%q,"token_type":"Bearer","expires_in":1,"refresh_token":"refresh-1"}`

		fmt.Fprintf(writer, answer, accessToken)
	}))
	defer google.Close()

	credentials := filepath.Join(dir, "client_secret.json")

	secret := `{"installed":{"client_id":"example-client","client_secret":"example-secret","auth_uri":"` +
		google.URL + `/auth","token_uri":"` + google.URL + `/token","redirect_uris":["http://127.0.0.1"]}}`

	err = os.WriteFile(credentials, []byte(secret), 0o600)
	if err != nil {
		log.Fatalf("write credentials: %v", err)
	}

	client, err := googleoauth.LoadClient(credentials)
	if err != nil {
		log.Fatalf("load credentials: %v", err)
	}

	store := googleoauth.NewFileStore(filepath.Join(dir, "google-token.json"))

	signin, err := client.BeginSignIn(context.Background(), store, googleoauth.SignInOptions{
		Scopes:      []string{"https://www.googleapis.com/auth/gmail.modify"},
		CallbackURL: "http://127.0.0.1:8080",
	})
	if err != nil {
		log.Fatalf("begin sign-in: %v", err)
	}

	issued, err := googletest.ParseAuthURL(signin.AuthURL)
	if err != nil {
		log.Fatalf("parse authorization URL: %v", err)
	}

	if issued.Challenge == "" {
		log.Fatal("the authorization URL carries no PKCE challenge")
	}

	err = client.CompleteSignIn(context.Background(), store, googletest.RedirectURL(issued, "4/0AQSTg"))
	if err != nil {
		log.Fatalf("complete sign-in: %v", err)
	}

	grant, err := client.LoadGrant(context.Background(), store)
	if err != nil {
		log.Fatalf("load grant: %v", err)
	}

	token, err := grant.TokenSource().Token()
	if err != nil {
		log.Fatalf("get token: %v", err)
	}

	fmt.Println("signed in; the expired access token was refreshed to", token.AccessToken)

	// Output:
	// signed in; the expired access token was refreshed to access-2
}
