package googleoauth_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// nilStoreCase pins one entry point's answer to a nil Store: an error whose
// text names the nil store, never a panic.
type nilStoreCase struct {
	name string
	call func(client googleoauth.Client) error
}

// nilStoreCases builds the nil-store table for every entry point that takes
// a Store.
func nilStoreCases() []nilStoreCase {
	return []nilStoreCase{
		{
			name: "BeginSignIn",
			call: func(client googleoauth.Client) error {
				_, err := client.BeginSignIn(context.Background(), nil, signOpts(""))

				return err
			},
		},
		{
			name: "CompleteSignInWithCode",
			call: func(client googleoauth.Client) error {
				return client.CompleteSignInWithCode(context.Background(), nil, "some-code", "some-state")
			},
		},
		{
			name: "LoadGrant",
			call: func(client googleoauth.Client) error {
				_, err := client.LoadGrant(context.Background(), nil)

				return err
			},
		},
		{
			name: "RunLoopbackSignIn",
			call: func(client googleoauth.Client) error {
				return client.RunLoopbackSignIn(context.Background(), nil, signOpts(""), io.Discard)
			},
		},
	}
}

func TestNilStoreIsAnErrorNeverAPanic(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t))

	for _, tt := range nilStoreCases() {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := tt.call(client)

			if err == nil || !strings.Contains(err.Error(), "store is nil") {
				t.Errorf("error = %v, want one whose text contains %q", err, "store is nil")
			}
		})
	}
}

func TestZeroGrantHandsOutNil(t *testing.T) {
	t.Parallel()

	var grant googleoauth.Grant

	if source := grant.TokenSource(); source != nil {
		t.Errorf("TokenSource = %v, want nil", source)
	}

	if client := grant.HTTPClient(nil); client != nil {
		t.Errorf("HTTPClient = %v, want nil", client)
	}
}

// flakyPersistStore is a Store stub whose SaveGrant fails the first two calls
// and succeeds afterwards; LoadGrant answers the seeded token.
type flakyPersistStore struct {
	token   *oauth2.Token
	writes  atomic.Int32
	failErr error
}

func (s *flakyPersistStore) LoadGrant(context.Context) (*oauth2.Token, error) {
	return s.token, nil
}

func (s *flakyPersistStore) SaveGrant(context.Context, *oauth2.Token) error {
	if s.writes.Add(1) <= 2 {
		return s.failErr
	}

	return nil
}

func (s *flakyPersistStore) LoadSignIn(context.Context) (googleoauth.SignInRecord, error) {
	return googleoauth.SignInRecord{}, googleoauth.ErrNoSignIn
}

func (s *flakyPersistStore) SaveSignIn(context.Context, googleoauth.SignInRecord) error { return nil }

func (s *flakyPersistStore) ClearSignIn(context.Context) error { return nil }

func TestFailedPersistIsRetried(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)

	client := newSignClient(t, server)

	store := &flakyPersistStore{token: expiredSeed(), failErr: errBoom}

	failures := make(chan error, 4)

	grant, err := client.LoadGrant(context.Background(), store)
	if err != nil {
		t.Fatalf("LoadGrant failed: %v", err)
	}

	grant.OnPersistFailure = func(err error) { failures <- err }

	tokens := make([]string, 0, 3)

	for range 3 {
		token, err := grant.TokenSource().Token()
		if err != nil || token == nil {
			t.Fatalf("Token() = (%v, %v), want the fresh token without error", token, err)
		}

		tokens = append(tokens, token.AccessToken)
	}

	fresh := server.Issued()[0]

	for _, got := range tokens {
		if got != fresh {
			t.Errorf("Token() = %q, want the fresh %q", got, fresh)
		}
	}

	first := <-failures
	second := <-failures

	select {
	case extra := <-failures:
		t.Errorf("hook received a third error %v, want exactly two", extra)
	default:
	}

	for i, got := range []error{first, second} {
		if !errors.Is(got, googleoauth.ErrStoreWrite) || !errors.Is(got, errBoom) {
			t.Errorf("hook error %d = %v, want ErrStoreWrite keeping the store error", i+1, got)
		}
	}

	if writes := store.writes.Load(); writes != 3 {
		t.Errorf("SaveGrant ran %d times, want 3 (two failures, then the retried save)", writes)
	}
}

func TestFailedPersistWithoutHookDoesNotPanic(t *testing.T) {
	t.Parallel()

	client := newSignClient(t, googletest.NewTokenServer(t))

	store := &flakyPersistStore{token: expiredSeed(), failErr: errBoom}

	grant, err := client.LoadGrant(context.Background(), store)
	if err != nil {
		t.Fatalf("LoadGrant failed: %v", err)
	}

	for range 3 {
		if _, err := grant.TokenSource().Token(); err != nil {
			t.Errorf("Token() failed: %v", err)
		}
	}

	if writes := store.writes.Load(); writes != 3 {
		t.Errorf("SaveGrant ran %d times, want 3 (two failures, then the retried save)", writes)
	}
}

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
