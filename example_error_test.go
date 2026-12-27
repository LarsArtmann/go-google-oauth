package googleoauth_test

// The Cause example: the README's error-contract block, compiled verbatim.

import (
	"context"
	"errors"
	"log"
	"os"
	"path/filepath"

	googleoauth "github.com/larsartmann/go-google-oauth"
)

// ExampleCause hands the cause beside a sentinel to a caller that re-wraps
// it into its own error.
//
//nolint:testableexamples // compile-only mirror of a README block; it needs a real Google consent
func ExampleCause() {
	client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
	if err != nil {
		log.Fatalf("load credentials: %v", err)
	}

	store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))

	grant, err := client.LoadGrant(context.Background(), store)
	if err != nil {
		log.Fatalf("load grant: %v", err)
	}

	_, err = grant.TokenSource().Token()
	if errors.Is(err, googleoauth.ErrClientRejected) {
		// The cause beside the sentinel is Google's own answer.
		log.Fatalf("Google rejected the client: %v", googleoauth.Cause(err, googleoauth.ErrClientRejected))
	}
}
