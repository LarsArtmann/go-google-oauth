// Package googleoauth implements the Google OAuth grant flow as a small
// library on top of golang.org/x/oauth2.
//
// The flow has four parts:
//
//   - Client identity. LoadClient reads a Cloud Console client_secret.json
//     file (an "installed" entry wins over "web") and CallbackFor decides
//     which redirect Google may send the browser back to, if any;
//     IsLoopbackHost classifies loopback hosts.
//   - Sign-in. BeginSignIn builds the authorization URL with PKCE (S256) and
//     persists a SignInRecord (state, verifier, redirect) through a Store, so
//     a sign-in can be finished by another process or after the operator
//     pastes the redirect address. ParseRedirect reads a full redirect URL or
//     a bare query string, MatchesSignIn compares states in constant time,
//     and CompleteSignIn (or CompleteSignInWithCode) exchanges the code and
//     saves the grant. RunLoopbackSignIn adds the loopback redirect receiver:
//     a one-shot server on 127.0.0.1 that prints the URL, waits for exactly
//     one redirect, and cleans up in every exit path. RunPasteSignIn is its
//     headless counterpart: it prints the URL, reads pasted redirect
//     addresses, asks again on a stray paste, and reports ErrConsentRefused
//     when the operator declined.
//   - The grant. LoadGrant turns a stored token into a Grant whose
//     TokenSource and HTTPClient refresh expired access tokens and persist
//     every changed token back through the Store; a refresh answered with
//     invalid_grant reports ErrGrantRevoked (see GrantRevoked), and one
//     answered invalid_client or unauthorized_client reports
//     ErrClientRejected.
//   - Files. FileStore keeps the grant at the token path and the sign-in
//     record next to it, written atomically with restrictive permissions;
//     LoadGrantFile and SaveGrantFile delegate to a FileStore without a
//     context, so a one-shot reader need not carry one.
//
// One transport seam is easy to miss: the code exchange that completes a
// sign-in and every refresh are x/oauth2's own calls, and x/oauth2 takes
// their client from the context the caller passes around (oauth2.HTTPClient
// in ctx, http.DefaultClient otherwise), not from the transport handed to
// Grant.HTTPClient. That base bounds only the calls the returned client
// makes itself, so a timeout or budget on renewals belongs in the context.
//
// The package deliberately is not:
//
//   - tied to golang.org/x/oauth2/google: the client file and the endpoints
//     are decoded here, keeping the dependency set at x/oauth2 and
//     go-atomic-write;
//   - a logging or telemetry dependency: hooks are nil-default func fields;
//   - an error-model dependency: failures are the package's own stdlib
//     sentinel errors (ErrNoGrant, ErrGrantRevoked, ErrNoSignIn, ...), which
//     an app maps at its own boundary with errors.Is and errors.As, and
//     Cause hands the cause beside a sentinel to an app that re-wraps it.
package googleoauth
