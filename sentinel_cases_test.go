package googleoauth_test

// The first half of the one-sentinel walk: the credentials, sign-in and
// redirect-parsing failures, and the sign-in completions.

import (
	"path/filepath"
	"slices"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// sentinelCases walks every flow's failure, the two zero-sentinel seams
// among them.
func sentinelCases() []sentinelCase {
	return slices.Concat(
		loadClientCases(),
		beginSignInCases(),
		parseRedirectCases(),
		completeSignInCases(),
		loadGrantCases(),
		refreshCases(),
		flowCases(),
	)
}

// loadClientCases pins the LoadClient failures.
func loadClientCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "LoadClient on a missing file",
			run: func(t *testing.T) error {
				t.Helper()

				_, err := googleoauth.LoadClient(filepath.Join(t.TempDir(), "absent.json"))

				return err
			},
			want: googleoauth.ErrCredentialsLoad,
		},
		{
			name: "LoadClient on an undecodable file",
			run: func(t *testing.T) error {
				t.Helper()

				path := filepath.Join(t.TempDir(), "creds.json")
				writeFile(t, path, "this file is not json")

				_, err := googleoauth.LoadClient(path)

				return err
			},
			want: googleoauth.ErrCredentialsLoad,
		},
		{
			name: "LoadClient on a file with no usable credentials",
			run: func(t *testing.T) error {
				t.Helper()

				path := filepath.Join(t.TempDir(), "creds.json")
				writeFile(t, path, "{}")

				_, err := googleoauth.LoadClient(path)

				return err
			},
			want: googleoauth.ErrNoCredentials,
		},
	}
}

// beginSignInCases pins the BeginSignIn failures.
func beginSignInCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "BeginSignIn without scopes",
			run: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t))
				store, _ := newStore(t)

				_, err := client.BeginSignIn(
					t.Context(),
					store,
					googleoauth.SignInOptions{CallbackURL: "http://localhost:8080"},
				)

				return err
			},
			want: googleoauth.ErrNoScopes,
		},
		{
			name: "BeginSignIn with no redirect available",
			run: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t))
				store, _ := newStore(t)

				_, err := client.BeginSignIn(t.Context(), store, signOpts(""))

				return err
			},
			want: googleoauth.ErrNoRedirectURI,
		},
		{
			name: "BeginSignIn record write refused",
			run: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")

				_, err := client.BeginSignIn(t.Context(), failingSignInStore{}, signOpts(""))

				return err
			},
			want: googleoauth.ErrStoreWrite,
		},
	}
}

// parseRedirectCases pins the ParseRedirect failures.
func parseRedirectCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "ParseRedirect without a code",
			run: func(t *testing.T) error {
				t.Helper()

				_, _, err := googleoauth.ParseRedirect("https://cb.example.com/x?state=abc")

				return err
			},
			want: googleoauth.ErrRedirectNoCode,
		},
		{
			name: "ParseRedirect without a state",
			run: func(t *testing.T) error {
				t.Helper()

				_, _, err := googleoauth.ParseRedirect("https://cb.example.com/x?code=4%2F0A")

				return err
			},
			want: googleoauth.ErrRedirectNoState,
		},
	}
}

// completeSignInCases pins the sign-in completion failures.
func completeSignInCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "CompleteSignInWithCode on a stale state",
			run: func(t *testing.T) error {
				t.Helper()

				_, bound := beginBoundSignin(t, "http://localhost")

				return bound.client.CompleteSignInWithCode(t.Context(), bound.store, bound.code, "the-forged-state")
			},
			want: googleoauth.ErrStaleSignIn,
		},
		{
			name: "CompleteSignInWithCode on a missing record",
			run: func(t *testing.T) error {
				t.Helper()

				_, bound := beginBoundSignin(t, "http://localhost")

				if err := bound.store.ClearSignIn(t.Context()); err != nil {
					t.Fatalf("ClearSignIn failed: %v", err)
				}

				return bound.client.CompleteSignInWithCode(t.Context(), bound.store, bound.code, bound.signin.State)
			},
			want: googleoauth.ErrNoSignIn,
		},
		{
			name: "CompleteSignInWithCode on a corrupt record",
			run: func(t *testing.T) error {
				t.Helper()

				_, bound := beginBoundSignin(t, "http://localhost")
				writeFile(t, bound.recordPath, "{not json")

				return bound.client.CompleteSignInWithCode(t.Context(), bound.store, bound.code, bound.signin.State)
			},
			want: googleoauth.ErrNoSignIn,
		},
		{
			name: "CompleteSignInWithCode on an exchange Google refuses",
			run: func(t *testing.T) error {
				t.Helper()

				_, bound := beginBoundSignin(t, "http://localhost")

				return bound.client.CompleteSignInWithCode(
					t.Context(),
					bound.store,
					"never-bound-code",
					bound.signin.State,
				)
			},
			want: googleoauth.ErrExchange,
		},
		{
			name: "CompleteSignInWithCode without a refresh token",
			run: func(t *testing.T) error {
				t.Helper()

				server, bound := beginBoundSignin(t, "http://localhost")
				server.WithholdRefreshToken()

				return bound.client.CompleteSignInWithCode(t.Context(), bound.store, bound.code, bound.signin.State)
			},
			want: googleoauth.ErrNoRefreshToken,
		},
		{
			name: "CompleteSignInWithCode grant save refused",
			run: func(t *testing.T) error {
				t.Helper()

				_, bound := beginBoundSignin(t, "http://localhost")

				return bound.client.CompleteSignInWithCode(t.Context(),
					failingGrantStore{FileStore: bound.store}, bound.code, bound.signin.State)
			},
			want: googleoauth.ErrStoreWrite,
		},
	}
}
