package googleoauth

import (
	"errors"
	"fmt"
)

// Sentinel errors of the package. Test for them with errors.Is; when a
// sentinel has a cause, both travel together, wrapped with two %w verbs, so
// the cause stays inspectable and Cause hands it to a caller that re-wraps
// it into its own error.
var (
	// ErrCredentialsLoad reports that the credentials file could not be read
	// or decoded. The cause (a file error or a decode error) is kept.
	ErrCredentialsLoad = errors.New("googleoauth: credentials file could not be loaded")

	// ErrNoCredentials reports no usable client credentials: a zero Client,
	// or a decoded file with no installed or web entry or an empty client_id
	// or client_secret.
	ErrNoCredentials = errors.New("googleoauth: no usable client credentials")

	// ErrNoScopes reports that a sign-in was requested without scopes.
	ErrNoScopes = errors.New("googleoauth: no scopes requested")

	// ErrNoRedirectURI reports that a sign-in has no redirect: the callback
	// URL qualifies for no automatic redirect and the credentials file
	// registers no default redirect URI.
	ErrNoRedirectURI = errors.New("googleoauth: no redirect URI available")

	// ErrLoopback reports that the loopback sign-in could not run or finish:
	// the redirect listener could not be bound, the sign-in URL could not be
	// printed, the redirect server failed, or the caller's context ended
	// first. The cause is kept, so an ended context still answers
	// errors.Is with context.Canceled or context.DeadlineExceeded.
	ErrLoopback = errors.New("googleoauth: loopback sign-in failed")

	// ErrPaste reports that the paste sign-in could not run or finish: its
	// instructions could not be printed, or the caller's context ended
	// before a redirect was pasted. The cause is kept, so an ended context
	// still answers errors.Is with context.Canceled or
	// context.DeadlineExceeded.
	ErrPaste = errors.New("googleoauth: paste sign-in failed")

	// ErrNoGrant reports that the store holds no readable grant. The cause
	// (why the grant is unreadable) is kept.
	ErrNoGrant = errors.New("googleoauth: no stored grant")

	// ErrGrantRevoked reports that a token refresh answered invalid_grant:
	// the user or Google revoked the grant. The cause, an
	// *oauth2.RetrieveError, is kept.
	ErrGrantRevoked = errors.New("googleoauth: grant revoked")

	// ErrClientRejected reports that Google refused the OAuth client: a
	// token refresh answered invalid_client or unauthorized_client. The
	// cause, an *oauth2.RetrieveError, is kept. Unlike ErrGrantRevoked, a
	// fresh sign-in does not fix it.
	ErrClientRejected = errors.New("googleoauth: Google rejected the OAuth client")

	// ErrExchange reports that Google refused or could not finish the
	// authorization code exchange. The cause, an *oauth2.RetrieveError or a
	// transport error, is kept.
	ErrExchange = errors.New("googleoauth: authorization code exchange failed")

	// ErrStoreWrite reports that a Store write failed: the sign-in record in
	// BeginSignIn or the grant in CompleteSignIn. The cause, the store's
	// error, is kept.
	ErrStoreWrite = errors.New("googleoauth: store write failed")

	// ErrNoRefreshToken reports that Google returned a token without a
	// refresh token, so the grant cannot renew itself. Nothing is stored.
	ErrNoRefreshToken = errors.New("googleoauth: no refresh token issued; the stored grant is left untouched")

	// ErrNoSignIn reports that the store holds no readable sign-in record.
	// The cause (why the record is unreadable) is kept.
	ErrNoSignIn = errors.New("googleoauth: no sign-in record")

	// ErrStaleSignIn reports that a redirect's state does not match the
	// stored sign-in record. The record is left in place; a new sign-in
	// mints the state its own redirect carries.
	ErrStaleSignIn = errors.New("googleoauth: stale sign-in state; begin a new sign-in and use its redirect")

	// ErrRedirectNoCode reports that no authorization code can be read from
	// a redirect address: the parameter is absent, the sign-in was declined,
	// or the address cannot be parsed. The parse cause is kept.
	ErrRedirectNoCode = errors.New("googleoauth: redirect carries no code")

	// ErrRedirectNoState reports that a redirect address carries no state.
	ErrRedirectNoState = errors.New("googleoauth: redirect carries no state")

	// ErrConsentRefused reports that the user refused the consent: the
	// redirect Google sent back carries an OAuth error (access_denied) in
	// place of the code. The cause, Google's error and description text, is
	// kept. Nothing was shared, and a new sign-in asks again.
	ErrConsentRefused = errors.New("googleoauth: consent was refused; nothing was shared")
)

// errNilStore answers every entry point that receives a nil Store: a caller
// mistake is an error, never a nil dereference inside the library.
var errNilStore = errors.New("googleoauth: store is nil")

// errNilWriter answers a RunLoopbackSignIn call without a writer: the
// sign-in URL must reach a user, so discarding it silently would leave the
// flow waiting for a redirect nobody can trigger.
var errNilWriter = errors.New("googleoauth: output writer is nil; pass a writer such as os.Stdout")

// errNilGrant reports a SaveGrant call with a nil token, which must not
// replace a stored grant with a worthless file.
var errNilGrant = errors.New("googleoauth: cannot save a nil grant")

// errZeroClient answers the entry points that receive a zero Client: the
// ErrNoCredentials a caller fixes in code, not in the Cloud Console.
var errZeroClient = fmt.Errorf("%w: the Client is zero; load one with LoadClient", ErrNoCredentials)

// GrantRevoked reports whether err stems from a revoked grant: a token
// refresh that Google answered with invalid_grant.
func GrantRevoked(err error) bool {
	return errors.Is(err, ErrGrantRevoked)
}

// Cause returns the cause that travels beside sentinel in err, so a caller
// can re-wrap the cause into its own error without the sentinel. A sentinel
// and its cause are joined with two %w verbs, which errors.Unwrap does not
// open. Plain wraps above the join are seen through, and a caller's own
// join above the library's is survived: the cause beside sentinel in the
// deepest join that holds it wins. An error that carries no cause beside
// sentinel (nil, a bare sentinel, an unrelated error) is returned itself.
func Cause(err, sentinel error) error {
	if err == nil {
		return nil
	}

	if cause, found := causeBeside(err, sentinel); found {
		return cause
	}

	return err
}

// causeBeside searches err's error tree for the deepest join whose elements
// carry sentinel beside a cause, and answers that cause.
func causeBeside(err, sentinel error) (error, bool) {
	joined, isJoin := err.(interface{ Unwrap() []error })
	if !isJoin {
		wrapped, isWrap := err.(interface{ Unwrap() error })
		if !isWrap {
			return nil, false
		}

		if inner := wrapped.Unwrap(); inner != nil {
			return causeBeside(inner, sentinel)
		}

		return nil, false
	}

	elements := joined.Unwrap()
	for _, element := range elements {
		if cause, found := causeBeside(element, sentinel); found {
			return cause, true
		}
	}

	if !errors.Is(err, sentinel) {
		return nil, false
	}

	for _, element := range elements {
		if element != nil && !errors.Is(element, sentinel) {
			return element, true
		}
	}

	return nil, false
}
