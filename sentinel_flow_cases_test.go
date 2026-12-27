package googleoauth_test

// The second half of the one-sentinel walk: the grant load and refresh
// failures (the two transient seams among them) and the two run-flows.

import (
	"context"
	"path/filepath"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// loadGrantCases pins the LoadGrant failures.
func loadGrantCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "LoadGrant on a missing grant",
			run: func(t *testing.T) error {
				t.Helper()

				fixture := newGrant(t, context.Background(), nil)

				_, err := fixture.client.LoadGrant(t.Context(), googleoauth.NewFileStore(fixture.path))

				return err
			},
			want: googleoauth.ErrNoGrant,
		},
		{
			name: "LoadGrant on a zero client",
			run: func(t *testing.T) error {
				t.Helper()

				store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

				_, err := (googleoauth.Client{}).LoadGrant(t.Context(), store)

				return err
			},
			want: googleoauth.ErrNoCredentials,
		},
	}
}

// refreshCases pins the refresh failures: the two classes Google refuses
// with a sentinel, the two transient seams without one.
func refreshCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "a refresh Google answered invalid_grant",
			run: func(t *testing.T) error {
				t.Helper()

				fixture := newGrant(t, context.Background(), expiredSeed())
				fixture.server.Revoke()

				_, err := fixture.grant.TokenSource().Token()

				return err
			},
			want: googleoauth.ErrGrantRevoked,
		},
		{
			name: "a refresh Google answered invalid_client",
			run: func(t *testing.T) error {
				t.Helper()

				fixture := newGrant(t, context.Background(), expiredSeed())
				fixture.server.FailWith("invalid_client")

				_, err := fixture.grant.TokenSource().Token()

				return err
			},
			want: googleoauth.ErrClientRejected,
		},
		{
			name: "a refresh Google answered unauthorized_client",
			run: func(t *testing.T) error {
				t.Helper()

				fixture := newGrant(t, context.Background(), expiredSeed())
				fixture.server.FailWith("unauthorized_client")

				_, err := fixture.grant.TokenSource().Token()

				return err
			},
			want: googleoauth.ErrClientRejected,
		},
		{
			name: "a refresh Google answered slow_down",
			run: func(t *testing.T) error {
				t.Helper()

				fixture := newGrant(t, context.Background(), expiredSeed())
				fixture.server.FailWith("slow_down")

				_, err := fixture.grant.TokenSource().Token()

				return err
			},
			want: nil,
		},
		{
			name: "a refresh the network dropped",
			run: func(t *testing.T) error {
				t.Helper()

				fixture := newGrant(t, refreshContextRidesDroppedTransport(), expiredSeed())

				_, err := fixture.grant.TokenSource().Token()

				return err
			},
			want: nil,
		},
	}
}

// flowCases pins the two run-flows' own failures.
func flowCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "the loopback flow declined",
			run: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t))
				store, _ := newStore(t)
				out := &loopbackOut{}

				errc := make(chan error, 1)

				go func() { errc <- client.RunLoopbackSignIn(t.Context(), store, signOpts(""), out) }()

				_, issued := awaitAuthURL(t, out)
				browserGet(t, googletest.RedirectURL(issued, ""))

				return <-errc
			},
			want: googleoauth.ErrRedirectNoCode,
		},
		{
			name: "the loopback flow context ended",
			run: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t))
				store, _ := newStore(t)
				out := &loopbackOut{}

				ctx, cancel := context.WithCancel(t.Context())
				defer cancel()

				errc := make(chan error, 1)

				go func() { errc <- client.RunLoopbackSignIn(ctx, store, signOpts(""), out) }()

				awaitAuthURL(t, out)
				cancel()

				return <-errc
			},
			want: googleoauth.ErrLoopback,
		},
		{
			name: "the paste flow consent refused",
			run: func(t *testing.T) error {
				t.Helper()

				_, bound := beginBoundSignin(t, "http://localhost")

				line := "https://localhost/cb?error=access_denied&state=" + bound.signin.State

				return bound.client.RunPasteSignIn(t.Context(), bound.store, signOpts("http://localhost"),
					&loopbackOut{}, func() (string, error) { return line, nil })
			},
			want: googleoauth.ErrConsentRefused,
		},
		{
			name: "the paste flow print refused",
			run: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")
				store, _ := newStore(t)

				return client.RunPasteSignIn(t.Context(), store, signOpts(""), failingWriter{}, readNothing)
			},
			want: googleoauth.ErrPaste,
		},
		{
			name: "the paste flow context ended",
			run: func(t *testing.T) error {
				t.Helper()

				client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")
				store, _ := newStore(t)
				out := &loopbackOut{}

				ctx, cancel := context.WithCancel(t.Context())

				unblock := make(chan struct{})

				t.Cleanup(func() { close(unblock); cancel() })

				read := func() (string, error) {
					<-unblock

					return "", nil
				}

				errc := make(chan error, 1)

				go func() { errc <- client.RunPasteSignIn(ctx, store, signOpts(""), out, read) }()

				awaitOutput(t, out, pastePrompt)
				cancel()

				return <-errc
			},
			want: googleoauth.ErrPaste,
		},
	}
}
