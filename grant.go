package googleoauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"

	"golang.org/x/oauth2"
)

// Grant is a loaded authorization grant: its token source refreshes
// expired access tokens through Google and persists every changed token
// back through the store the grant was loaded from. A zero Grant
// (LoadGrant never ran) carries no source: TokenSource and HTTPClient
// return nil for it.
type Grant struct {
	// OnPersistFailure is called when a refreshed token cannot be
	// persisted, with an error wrapping ErrStoreWrite and keeping the
	// store's cause. nil by default: nothing happens, the call still
	// succeeds. Read once when TokenSource or HTTPClient is called.
	OnPersistFailure func(error)

	// source is the single persisting token source that TokenSource and
	// HTTPClient share.
	source *persistingTokenSource
}

// LoadGrant loads the stored grant through store and returns it as a
// Grant whose TokenSource and HTTPClient refresh and persist it. A zero
// Client is ErrNoCredentials; a store that holds no readable grant is
// ErrNoGrant with the cause kept (a missing grant file also answers
// fs.ErrNotExist).
func (c Client) LoadGrant(ctx context.Context, store Store) (Grant, error) {
	if c.id == "" {
		return Grant{}, errZeroClient
	}

	if store == nil {
		return Grant{}, errNilStore
	}

	token, err := loadStoredGrant(ctx, store)
	if err != nil {
		return Grant{}, err
	}

	persisting := &persistingTokenSource{
		source: c.config("", nil).TokenSource(ctx, token),
		save:   grantSaver(ctx, store),
		base:   contextTransport(ctx),
		hook:   nil,
		last:   token,
		mu:     sync.Mutex{},
	}

	return Grant{OnPersistFailure: nil, source: persisting}, nil
}

// loadStoredGrant reads the grant from store. A store error that does not
// wrap ErrNoGrant is wrapped so it does, and a nil token with a nil error
// is ErrNoGrant too.
func loadStoredGrant(ctx context.Context, store Store) (*oauth2.Token, error) {
	token, err := store.LoadGrant(ctx)
	if err != nil {
		if errors.Is(err, ErrNoGrant) {
			return nil, err //nolint:wrapcheck // the brief passes a stored ErrNoGrant through unchanged
		}

		return nil, fmt.Errorf("%w: %w", ErrNoGrant, err)
	}

	if token == nil {
		return nil, ErrNoGrant
	}

	return token, nil
}

// grantSaver returns the closure that persists tokens through store. The
// closure carries the grant's context with its cancellation removed, so a
// finished or canceled caller never loses the persist of a refresh; the
// context is captured here, not stored in a struct field.
func grantSaver(ctx context.Context, store Store) func(*oauth2.Token) error {
	return func(token *oauth2.Token) error {
		return store.SaveGrant(context.WithoutCancel(ctx), token)
	}
}

// contextTransport returns the accessor for the transport of the
// *http.Client the context carries under oauth2.HTTPClient, or nil when
// it carries none. This is x/oauth2's own seam: consumers inject fake
// servers, timeouts and proxies through it.
func contextTransport(ctx context.Context) func() http.RoundTripper {
	return func() http.RoundTripper {
		client, ok := ctx.Value(oauth2.HTTPClient).(*http.Client)
		if !ok || client == nil {
			return nil
		}

		return client.Transport
	}
}

// TokenSource returns the grant's persisting token source, the same
// source HTTPClient installs on its transport: Token refreshes expired
// access tokens through Google, reports a refresh answered with
// invalid_grant as ErrGrantRevoked, and persists every changed token
// through the store. A zero Grant returns nil.
//
//nolint:ireturn // the persisting source is deliberately returned as the TokenSource seam
func (g Grant) TokenSource() oauth2.TokenSource {
	source := g.hookedSource()
	if source == nil {
		return nil
	}

	return source
}

// HTTPClient returns an *http.Client whose transport adds the grant's
// access token to every outgoing request and shares the persisting token
// source with TokenSource. The base transport is base, except that a
// context carrying oauth2.HTTPClient (a *http.Client) contributes that
// client's transport instead, mirroring oauth2.NewClient. A zero Grant
// returns nil.
func (g Grant) HTTPClient(base http.RoundTripper) *http.Client {
	source := g.hookedSource()
	if source == nil {
		return nil
	}

	return &http.Client{
		Transport: &oauth2.Transport{
			Source: source,
			Base:   source.requestBase(base),
		},
	}
}

// hookedSource returns the grant's persisting source with the current
// OnPersistFailure hook installed, so both accessors hand out the same
// source remembering the same hook. A zero Grant answers nil.
func (g Grant) hookedSource() *persistingTokenSource {
	if g.source == nil {
		return nil
	}

	g.source.setHook(g.OnPersistFailure)

	return g.source
}

// persistingTokenSource refreshes tokens through the wrapped x/oauth2
// source and persists every changed token through save. A failed persist
// reaches the hook and never aborts the call.
type persistingTokenSource struct {
	source oauth2.TokenSource
	save   func(*oauth2.Token) error
	base   func() http.RoundTripper
	hook   func(error)
	last   *oauth2.Token
	mu     sync.Mutex
}

// requestBase picks the transport under the oauth2.Transport: the
// transport of the context's HTTP client when the grant's context carries
// one, else the base argument (nil leaves the default transport to
// oauth2.Transport).
func (s *persistingTokenSource) requestBase(base http.RoundTripper) http.RoundTripper {
	if fromContext := s.base(); fromContext != nil {
		return fromContext
	}

	return base
}

// setHook stores the persist-failure hook, read once when TokenSource or
// HTTPClient hands the source out.
func (s *persistingTokenSource) setHook(hook func(error)) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.hook = hook
}

// Token returns the current token under the mutex: a cached one while it
// stays valid, a refreshed one after it expired. Every token that differs
// from the last one PERSISTED is saved, so a failed save is retried on the
// next call until the store accepts it; the call itself never fails because
// of the store.
func (s *persistingTokenSource) Token() (*oauth2.Token, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	token, err := s.source.Token()
	if err != nil {
		return nil, classifyRefreshError(err)
	}

	if !s.changed(token) {
		return token, nil
	}

	if err := s.save(token); err != nil {
		s.reportPersistFailure(err)

		return token, nil
	}

	s.last = token

	return token, nil
}

// reportPersistFailure hands a failed save to the hook as ErrStoreWrite with
// the store's cause kept. Without a hook nothing happens.
func (s *persistingTokenSource) reportPersistFailure(cause error) {
	if s.hook != nil {
		s.hook(fmt.Errorf("%w: save grant: %w", ErrStoreWrite, cause))
	}
}

// changed reports whether token differs from the last token seen: its
// access token, refresh token or expiry moved.
func (s *persistingTokenSource) changed(token *oauth2.Token) bool {
	return s.last == nil ||
		token.AccessToken != s.last.AccessToken ||
		token.RefreshToken != s.last.RefreshToken ||
		!token.Expiry.Equal(s.last.Expiry)
}

// The fixes for the two ways Google refuses a refresh, named in the error.
const (
	// revokedHint names the fix for a dead grant.
	revokedHint = "a fresh sign-in restores it (a Desktop client's consent expires after 7 days " +
		"while the app is in Testing status)"

	// rejectedHint names the fix for a client Google refuses.
	rejectedHint = "check the OAuth client in the Cloud Console"
)

// classifyRefreshError marks a refresh by what Google answered: invalid_grant
// is ErrGrantRevoked, invalid_client and unauthorized_client are
// ErrClientRejected, and the RetrieveError cause is kept. Every other error
// is returned unchanged: network failures and slow_down are neither, and a
// caller may retry them.
func classifyRefreshError(err error) error {
	retrieve, ok := errors.AsType[*oauth2.RetrieveError](err)
	if !ok {
		return err
	}

	switch retrieve.ErrorCode {
	case "invalid_grant":
		return fmt.Errorf("%w: %w; %s", ErrGrantRevoked, err, revokedHint)
	case "invalid_client", "unauthorized_client":
		return fmt.Errorf("%w: %w; %s", ErrClientRejected, err, rejectedHint)
	default:
		return err
	}
}
