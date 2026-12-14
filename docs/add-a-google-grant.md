# Add a Google grant to a repo

From a downloaded Cloud Console credentials file to a refreshable, persisted
Google grant: one sign-in, a renewing token file, and an HTTP client for the
APIs.

## What you get, and when to use it

`github.com/larsartmann/go-google-oauth` is a Go library for CLIs and small
services that need a Google grant. It loads the client identity from the
console's `client_secret.json`, signs the user in with PKCE (loopback
redirect or pasted redirect), keeps the grant in a file store, refreshes it
when tokens expire, and hands you an `*http.Client` with fresh tokens. The
grant persists across restarts, so the sign-in runs once per machine or per
user data directory, not per run.

The library is a thin layer over `golang.org/x/oauth2`: tokens stay
`oauth2.Token` and sources stay `oauth2.TokenSource`. It never imports
`golang.org/x/oauth2/google`; the credentials file and the endpoints are
decoded here. It runs no daemon: a grant lives inside your process and its
tokens renew when a call needs them.

## Install

```bash
go get github.com/larsartmann/go-google-oauth
```

## Load the client

A `Client` is a Google OAuth app as its Cloud Console credentials file
describes it. `LoadClient` reads the file and returns the client; an
`installed` (Desktop) record wins over `web` when the file holds both.
A file that cannot be read or decoded is `ErrCredentialsLoad`, and a decoded
file without a usable record is `ErrNoCredentials`; both name their fix.

`CallbackFor` returns the redirect URI Google may send the browser back to,
or `""` when the operator must paste the redirect address. The rules:

- An installed (Desktop) client redirects to loopback only, over http, at
  any port; the path is dropped, the receiver answers at its bare origin.
- A web client redirects to exactly one registered URI, matched exactly as
  the credentials file lists it.
- Hosts under `.lan` or `.local` never qualify: Google authorizes automatic
  returns only under a public-suffix TLD.

```go
client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
	log.Fatalf("load credentials: %v", err)
}
fmt.Println(client.CallbackFor("http://127.0.0.1:8080/oauth/callback"))
fmt.Println(googleoauth.IsLoopbackHost("localhost"))
```

`IsLoopbackHost` reports whether a host is the name `localhost`
(case-insensitive) or a loopback IP address.

## Choose the sign-in

Both flows take a `SignInOptions`:

- `Scopes`: the scopes consent asks for; empty is refused with `ErrNoScopes`.
- `CallbackURL`: the address the browser may return to; `""` starts the paste
  flow.
- `LoginHint`: optional; prefills Google's account chooser.

A sign-in keeps its in-flight state in a `SignInRecord` (`State`,
`Verifier`, `RedirectURI`) through the `Store`; in a `FileStore` it lives at
`<tokenPath>.state`. The record is single use: a matching redirect consumes
it, a stale or forged redirect leaves it in place so the sign-in can retry.

### Loopback receiver (terminals)

`RunLoopbackSignIn` binds a one-shot server on `127.0.0.1` at a free port,
prints the authorization URL to `out` followed by a waiting line naming the
address the browser is sent back to, and waits for exactly one redirect.
The browser tab answers the redirect with a short courtesy page (granted,
declined, or no sign-in waiting). Every exit (success, server error, or
canceled context) clears the record.

```go
client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
	log.Fatalf("load credentials: %v", err)
}
store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))
err = client.RunLoopbackSignIn(context.Background(), store, googleoauth.SignInOptions{
	Scopes:    []string{"https://www.googleapis.com/auth/gmail.modify"},
	LoginHint: "user@gmail.com",
}, os.Stdout)
if err != nil {
	log.Fatalf("sign-in: %v", err)
}
```

A web client cannot use the loopback receiver: it fails with
`ErrNoRedirectURI` and names the fix.

### Paste flow (CLIs with a web callback, dashboards)

`BeginSignIn` returns the authorization URL. The operator opens it, consents,
and pastes the address Google redirected the browser to.

```go
client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
	log.Fatalf("load credentials: %v", err)
}
store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))
signin, err := client.BeginSignIn(context.Background(), store, googleoauth.SignInOptions{
	Scopes:      []string{"https://www.googleapis.com/auth/gmail.modify"},
	CallbackURL: "https://dashboard.example.com/oauth/google/callback",
})
if err != nil {
	log.Fatalf("begin sign-in: %v", err)
}
fmt.Printf("Open this URL in a browser and grant access:\n\n%s\n\n", signin.AuthURL)
// The operator pastes the address Google redirected the browser to.
pasted := "https://dashboard.example.com/oauth/google/callback?code=4%2F0AQSTg&state=" + signin.State
_, state, err := googleoauth.ParseRedirect(pasted)
if err != nil {
	log.Fatalf("parse redirect: %v", err)
}
if !googleoauth.MatchesSignIn(context.Background(), store, state) {
	log.Fatal("no sign-in in flight for this redirect")
}
if err := client.CompleteSignIn(context.Background(), store, pasted); err != nil {
	log.Fatalf("complete sign-in: %v", err)
}
```

`MatchesSignIn` compares states in constant time. Holding the code and state
already (say, in an HTTP handler), call `CompleteSignInWithCode` directly.

## Store the grant

A `Store` persists the grant and the sign-in record: load and save grant,
load and save sign-in, clear sign-in. `NewFileStore(tokenPath)` returns a
`FileStore` that keeps the grant at `tokenPath` and the record beside it at
`<tokenPath>.state`, every file written atomically with permission 0600 into
a directory created with permission 0700.

For one grant per user, implement `Store` over your own database or keyring;
the sign-in and grant flow work unchanged.

## Refresh and call APIs

`LoadGrant` turns the stored token into a `Grant`. `Grant.TokenSource()`
returns an `oauth2.TokenSource` that refreshes expired access tokens
through Google and persists every changed token back through the store;
`Grant.HTTPClient(base)` returns an `*http.Client` on the same source.
A persist that fails calls `OnPersistFailure` and never fails the call.

```go
client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
	log.Fatalf("load credentials: %v", err)
}
store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))
grant, err := client.LoadGrant(context.Background(), store)
if err != nil {
	log.Fatalf("load grant: %v", err)
}
grant.OnPersistFailure = func(err error) {
	log.Printf("persist refreshed token: %v", err)
}
request, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
	"https://gmail.googleapis.com/gmail/v1/users/me/labels", nil)
if err != nil {
	log.Fatalf("build request: %v", err)
}
response, err := grant.HTTPClient(nil).Do(request)
if err != nil {
	if googleoauth.GrantRevoked(err) {
		log.Fatal("grant revoked; run a fresh sign-in")
	}
	log.Fatalf("request failed: %v", err)
}
_, err = io.Copy(os.Stdout, response.Body)

_ = response.Body.Close()

if err != nil {
	log.Fatalf("read response: %v", err)
}
```

A refresh answered with `invalid_grant` surfaces as `ErrGrantRevoked`
through the returned error, one answered `invalid_client` or
`unauthorized_client` as `ErrClientRejected`; network errors are neither.

## Error contract

Failures are stdlib sentinel errors; match them with `errors.Is`, never by
message text. Every failure of a flow carries exactly one:

- `ErrCredentialsLoad`: the credentials file could not be read or decoded.
- `ErrNoCredentials`: no usable credentials in the file, or a zero Client.
- `ErrNoScopes`: a sign-in was requested without scopes.
- `ErrNoRedirectURI`: no redirect: no qualifying callback, no default.
- `ErrLoopback`: the loopback sign-in could not run or finish.
- `ErrNoGrant`: the store holds no readable grant.
- `ErrGrantRevoked`: a refresh answered `invalid_grant`.
- `ErrClientRejected`: a refresh answered `invalid_client` or `unauthorized_client`.
- `ErrExchange`: Google refused or failed the code exchange.
- `ErrStoreWrite`: a store write failed: record, grant, or refresh persist.
- `ErrNoRefreshToken`: Google issued no refresh token.
- `ErrNoSignIn`: no readable sign-in record: absent or corrupt.
- `ErrStaleSignIn`: the redirect's state does not match the record.
- `ErrRedirectNoCode`: no code can be read from the redirect address.
- `ErrRedirectNoState`: the redirect address carries no state.

Two seams answer without a sentinel by design: a `Store` answers its own
error (the flow wraps it), and a refresh failure that is neither revoked nor
refused is transient, so a caller may retry it.

Most sentinels keep their cause, so `errors.Is` on the cause works too (a
missing grant file is also `fs.ErrNotExist`). A sentinel and its cause are
joined, so `errors.Unwrap` opens nothing: `Cause(err, sentinel)` hands the
cause to a caller that re-wraps it. `GrantRevoked(err)` is shorthand for
`errors.Is(err, ErrGrantRevoked)`.

Each application maps the sentinels at its own boundary; the library raises
them, you decide what they mean for your users:

```go
func classify(err error) string {
	switch {
	case errors.Is(err, googleoauth.ErrGrantRevoked):
		return "run a fresh sign-in"
	case errors.Is(err, googleoauth.ErrClientRejected):
		return "fix the OAuth client in the Cloud Console"
	case errors.Is(err, googleoauth.ErrNoGrant):
		return "no grant yet; sign in first"
	default:
		return "retry later"
	}
}

func rewrap(err error) error {
	if errors.Is(err, googleoauth.ErrExchange) {
		return fmt.Errorf("exchange the authorization code: %w",
			googleoauth.Cause(err, googleoauth.ErrExchange))
	}

	return err
}
```

## Test it with googletest

The `googletest` package is a fake Google token endpoint for tests; it never
contacts Google. `googletest.NewTokenServer` starts it and registers its
shutdown with `tb.Cleanup`; `server.WriteCredentials(t)` writes a credentials
file whose `token_uri` points at the fake, so every exchange and refresh hits
the fake instead of Google.

For credentials bound to an endpoint of your own, the package-level
`googletest.WriteCredentials(tb, endpoint, ...)` writes the same fixture.

A complete sign-in against the fake, entirely offline:

```go
func TestCompleteSignInAgainstFake(t *testing.T) {
	server := googletest.NewTokenServer(t)
	client, err := googleoauth.LoadClient(server.WriteCredentials(t))
	if err != nil {
		t.Fatalf("load credentials: %v", err)
	}
	store := googleoauth.NewFileStore(filepath.Join(t.TempDir(), "google-token.json"))
	signin, err := client.BeginSignIn(context.Background(), store, googleoauth.SignInOptions{
		Scopes:      []string{"https://www.googleapis.com/auth/gmail.modify"},
		CallbackURL: "http://127.0.0.1:9099/callback",
	})
	if err != nil {
		t.Fatalf("begin sign-in: %v", err)
	}
	issued, err := googletest.ParseAuthURL(signin.AuthURL)
	if err != nil {
		t.Fatalf("parse auth URL: %v", err)
	}
	code := server.BindCode(issued.Challenge)
	redirect := googletest.RedirectURL(issued, code)
	if err := client.CompleteSignIn(context.Background(), store, redirect); err != nil {
		t.Fatalf("complete sign-in: %v", err)
	}
	if len(server.Exchanges()) != 1 {
		t.Fatalf("exchanges = %d, want 1", len(server.Exchanges()))
	}
}
```

`BindCode` binds the code to the PKCE challenge the sign-in asked for, so
the fake accepts only an exchange carrying the matching verifier.
`server.Revoke()` answers `invalid_grant` to test the `ErrGrantRevoked` path.

## Security notes

- The sign-in uses PKCE with S256: the authorization URL carries the
  challenge, only the exchange carries the verifier.
- The state is 32 random bytes, hex encoded, compared in constant time.
- The record is single use; a forged redirect cannot consume or destroy an
  in-flight sign-in.
- Never log tokens or the client secret; the library itself logs nothing.
- Grant and record files carry permission 0600, their directories 0700, and
  every write is atomic.
- While the OAuth app's consent screen is in Testing status, a Desktop
  client's consent expires after 7 days; that is how grants die and why
  re-consent exists. `GrantRevoked` detects the dead grant, a fresh sign-in
  heals it.

## API stability

The v0.x line is covered by a freeze test that pins the exact exported
surface of both packages; a breaking change ships only in a new minor
version.
