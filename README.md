# go-google-oauth

Three in-house services each hand-rolled Google's consent flow, and the
three copies drifted in how they stored tokens and classified failures. This
library holds the hardened flow once, on top of golang.org/x/oauth2: a
sign-in with PKCE and a grant that renews itself and persists every refresh.

## Install

```bash
go get github.com/larsartmann/go-google-oauth
```

## Usage

A step-by-step walkthrough for a new repository is in
[docs/add-a-google-grant.md](docs/add-a-google-grant.md).

### Run a sign-in from a terminal

A Desktop (`installed`) client: the library binds a loopback port and completes on Google's redirect.

```go
client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
	log.Fatalf("load credentials: %v", err)
}

store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))

err = client.RunLoopbackSignIn(context.Background(), store, googleoauth.SignInOptions{
	Scopes: []string{"https://www.googleapis.com/auth/gmail.modify"},
}, os.Stdout)
if err != nil {
	log.Fatalf("sign-in: %v", err)
}
```

### Let the operator finish by pasting the redirect

The sign-in names a registered `CallbackURL`; the operator finishes by
pasting the redirect address Google produced.

```go
client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
	log.Fatalf("load credentials: %v", err)
}

store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "dashboard", "google-token.json"))

signin, err := client.BeginSignIn(context.Background(), store, googleoauth.SignInOptions{
	Scopes:      []string{"https://www.googleapis.com/auth/gmail.modify"},
	CallbackURL: "https://dashboard.example.com/oauth/google/callback",
})
if err != nil {
	log.Fatalf("begin sign-in: %v", err)
}

fmt.Printf("Open this URL in a browser and grant access:\n\n%s\n\n", signin.AuthURL)

// The operator pastes the address Google redirected the browser to.
pastedRedirect := "https://dashboard.example.com/oauth/google/callback?code=4%2F0AQSTg&state=" + signin.State

_, state, err := googleoauth.ParseRedirect(pastedRedirect)
if err != nil {
	log.Fatalf("parse redirect: %v", err)
}

if !googleoauth.MatchesSignIn(context.Background(), store, state) {
	log.Fatal("no sign-in in flight for this redirect")
}

err = client.CompleteSignIn(context.Background(), store, pastedRedirect)
if err != nil {
	log.Fatalf("complete sign-in: %v", err)
}
```

### Work with the grant

`LoadGrant` turns the stored token into a client that refreshes and
persists; `GrantRevoked` names the one failure only a fresh sign-in fixes.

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

request, err := http.NewRequestWithContext(context.Background(), http.MethodGet,
	"https://gmail.googleapis.com/gmail/v1/users/me/labels", nil)
if err != nil {
	log.Fatalf("build request: %v", err)
}

response, err := grant.HTTPClient(nil).Do(request)
if err != nil {
	// A revoked grant is the one failure only a fresh sign-in fixes.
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

## API

| Name                                             | One line                                                                                                                                      |
| ------------------------------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------- |
| `Client`                                         | a Google OAuth app as its Cloud Console credentials file describes it                                                                         |
| `LoadClient`                                     | reads the credentials file; an `installed` entry wins over `web`                                                                              |
| `Client.CallbackFor`                             | the redirect Google may return to, or "" when the operator must paste                                                                         |
| `IsLoopbackHost`                                 | reports a localhost name or a loopback IP                                                                                                     |
| `Client.BeginSignIn`                             | mints the sign-in: fresh state, PKCE verifier, authorization URL                                                                              |
| `SignInOptions`                                  | scopes, callback URL, optional login hint                                                                                                     |
| `SignIn`                                         | the minted sign-in: `AuthURL`, `State`, `CallbackURL`                                                                                         |
| `MatchesSignIn`                                  | constant-time check of a redirect state against the record                                                                                    |
| `ParseRedirect`                                  | extracts code and state from a URL or a bare query string                                                                                     |
| `Client.CompleteSignIn`                          | consumes the record and saves the grant, from the redirect address                                                                            |
| `Client.CompleteSignInWithCode`                  | the same, from a parsed code and state                                                                                                        |
| `Client.RunLoopbackSignIn`                       | full sign-in with the one-shot loopback receiver                                                                                              |
| `Store`                                          | interface: load and save the grant, load, save and clear the sign-in                                                                          |
| `NewFileStore` / `FileStore`                     | the on-disk store: grant at the token path, record beside it                                                                                  |
| `SignInRecord`                                   | the in-flight record: `State`, `Verifier`, `RedirectURI`                                                                                      |
| `Client.LoadGrant`                               | loads the stored grant as a refreshing, persisting `Grant`                                                                                    |
| `Grant.TokenSource`                              | refreshes expired tokens and persists every change                                                                                            |
| `Grant.HTTPClient`                               | an `*http.Client` that adds the token to every request                                                                                        |
| `Grant`                                          | carries `OnPersistFailure`, the hook for a persist that failed                                                                                |
| `GrantRevoked`                                   | reports a refresh answered with `invalid_grant`                                                                                               |
| the twelve `Err*` sentinels                      | see the error contract below                                                                                                                  |
| `googletest.NewTokenServer`                      | starts the fake Google; closed by `tb.Cleanup`                                                                                                |
| `googletest.WriteCredentials`                    | writes the fixture credentials file for `LoadClient`                                                                                          |
| `googletest.TokenServer`                         | fake endpoint: `Endpoint`, `BindCode`, `Revoke`, `FailWith`, `WithholdRefreshToken`, records `Exchanges`, `Refreshes`, `Issued`, field `HTTP` |
| `googletest.ParseAuthURL` / `RedirectURL`        | read what the auth URL asked for; build the redirect Google sends                                                                             |
| `googletest.Exchange` / `Refresh` / `IssuedAuth` | the recorded grants and the parsed auth request                                                                                               |

## Error contract

Failures are twelve stdlib sentinels, classified with `errors.Is`, never by
message text. A sentinel and its cause travel together, so `errors.As`
reaches the cause (`*oauth2.RetrieveError`, `fs.ErrNotExist`, the store's own error).

| Sentinel             | Reports                                                                        |
| -------------------- | ------------------------------------------------------------------------------ |
| `ErrNoCredentials`   | no usable credentials: no `installed` or `web` entry, or an empty id or secret |
| `ErrNoScopes`        | a sign-in without scopes                                                       |
| `ErrNoRedirectURI`   | no redirect anywhere: no automatic callback and no registered default          |
| `ErrNoGrant`         | the store holds no readable grant (cause kept)                                 |
| `ErrGrantRevoked`    | a token refresh answered `invalid_grant`; only a fresh sign-in fixes it        |
| `ErrExchange`        | Google refused or failed the code exchange (cause kept)                        |
| `ErrNoRefreshToken`  | consent returned no refresh token, so nothing renewable is stored              |
| `ErrNoSignIn`        | the store holds no readable sign-in record, absent or corrupt (cause kept)     |
| `ErrStaleSignIn`     | the redirect's state does not match the record                                 |
| `ErrStoreWrite`      | a store write failed: the record or the grant (cause kept)                     |
| `ErrRedirectNoCode`  | the redirect address carries no code                                           |
| `ErrRedirectNoState` | the redirect address carries no state                                          |

`CompleteSignInWithCode` has a closed taxonomy: every failure is exactly one
of `ErrNoSignIn`, `ErrStaleSignIn`, `ErrExchange`, `ErrNoRefreshToken` or
`ErrStoreWrite`; a stale or forged state leaves the record in place.

## Security notes

- The state is 32 random bytes; the compare against the record is constant time.
- The authorization URL carries a PKCE S256 challenge, so a stolen code alone is worthless.
- The record is consumed once; a forged or stale redirect cannot destroy the sign-in in flight.
- Nothing is stored without a refresh token: a grant that cannot renew is refused instead of replacing a working one.
- Files are written atomically with permission 0600 into directories 0700.
- Loopback redirects are a Desktop-client feature; a web client must register
  its exact redirect URI.
- While the OAuth app is in Testing status, Google expires Desktop consent
  after 7 days; that is how grants die.
- Never log an access or refresh token, and never log a redirect address.

## API stability

Version v0.x: the freeze test (`api_freeze_test.go`) pins the exact exported
surface of both packages, so a breaking change is a minor version bump.
Consumers keep thin adapters around this SDK, which turns a bump into a
one-file change at their boundary.

## Testing

`googletest` is a fake Google token endpoint for tests; it never contacts
Google. A consumer test needs three calls: `googletest.NewTokenServer(t)`
starts the fake, `server.WriteCredentials(t)` writes the credentials file for
`googleoauth.LoadClient`, and `googletest.RedirectURL` with a code from
`server.BindCode(challenge)` fakes the redirect that completes the sign-in.
`server.Revoke()` and `server.WithholdRefreshToken()` stage the failure modes.

## License

MIT; see [LICENSE](LICENSE).
