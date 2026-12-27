package googleoauth_test

// The one-sentinel contract: every failure of a flow carries exactly one
// package sentinel, and the two seams that answer without one stay without
// one. The walk below drives every flow into a failure and counts the
// exported sentinels its error matches; a second sentinel in any join fails
// the walk. The sentinel set is cross-checked against errors.go, so a new
// sentinel cannot enter the package without joining this walk.

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// packageSentinels is the exported sentinel set the contract counts, in the
// order errors.go declares them.
func packageSentinels() []error {
	return []error{
		googleoauth.ErrCredentialsLoad,
		googleoauth.ErrNoCredentials,
		googleoauth.ErrNoScopes,
		googleoauth.ErrNoRedirectURI,
		googleoauth.ErrLoopback,
		googleoauth.ErrPaste,
		googleoauth.ErrNoGrant,
		googleoauth.ErrGrantRevoked,
		googleoauth.ErrClientRejected,
		googleoauth.ErrExchange,
		googleoauth.ErrStoreWrite,
		googleoauth.ErrNoRefreshToken,
		googleoauth.ErrNoSignIn,
		googleoauth.ErrStaleSignIn,
		googleoauth.ErrRedirectNoCode,
		googleoauth.ErrRedirectNoState,
		googleoauth.ErrConsentRefused,
	}
}

// TestSentinelSetCoversErrorsGo fails when a sentinel is declared in
// errors.go but missed in packageSentinels: every exported sentinel joins
// the one-sentinel walk.
func TestSentinelSetCoversErrorsGo(t *testing.T) {
	t.Parallel()

	src, err := os.ReadFile("errors.go")
	if err != nil {
		t.Fatalf("read errors.go: %v", err)
	}

	declared := regexp.MustCompile(`(?m)^\t(Err[A-Z][A-Za-z]*) = errors\.New\(`).FindAllStringSubmatch(string(src), -1)

	if len(declared) != len(packageSentinels()) {
		t.Errorf("errors.go declares %d sentinels but the contract walk carries %d; "+
			"add every new sentinel to packageSentinels", len(declared), len(packageSentinels()))
	}
}

// matchingSentinels returns the exported sentinels err matches.
func matchingSentinels(err error) []error {
	matched := []error{}

	for _, sentinel := range packageSentinels() {
		if errors.Is(err, sentinel) {
			matched = append(matched, sentinel)
		}
	}

	return matched
}

// sentinelNames renders matched sentinels for a failure message.
func sentinelNames(matched []error) string {
	names := make([]string, 0, len(matched))

	for _, sentinel := range matched {
		names = append(names, sentinel.Error())
	}

	return strings.Join(names, ", ")
}

// droppedTransport is a transport whose every request fails with a network
// error, the shape of a refresh the network dropped.
type droppedTransport struct{}

func (droppedTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("dial tcp: connection refused")
}

// sentinelCase pins one failure of a flow: want is the one sentinel the
// failure must carry, nil for the seams that answer without one.
type sentinelCase struct {
	name string
	run  func(t *testing.T) error
	want error
}

// sentinelCases walks every flow's failure, the two zero-sentinel seams
// among them.
func sentinelCases() []sentinelCase {
	return []sentinelCase{
		{
			name: "LoadClient on a missing file",
			run: func(t *testing.T) error {
				_, err := googleoauth.LoadClient(filepath.Join(t.TempDir(), "absent.json"))

				return err
			},
			want: googleoauth.ErrCredentialsLoad,
		},
		{
			name: "LoadClient on an undecodable file",
			run: func(t *testing.T) error {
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
				path := filepath.Join(t.TempDir(), "creds.json")
				writeFile(t, path, "{}")

				_, err := googleoauth.LoadClient(path)

				return err
			},
			want: googleoauth.ErrNoCredentials,
		},
		{
			name: "BeginSignIn without scopes",
			run: func(t *testing.T) error {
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
				client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")

				_, err := client.BeginSignIn(t.Context(), failingSignInStore{}, signOpts(""))

				return err
			},
			want: googleoauth.ErrStoreWrite,
		},
		{
			name: "ParseRedirect without a code",
			run: func(*testing.T) error {
				_, _, err := googleoauth.ParseRedirect("https://cb.example.com/x?state=abc")

				return err
			},
			want: googleoauth.ErrRedirectNoCode,
		},
		{
			name: "ParseRedirect without a state",
			run: func(*testing.T) error {
				_, _, err := googleoauth.ParseRedirect("https://cb.example.com/x?code=4%2F0A")

				return err
			},
			want: googleoauth.ErrRedirectNoState,
		},
		{
			name: "CompleteSignInWithCode on a stale state",
			run: func(t *testing.T) error {
				_, bound := beginBoundSignin(t, "http://localhost")

				return bound.client.CompleteSignInWithCode(t.Context(), bound.store, bound.code, "the-forged-state")
			},
			want: googleoauth.ErrStaleSignIn,
		},
		{
			name: "CompleteSignInWithCode on a missing record",
			run: func(t *testing.T) error {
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
				_, bound := beginBoundSignin(t, "http://localhost")
				writeFile(t, bound.recordPath, "{not json")

				return bound.client.CompleteSignInWithCode(t.Context(), bound.store, bound.code, bound.signin.State)
			},
			want: googleoauth.ErrNoSignIn,
		},
		{
			name: "CompleteSignInWithCode on an exchange Google refuses",
			run: func(t *testing.T) error {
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
				server, bound := beginBoundSignin(t, "http://localhost")
				server.WithholdRefreshToken()

				return bound.client.CompleteSignInWithCode(t.Context(), bound.store, bound.code, bound.signin.State)
			},
			want: googleoauth.ErrNoRefreshToken,
		},
		{
			name: "CompleteSignInWithCode grant save refused",
			run: func(t *testing.T) error {
				_, bound := beginBoundSignin(t, "http://localhost")

				return bound.client.CompleteSignInWithCode(t.Context(),
					failingGrantStore{FileStore: bound.store}, bound.code, bound.signin.State)
			},
			want: googleoauth.ErrStoreWrite,
		},
		{
			name: "LoadGrant on a missing grant",
			run: func(t *testing.T) error {
				fixture := newGrant(t, context.Background(), nil)

				_, err := fixture.client.LoadGrant(t.Context(), googleoauth.NewFileStore(fixture.path))

				return err
			},
			want: googleoauth.ErrNoGrant,
		},
		{
			name: "LoadGrant on a zero client",
			run: func(t *testing.T) error {
				store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

				_, err := (googleoauth.Client{}).LoadGrant(t.Context(), store)

				return err
			},
			want: googleoauth.ErrNoCredentials,
		},
		{
			name: "a refresh Google answered invalid_grant",
			run: func(t *testing.T) error {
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
				ctx := context.WithValue(context.Background(), oauth2.HTTPClient,
					&http.Client{Transport: droppedTransport{}})

				fixture := newGrant(t, ctx, expiredSeed())

				_, err := fixture.grant.TokenSource().Token()

				return err
			},
			want: nil,
		},
		{
			name: "the loopback flow declined",
			run: func(t *testing.T) error {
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
				client := newSignClient(t, googletest.NewTokenServer(t), "http://localhost")
				store, _ := newStore(t)

				return client.RunPasteSignIn(t.Context(), store, signOpts(""), failingWriter{}, readNothing)
			},
			want: googleoauth.ErrPaste,
		},
		{
			name: "the paste flow context ended",
			run: func(t *testing.T) error {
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

// TestEveryFlowFailureCarriesExactlyOneSentinel walks the flows and pins the
// one-sentinel contract over each failure, the zero-sentinel seams among
// them.
func TestEveryFlowFailureCarriesExactlyOneSentinel(t *testing.T) {
	t.Parallel()

	for _, tt := range sentinelCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.run(t)
			if err == nil {
				t.Fatal("the flow succeeded, want a failure")
			}

			matched := matchingSentinels(err)

			if tt.want == nil {
				if len(matched) != 0 {
					t.Fatalf(
						"error %v carries %v, want no sentinel: the seam answers without one",
						err,
						sentinelNames(matched),
					)
				}

				return
			}

			if len(matched) != 1 || !errors.Is(err, tt.want) {
				t.Fatalf("error %v carries %v, want exactly the one sentinel %v", err, sentinelNames(matched), tt.want)
			}
		})
	}
}
