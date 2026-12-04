package googleoauth_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
	"golang.org/x/oauth2"
)

// stubStore is a Store stub whose load and save answers a test fixes; the
// embedded interface covers the methods the grant path never reaches.
type stubStore struct {
	googleoauth.Store

	token   *oauth2.Token
	loadErr error
	saveErr error
}

func (s stubStore) LoadGrant(context.Context) (*oauth2.Token, error) { return s.token, s.loadErr }

func (s stubStore) SaveGrant(context.Context, *oauth2.Token) error { return s.saveErr }

// expiredSeed is an expired grant with a refresh token, so the first Token
// call must refresh instead of answering the cache.
func expiredSeed() *oauth2.Token {
	return &oauth2.Token{AccessToken: "stale", RefreshToken: "refresh-seed", Expiry: time.Now().Add(-time.Minute)}
}

// newGrant starts the fake Google, seeds seed (nil seeds nothing), loads it.
func newGrant(
	t *testing.T, ctx context.Context, seed *oauth2.Token,
) (*googletest.TokenServer, googleoauth.Client, googleoauth.Grant, string) {
	t.Helper()

	server := googletest.NewTokenServer(t)

	client, err := googleoauth.LoadClient(server.WriteCredentials(t, "http://localhost"))
	if err != nil {
		t.Fatalf("LoadClient: %v", err)
	}

	var grant googleoauth.Grant

	path := filepath.Join(t.TempDir(), "token.json")
	if seed != nil {
		if err := googleoauth.NewFileStore(path).SaveGrant(ctx, seed); err != nil {
			t.Fatalf("seed grant: %v", err)
		}

		grant, err = client.LoadGrant(ctx, googleoauth.NewFileStore(path))
		if err != nil {
			t.Fatalf("LoadGrant: %v", err)
		}
	}

	return server, client, grant, path
}

func TestLoadGrantMissing(t *testing.T) {
	t.Parallel()

	_, client, _, path := newGrant(t, context.Background(), nil)

	_, err := client.LoadGrant(context.Background(), googleoauth.NewFileStore(path))
	if !errors.Is(err, googleoauth.ErrNoGrant) || !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("LoadGrant error = %v, want ErrNoGrant with the fs.ErrNotExist cause", err)
	}
}

func TestLoadGrantZeroClient(t *testing.T) {
	t.Parallel()

	store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))

	_, err := (googleoauth.Client{}).LoadGrant(context.Background(), store)
	if !errors.Is(err, googleoauth.ErrNoCredentials) {
		t.Errorf("zero client LoadGrant error = %v, want ErrNoCredentials", err)
	}
}

func TestLoadGrantCustomStoreKeepsSentinel(t *testing.T) {
	t.Parallel()

	_, client, _, _ := newGrant(t, context.Background(), nil)

	_, err := client.LoadGrant(context.Background(), stubStore{loadErr: errBoom})
	if !errors.Is(err, googleoauth.ErrNoGrant) || !errors.Is(err, errBoom) {
		t.Errorf("LoadGrant error = %v, want ErrNoGrant keeping the store error", err)
	}
}

func TestTokenSourceRefreshesAndPersists(t *testing.T) {
	t.Parallel()

	server, _, grant, path := newGrant(t, context.Background(), expiredSeed())

	token, err := grant.TokenSource().Token()

	fresh := server.Issued()[0]
	refreshes := server.Refreshes()
	stored, storedErr := googleoauth.NewFileStore(path).LoadGrant(context.Background())

	if err != nil || token.AccessToken != fresh || storedErr != nil ||
		stored.AccessToken != fresh || stored.RefreshToken != "refresh-seed" ||
		len(refreshes) != 1 || refreshes[0].RefreshToken != "refresh-seed" {
		t.Fatalf("grant = (%v, %v), stored (%v, %v), refreshes %v", token, err, stored, storedErr, refreshes)
	}
}

func TestTokenSourceValidTokenWritesNothing(t *testing.T) {
	t.Parallel()

	cached := &oauth2.Token{AccessToken: "cached", Expiry: time.Now().Add(time.Hour)}

	want, wantErr := json.Marshal(cached)

	server, _, grant, path := newGrant(t, context.Background(), cached)

	before, beforeErr := os.Stat(path)
	if beforeErr != nil {
		t.Fatalf("stat seeded grant: %v", beforeErr)
	}

	if _, err := grant.TokenSource().Token(); err != nil {
		t.Fatalf("Token() failed: %v", err)
	}

	if refreshes := server.Refreshes(); len(refreshes) != 0 {
		t.Errorf("Refreshes() = %v, want none", refreshes)
	}

	afterBody, afterErr := os.ReadFile(path)

	after, afterStatErr := os.Stat(path)
	if afterErr != nil || afterStatErr != nil {
		t.Fatalf("reread grant: %v, %v", afterErr, afterStatErr)
	}

	if wantErr != nil || !bytes.Equal(want, afterBody) || !after.ModTime().Equal(before.ModTime()) {
		t.Error("the token file changed, want identical bytes and mtime")
	}
}

func TestTokenSourceRevoked(t *testing.T) {
	t.Parallel()

	server, _, grant, _ := newGrant(t, context.Background(), expiredSeed())

	server.Revoke()

	_, err := grant.TokenSource().Token()

	retrieve, retrieveOK := errors.AsType[*oauth2.RetrieveError](err)

	if err == nil || !errors.Is(err, googleoauth.ErrGrantRevoked) || !googleoauth.GrantRevoked(err) ||
		!retrieveOK || retrieve.ErrorCode != "invalid_grant" {
		t.Fatalf("Token() error = %v, want ErrGrantRevoked with an invalid_grant RetrieveError cause", err)
	}
}

func TestTokenSourceOtherErrorsAreNotRevoked(t *testing.T) {
	t.Parallel()

	for _, force := range []func(*googletest.TokenServer){
		func(s *googletest.TokenServer) { s.FailWith("slow_down") },
		func(s *googletest.TokenServer) { s.FailWith("invalid_client") },
		func(s *googletest.TokenServer) { s.HTTP.Close() },
	} {
		server, _, grant, _ := newGrant(t, context.Background(), expiredSeed())

		force(server)

		token, err := grant.TokenSource().Token()
		if err == nil || token != nil || googleoauth.GrantRevoked(err) {
			t.Errorf("Token() = (%v, %v), want a non-revoked error", token, err)
		}
	}
}

func TestTokenSourcePersistFailureCallsHookAndSucceeds(t *testing.T) {
	t.Parallel()

	_, client, _, _ := newGrant(t, context.Background(), nil)

	store := stubStore{token: expiredSeed(), saveErr: errBoom}

	hooked, hookedErr := client.LoadGrant(context.Background(), store)

	plain, plainErr := client.LoadGrant(context.Background(), store)
	if hookedErr != nil || plainErr != nil {
		t.Fatalf("LoadGrant errors = %v, %v, want none", hookedErr, plainErr)
	}

	failures := make(chan error, 1)

	hooked.OnPersistFailure = func(err error) { failures <- err }

	if _, err := hooked.TokenSource().Token(); err != nil {
		t.Errorf("Token() with hook = %v, want the fresh token without error", err)
	}

	if _, err := plain.TokenSource().Token(); err != nil {
		t.Errorf("Token() without hook = %v, want a token and no error", err)
	}

	if got := <-failures; !errors.Is(got, googleoauth.ErrStoreWrite) || !errors.Is(got, errBoom) {
		t.Errorf("hook error = %v, want ErrStoreWrite keeping the store error", got)
	}
}

func TestTokenSourceConcurrentRefresh(t *testing.T) {
	t.Parallel()

	server, _, grant, _ := newGrant(t, context.Background(), expiredSeed())

	group := &sync.WaitGroup{}

	for range 16 {
		group.Go(func() {
			if _, err := grant.TokenSource().Token(); err != nil {
				t.Errorf("concurrent Token() failed: %v", err)
			}
		})
	}

	group.Wait()

	if refreshes := server.Refreshes(); len(refreshes) != 1 {
		t.Errorf("%d refreshes recorded, want exactly one", len(refreshes))
	}
}
