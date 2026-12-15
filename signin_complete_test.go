package googleoauth_test

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/oauth2"

	googleoauth "github.com/larsartmann/go-google-oauth"
	"github.com/larsartmann/go-google-oauth/googletest"
)

// checkCompleteSuccess asserts the full dance's outcome: the grant saved
// with the fake's refresh token, the recorded exchange, the consumed record.
func checkCompleteSuccess(t *testing.T, server *googletest.TokenServer, bound boundSignin) {
	t.Helper()

	token, err := bound.store.LoadGrant(context.Background())
	if err != nil {
		t.Fatalf("LoadGrant failed: %v", err)
	}

	exchanges := server.Exchanges()
	if len(exchanges) != 1 {
		t.Fatalf("exchanges = %d, want exactly one", len(exchanges))
	}

	// The record keeps the paste flow's empty redirect, so the exchange
	// carries the client's default redirect.
	exchange := exchanges[0]
	if token.RefreshToken != "refresh-1" || exchange.Code != bound.code || exchange.Verifier != bound.verifier ||
		exchange.RedirectURI != "http://localhost" {
		t.Errorf(
			"token = %+v, exchange = %+v, want refresh-1 with code %q, verifier %q",
			token,
			exchange,
			bound.code,
			bound.verifier,
		)
	}

	assertMissing(t, bound.recordPath, true)
}

func TestCompleteSignInSuccess(t *testing.T) {
	t.Parallel()

	server, bound := beginBoundSignin(t, "http://localhost")

	err := bound.client.CompleteSignIn(
		context.Background(),
		bound.store,
		googletest.RedirectURL(bound.issued, bound.code),
	)
	if err != nil {
		t.Fatalf("CompleteSignIn failed: %v", err)
	}

	checkCompleteSuccess(t, server, bound)
}

func TestCompleteSignInInvalidState(t *testing.T) {
	t.Parallel()

	server, bound := beginBoundSignin(t, "http://localhost")

	err := bound.client.CompleteSignInWithCode(context.Background(), bound.store, bound.code, "another-state")
	if !errors.Is(err, googleoauth.ErrStaleSignIn) {
		t.Errorf("CompleteSignInWithCode error = %v, want errors.Is(%v)", err, googleoauth.ErrStaleSignIn)
	}

	assertMissing(t, bound.recordPath, false)

	if exchanges := server.Exchanges(); len(exchanges) != 0 {
		t.Errorf("exchanges = %d, want none", len(exchanges))
	}
}

func TestCompleteSignInNoRecord(t *testing.T) {
	t.Parallel()

	store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "token.json"))
	err := googleoauth.Client{}.CompleteSignIn(context.Background(), store, "http://localhost/?code=x&state=y")

	assertError(t, err, googleoauth.ErrNoSignIn, fs.ErrNotExist)
}

func TestCompleteSignInUnreadableRedirect(t *testing.T) {
	t.Parallel()

	server, bound := beginBoundSignin(t, "http://localhost")
	ctx := context.Background()
	// A redirect address that carries no code never reaches the record, so
	// the in-flight sign-in survives it.
	redirect := bound.issued.RedirectURI + "/?state=" + bound.signin.State

	err := bound.client.CompleteSignIn(ctx, bound.store, redirect)
	assertError(t, err, googleoauth.ErrRedirectNoCode, nil)
	assertMissing(t, bound.recordPath, false)

	if exchanges := server.Exchanges(); len(exchanges) != 0 {
		t.Errorf("exchanges = %+v, want none", exchanges)
	}
}

func TestCompleteSignInLegacyBareStateRecord(t *testing.T) {
	t.Parallel()

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, "http://localhost")
	tokenPath := filepath.Join(t.TempDir(), "token.json")
	store := googleoauth.NewFileStore(tokenPath)

	const state = "bare-legacy-state"
	writeFile(t, tokenPath+".state", state)

	code := server.BindCode("")

	if err := client.CompleteSignInWithCode(context.Background(), store, code, state); err != nil {
		t.Fatalf("CompleteSignInWithCode failed: %v", err)
	}

	if exchanges := server.Exchanges(); len(exchanges) != 1 || exchanges[0].Verifier != "" {
		t.Errorf("exchanges = %+v, want one legacy exchange without a verifier", exchanges)
	}
}

func TestCompleteSignInExchangeFailure(t *testing.T) {
	t.Parallel()

	_, bound := beginBoundSignin(t, "http://localhost")

	err := bound.client.CompleteSignInWithCode(
		context.Background(),
		bound.store,
		"never-bound-code",
		bound.signin.State,
	)
	assertError(t, err, googleoauth.ErrExchange, nil)

	retrieved, ok := errors.AsType[*oauth2.RetrieveError](err)
	if !ok {
		t.Fatalf("CompleteSignInWithCode error = %v, want a *oauth2.RetrieveError cause", err)
	}

	if retrieved.ErrorCode != "invalid_grant" {
		t.Errorf("error code = %q, want the fake's invalid_grant", retrieved.ErrorCode)
	}

	assertMissing(t, bound.recordPath, true)
	assertMissing(t, bound.tokenPath, true)
}

func TestCompleteSignInRefusesGrantWithoutRefreshToken(t *testing.T) {
	t.Parallel()

	server, bound := beginBoundSignin(t, "http://localhost")
	server.WithholdRefreshToken()

	err := bound.client.CompleteSignIn(
		context.Background(),
		bound.store,
		googletest.RedirectURL(bound.issued, bound.code),
	)
	assertError(t, err, googleoauth.ErrNoRefreshToken, nil)

	assertMissing(t, bound.tokenPath, true)
	assertMissing(t, bound.recordPath, true)
}

func TestCompleteSignInGrantWriteFailure(t *testing.T) {
	t.Parallel()

	_, bound := beginBoundSignin(t, "http://localhost")
	store := failingGrantStore{FileStore: bound.store}

	err := bound.client.CompleteSignInWithCode(context.Background(), store, bound.code, bound.signin.State)
	assertError(t, err, googleoauth.ErrStoreWrite, errBoom)
}

func TestCompleteSignInCorruptRecord(t *testing.T) {
	t.Parallel()

	tokenPath := filepath.Join(t.TempDir(), "token.json")
	store := googleoauth.NewFileStore(tokenPath)
	writeFile(t, tokenPath+".state", "{not json")

	err := googleoauth.Client{}.CompleteSignInWithCode(context.Background(), store, "some-code", "some-state")
	assertError(t, err, googleoauth.ErrNoSignIn, nil)

	if errors.Is(err, fs.ErrNotExist) {
		t.Errorf("CompleteSignInWithCode error = %v, want a cause other than fs.ErrNotExist", err)
	}
}

func TestCompleteSignInLeavesExistingGrantUntouchedWithoutRefreshToken(t *testing.T) {
	t.Parallel()

	_, bound := beginBoundSignin(t, "http://localhost")
	if err := bound.client.CompleteSignIn(
		context.Background(),
		bound.store,
		googletest.RedirectURL(bound.issued, bound.code),
	); err != nil {
		t.Fatalf("first sign-in: %v", err)
	}

	before, err := os.ReadFile(bound.tokenPath)
	if err != nil {
		t.Fatalf("read the stored grant: %v", err)
	}

	server := googletest.NewTokenServer(t)
	client := newSignClient(t, server, "http://localhost")
	store := googleoauth.NewFileStore(bound.tokenPath)
	signin := beginSign(t, client, store, signOpts(""))

	issued, err := googletest.ParseAuthURL(signin.AuthURL)
	if err != nil {
		t.Fatalf("ParseAuthURL: %v", err)
	}

	code := server.BindCode(issued.Challenge)
	server.WithholdRefreshToken()

	err = client.CompleteSignIn(
		context.Background(),
		store,
		googletest.RedirectURL(issued, code),
	)
	assertError(t, err, googleoauth.ErrNoRefreshToken, nil)

	after, err := os.ReadFile(bound.tokenPath)
	if err != nil {
		t.Fatalf("read the stored grant after the refusal: %v", err)
	}

	if !bytes.Equal(before, after) {
		t.Error("the stored grant changed when consent returned no refresh token; it must stay byte-identical")
	}

	assertMissing(t, bound.tokenPath+".state", true)
}
