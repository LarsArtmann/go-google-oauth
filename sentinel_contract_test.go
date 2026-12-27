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
	"regexp"
	"strings"
	"testing"

	googleoauth "github.com/larsartmann/go-google-oauth"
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

// refreshContextRidesDroppedTransport is a context whose transport drops
// every request, so a refresh on it fails like a network outage.
func refreshContextRidesDroppedTransport() context.Context {
	return context.WithValue(context.Background(), oauth2.HTTPClient,
		&http.Client{Transport: droppedTransport{}})
}

// sentinelCase pins one failure of a flow: want is the one sentinel the
// failure must carry, nil for the seams that answer without one.
type sentinelCase struct {
	name string
	run  func(t *testing.T) error
	want error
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
