package googleoauth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"fmt"
	"net/url"

	"golang.org/x/oauth2"
)

// stateEntropy is the entropy of a sign-in state token, hex encoded to 64
// characters.
const stateEntropy = 32

// noScopesHint names the fix for a sign-in asked for without scopes.
const noScopesHint = "set the scopes on SignInOptions.Scopes"

// noRedirectHint names the fix for a sign-in that has no redirect URI at
// all: no automatic callback applies and the client file registers none.
const noRedirectHint = "register http://localhost for a Desktop client in the Cloud Console"

// SignInOptions carries what a sign-in needs beyond the client: the scopes
// to ask consent for, the URL the browser may return to, and an optional
// login hint that prefills Google's account chooser.
type SignInOptions struct {
	// Scopes are the OAuth scopes consent is asked for, for example
	// "https://www.googleapis.com/auth/gmail.modify".
	Scopes []string

	// CallbackURL is the address the browser may return to; "" starts the
	// paste flow, where the operator pastes the redirect address instead.
	CallbackURL string

	// LoginHint prefills the account chooser with an account address when
	// it is set.
	LoginHint string
}

// SignIn is one minted sign-in: the authorization URL to open in a browser,
// the state that ties the redirect address to this sign-in, and the redirect
// URI Google was asked for.
type SignIn struct {
	// AuthURL is the authorization URL to open in a browser.
	AuthURL string

	// State ties the redirect address to this sign-in.
	State string

	// CallbackURL is the redirect URI Google was asked for; "" means the
	// operator pastes the redirect address and the client's default
	// redirect applies at completion.
	CallbackURL string
}

// BeginSignIn mints a sign-in: it persists a fresh state and PKCE verifier
// as the store's sign-in record and returns the authorization URL to open in
// a browser. The URL asks for offline access and a forced consent screen, so
// the completion receives a refreshable grant. A zero client is refused, an
// empty scope list is refused, and a sign-in with no redirect anywhere (no
// automatic callback and no registered default) is refused with the fix
// named.
func (c Client) BeginSignIn(ctx context.Context, store Store, opts SignInOptions) (SignIn, error) {
	if c.id == "" {
		return SignIn{}, errZeroClient
	}

	if store == nil {
		return SignIn{}, errNilStore
	}

	if len(opts.Scopes) == 0 {
		return SignIn{}, fmt.Errorf("%w: %s", ErrNoScopes, noScopesHint)
	}

	redirect, err := c.signInRedirect(opts.CallbackURL)
	if err != nil {
		return SignIn{}, err
	}

	state := generateState()

	verifier := oauth2.GenerateVerifier()

	// An empty redirect keeps the frozen record format: the client's
	// default redirect applies when the code is exchanged.
	record := SignInRecord{State: state, Verifier: verifier, RedirectURI: redirect}
	if err := store.SaveSignIn(ctx, record); err != nil {
		return SignIn{}, fmt.Errorf("%w: save sign-in record: %w", ErrStoreWrite, err)
	}

	return SignIn{AuthURL: c.authURL(redirect, opts, state, verifier), State: state, CallbackURL: redirect}, nil
}

// signInRedirect picks the redirect Google may send the browser back to, or
// refuses the sign-in when no automatic callback applies and the client file
// registers no default redirect.
func (c Client) signInRedirect(callbackURL string) (string, error) {
	redirect := c.CallbackFor(callbackURL)
	if redirect == "" && len(c.redirects) == 0 {
		return "", fmt.Errorf("%w: %s", ErrNoRedirectURI, noRedirectHint)
	}

	return redirect, nil
}

// authURL builds the authorization URL for a minted sign-in: offline access,
// a forced consent screen, the PKCE S256 challenge and, when set, the login
// hint.
func (c Client) authURL(redirect string, opts SignInOptions, state, verifier string) string {
	options := []oauth2.AuthCodeOption{
		oauth2.AccessTypeOffline,
		oauth2.ApprovalForce,
		oauth2.S256ChallengeOption(verifier),
	}

	if opts.LoginHint != "" {
		options = append(options, oauth2.SetAuthURLParam("login_hint", opts.LoginHint))
	}

	return c.config(redirect, opts.Scopes).AuthCodeURL(state, options...)
}

// generateState returns a fresh sign-in state: 32 random bytes from
// crypto/rand, hex encoded. rand.Read never returns an error (it crashes the
// program when the system's random source fails), so the state has no failure
// to carry.
func generateState() string {
	var buf [stateEntropy]byte

	_, _ = rand.Read(buf[:])

	return hex.EncodeToString(buf[:])
}

// MatchesSignIn reports whether state matches the stored sign-in record,
// compared in constant time. An empty state, a nil store and an unreadable
// record all report false: nothing matches a sign-in that is not in flight.
func MatchesSignIn(ctx context.Context, store Store, state string) bool {
	if state == "" || store == nil {
		return false
	}

	record, err := store.LoadSignIn(ctx)
	if err != nil {
		return false
	}

	return subtle.ConstantTimeCompare([]byte(record.State), []byte(state)) == 1
}

// ParseRedirect extracts the authorization code and state from the redirect
// address Google sent the browser to: a full URL or a bare query string,
// with percent escaped values decoded. An address without a code or state, or
// one that cannot be parsed, is a sentinel error that names the whole
// address.
func ParseRedirect(redirectURL string) (string, string, error) {
	parsed, err := url.Parse(redirectURL)
	if err != nil {
		return "", "", fmt.Errorf("%w: %s: %w", ErrRedirectNoCode, redirectURL, err)
	}

	code := parsed.Query().Get("code")
	if code == "" {
		return "", "", fmt.Errorf("%w: %s", ErrRedirectNoCode, redirectURL)
	}

	state := parsed.Query().Get("state")
	if state == "" {
		return "", "", fmt.Errorf("%w: %s", ErrRedirectNoState, redirectURL)
	}

	return code, state, nil
}

// CompleteSignIn consumes the in-flight sign-in the store holds and saves
// the grant, using the redirect address Google sent the browser to.
func (c Client) CompleteSignIn(ctx context.Context, store Store, redirectURL string) error {
	code, state, err := ParseRedirect(redirectURL)
	if err != nil {
		return err
	}

	return c.CompleteSignInWithCode(ctx, store, code, state)
}

// CompleteSignInWithCode exchanges the authorization code for a grant and
// saves it through the store, consuming the sign-in record. The record must
// match state: a stale or forged state is refused and leaves the record in
// place, so the in-flight sign-in survives, while a matching state has the
// record cleared no matter how the exchange ends.
func (c Client) CompleteSignInWithCode(ctx context.Context, store Store, code, state string) error {
	if store == nil {
		return errNilStore
	}

	record, err := store.LoadSignIn(ctx)
	if err != nil {
		//nolint:wrapcheck // the store's error already carries ErrNoSignIn and its cause; returned as is
		return err
	}

	if subtle.ConstantTimeCompare([]byte(record.State), []byte(state)) != 1 {
		return ErrStaleSignIn
	}

	// The record is consumed once the state matches; a forged redirect
	// (an empty state never matches) cannot reach this line. The cleanup
	// survives a caller context that ends mid-exchange.
	defer func() { _ = store.ClearSignIn(context.WithoutCancel(ctx)) }()

	token, err := c.exchangeCode(ctx, record, code)
	if err != nil {
		return err
	}

	return saveNewGrant(ctx, store, token)
}

// saveNewGrant stores the exchanged token as the grant, refusing a token
// without a refresh token: a grant that cannot renew itself dies within the
// hour, and storing it would replace a working grant with a dead one.
func saveNewGrant(ctx context.Context, store Store, token *oauth2.Token) error {
	if token.RefreshToken == "" {
		return ErrNoRefreshToken
	}

	if err := store.SaveGrant(ctx, token); err != nil {
		return fmt.Errorf("%w: save grant: %w", ErrStoreWrite, err)
	}

	return nil
}

// exchangeCode trades the authorization code for a token through the redirect
// the record keeps ("" applies the client's default redirect) and carries the
// record's PKCE verifier when it has one: a legacy bare-state record has none
// and exchanges without it.
func (c Client) exchangeCode(ctx context.Context, record SignInRecord, code string) (*oauth2.Token, error) {
	var options []oauth2.AuthCodeOption

	if record.Verifier != "" {
		options = append(options, oauth2.VerifierOption(record.Verifier))
	}

	token, err := c.config(record.RedirectURI, nil).Exchange(ctx, code, options...)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrExchange, err)
	}

	return token, nil
}
