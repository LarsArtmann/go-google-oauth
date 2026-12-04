package googleoauth

import "errors"

// Sentinel errors of the package. Test for them with errors.Is; when a
// sentinel has a cause, both travel together, wrapped with two %w verbs, so
// the cause stays inspectable.
var (
	// ErrNoCredentials reports no usable client credentials: the file holds
	// no installed or web entry, its client_id or client_secret is empty, or
	// the Client is zero.
	ErrNoCredentials = errors.New("googleoauth: no usable client credentials")

	// ErrNoScopes reports that a sign-in was requested without scopes.
	ErrNoScopes = errors.New("googleoauth: no scopes requested")

	// ErrNoRedirectURI reports that a sign-in has no redirect: the callback
	// URL qualifies for no automatic redirect and the credentials file
	// registers no default redirect URI.
	ErrNoRedirectURI = errors.New("googleoauth: no redirect URI available")

	// ErrNoGrant reports that the store holds no readable grant. The cause
	// (why the grant is unreadable) is kept.
	ErrNoGrant = errors.New("googleoauth: no stored grant")

	// ErrGrantRevoked reports that a token refresh answered invalid_grant:
	// the user or Google revoked the grant. The cause, an
	// *oauth2.RetrieveError, is kept.
	ErrGrantRevoked = errors.New("googleoauth: grant revoked")

	// ErrExchange reports that Google refused or could not finish the
	// authorization code exchange. The cause, an *oauth2.RetrieveError or a
	// transport error, is kept.
	ErrExchange = errors.New("googleoauth: authorization code exchange failed")

	// ErrStoreWrite reports that a Store write failed: the sign-in record in
	// BeginSignIn or the grant in CompleteSignIn. The cause, the store's
	// error, is kept.
	ErrStoreWrite = errors.New("googleoauth: store write failed")

	// ErrNoRefreshToken reports that Google returned a token without a
	// refresh token, so the grant cannot renew itself.
	ErrNoRefreshToken = errors.New("googleoauth: no refresh token issued")

	// ErrNoSignIn reports that the store holds no readable sign-in record.
	// The cause (why the record is unreadable) is kept.
	ErrNoSignIn = errors.New("googleoauth: no sign-in record")

	// ErrStaleSignIn reports that a redirect's state does not match the
	// stored sign-in record.
	ErrStaleSignIn = errors.New("googleoauth: stale sign-in state")

	// ErrRedirectNoCode reports that a redirect address carries no
	// authorization code.
	ErrRedirectNoCode = errors.New("googleoauth: redirect carries no code")

	// ErrRedirectNoState reports that a redirect address carries no state.
	ErrRedirectNoState = errors.New("googleoauth: redirect carries no state")
)

// errNilStore answers every entry point that receives a nil Store: a caller
// mistake is an error, never a nil dereference inside the library.
var errNilStore = errors.New("googleoauth: store is nil")

// GrantRevoked reports whether err stems from a revoked grant: a token
// refresh that Google answered with invalid_grant.
func GrantRevoked(err error) bool {
	return errors.Is(err, ErrGrantRevoked)
}
