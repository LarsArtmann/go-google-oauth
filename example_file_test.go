package googleoauth_test

// The context-free grant file examples: the README's file-helpers blocks,
// compiled verbatim.

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"golang.org/x/oauth2"
)

// ExampleLoadGrantFile reads a stored grant without a context: the
// context-free seam for a one-shot reader.
//
//nolint:testableexamples // compile-only mirror of a README block; it needs a stored grant
func ExampleLoadGrantFile() {
	token, err := googleoauth.LoadGrantFile(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))
	if err != nil {
		log.Fatalf("load grant file: %v", err)
	}

	fmt.Println("the grant expires at", token.Expiry)
}

// ExampleSaveGrantFile stores a grant without a context: the context-free
// seam for a one-shot writer.
//
//nolint:testableexamples // compile-only mirror of a README block; it writes the operator's grant file
func ExampleSaveGrantFile() {
	token := &oauth2.Token{
		AccessToken:  "the access token Google answered",
		RefreshToken: "the refresh token Google answered",
		Expiry:       time.Now().Add(time.Hour),
	}

	tokenPath := filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json")

	if err := googleoauth.SaveGrantFile(tokenPath, token); err != nil {
		log.Fatalf("save grant file: %v", err)
	}
}
