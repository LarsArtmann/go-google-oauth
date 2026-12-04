package googleoauth_test

// These examples are the three README usage blocks, compiled verbatim: the
// function bodies are exactly the fenced Go blocks of README.md, and
// readme_test.go keeps the two in lockstep. They carry no Output comment, so
// they are compiled and vetted but never run.

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"

	googleoauth "github.com/larsartmann/go-google-oauth"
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

// ExampleGrant_HTTPClient loads the stored grant and issues API requests
// through its client: expired access tokens are refreshed and persisted, and
// a revoked grant is named as the one failure only a fresh sign-in fixes.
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

		log.Fatalf("request failed: %v", err)
	}

	_, err = io.Copy(os.Stdout, response.Body)

	_ = response.Body.Close()

	if err != nil {
		log.Fatalf("read response: %v", err)
	}
}
