package googleoauth_test

// The loopback receiver's second-redirect guard: a browser retry or a second
// tab is answered, never parked on a channel nobody reads any more.

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// gatedStore passes the sign-in record through to a real FileStore but parks
// the grant save until release, so a test can reach the loopback receiver
// while its flow is stuck mid-completion.
type gatedStore struct {
	googleoauth.FileStore

	exchangeSaved chan struct{}
	release       chan struct{}
}

func (s *gatedStore) SaveGrant(ctx context.Context, token *oauth2.Token) error {
	s.exchangeSaved <- struct{}{}

	<-s.release

	return s.FileStore.SaveGrant(ctx, token)
}

func TestRunLoopbackSignInSecondRedirectAnsweredNotParked(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)

	client := newSignClient(t, server)

	fileStore, tokenPath := newStore(t)

	gated := &gatedStore{
		FileStore:     fileStore,
		exchangeSaved: make(chan struct{}, 1),
		release:       make(chan struct{}),
	}

	out := &loopbackOut{}

	errc := make(chan error, 1)

	go func() { errc <- client.RunLoopbackSignIn(t.Context(), gated, signOpts(""), out) }()

	_, issued := awaitAuthURL(t, out)

	code := server.BindCode(issued.Challenge)

	redirect := googletest.RedirectURL(issued, code)

	status, page := browserGet(t, redirect)
	if status != http.StatusOK || !strings.Contains(page, "Access granted") {
		t.Errorf("first redirect answer = %d %q, want 200 with the granted page", status, page)
	}

	select {
	case <-gated.exchangeSaved:
	case <-time.After(10 * time.Second):
		t.Fatalf("the flow never reached the grant save")
	}

	for round := 2; round <= 3; round++ {
		status, page = boundedGet(t, redirect, 2*time.Second)
		if status != http.StatusOK || !strings.Contains(page, "Access granted") {
			t.Errorf("redirect %d answer = %d %q, want 200 with the granted page, not a park", round, status, page)
		}
	}

	close(gated.release)

	if err := <-errc; err != nil {
		t.Fatalf("RunLoopbackSignIn failed: %v", err)
	}

	assertMissing(t, tokenPath+".state", true)
}

// boundedGet follows redirectURL as the browser would, with the request
// bound by a context of bound, so a handler that parks fails the test
// instead of hanging it.
func boundedGet(t *testing.T, redirectURL string, bound time.Duration) (int, string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), bound)

	defer cancel()

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, redirectURL, nil)
	if err != nil {
		t.Fatalf("build request %s: %v", redirectURL, err)
	}

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET %s: %v", redirectURL, err)
	}

	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read the answer from %s: %v", redirectURL, err)
	}

	return response.StatusCode, string(body)
}
