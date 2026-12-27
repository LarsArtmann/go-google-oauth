package googleoauth_test

import (
	"context"
	"errors"
	"io"
	"strings"
	"sync/atomic"
	"testing"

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
