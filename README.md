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

What the operator sees: the URL to open, then the address the flow waits
on. The browser tab answers with a short page once Google redirects back
(granted, declined, or no sign-in waiting).

```text
Open this URL in a browser and grant access:

https://accounts.google.com/o/oauth2/auth?access_type=offline&client_id=…

Waiting for the browser to return to http://127.0.0.1:37841 ...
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

`RunPasteSignIn` is the same flow in one call: it mints the sign-in, prints
the authorization URL, and reads the pasted redirect back through the
function you hand it, asking again on a stray paste.

```go
client, err := googleoauth.LoadClient(os.Getenv("GOOGLE_CREDENTIALS"))
if err != nil {
	log.Fatalf("load credentials: %v", err)
}

store := googleoauth.NewFileStore(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))

readLine := func() (string, error) {
	return bufio.NewReader(os.Stdin).ReadString('\n')
}

err = client.RunPasteSignIn(context.Background(), store, googleoauth.SignInOptions{
	Scopes: []string{"https://www.googleapis.com/auth/gmail.modify"},
}, os.Stdout, readLine)
if err != nil {
	log.Fatalf("sign-in: %v", err)
}
```

### Work with the grant

`LoadGrant` turns the stored token into a client that refreshes and
persists; `GrantRevoked` names the one failure only a fresh sign-in fixes,
and `ErrClientRejected` the one fixed in the Cloud Console.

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

	// A client Google rejects is fixed in the Cloud Console; Cause hands over
	// Google's answer beside the sentinel.
	if errors.Is(err, googleoauth.ErrClientRejected) {
		log.Fatalf("Google rejected the OAuth client: %v", googleoauth.Cause(err, googleoauth.ErrClientRejected))
	}

	log.Fatalf("request failed: %v", err)
}

_, err = io.Copy(os.Stdout, response.Body)

_ = response.Body.Close()

if err != nil {
	log.Fatalf("read response: %v", err)
}
```

The `base` argument to `Grant.HTTPClient` bounds only the calls the returned
client makes itself. The code exchange that completes a sign-in and every
refresh are `x/oauth2`'s own calls, and `x/oauth2` takes their client from the
context the caller passes around (`oauth2.HTTPClient` in `ctx`,
`http.DefaultClient` otherwise), so a timeout or budget on renewals must be
set in the context, not in `base`.

`LoadGrantFile` and `SaveGrantFile` are the context-free seam for one-shot
readers: they delegate to a `FileStore` at the given path, so a CLI check
needs no context.

```go
token, err := googleoauth.LoadGrantFile(filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json"))
if err != nil {
	log.Fatalf("load grant file: %v", err)
}

fmt.Println("the grant expires at", token.Expiry)
```

```go
token := &oauth2.Token{
	AccessToken:  "the access token Google answered",
	RefreshToken: "the refresh token Google answered",
	Expiry:       time.Now().Add(time.Hour),
}

tokenPath := filepath.Join(os.Getenv("HOME"), ".config", "mycli", "google-token.json")

if err := googleoauth.SaveGrantFile(tokenPath, token); err != nil {
	log.Fatalf("save grant file: %v", err)
}
```

### Run the whole flow without Google

`go test` runs this block. The only stand-in is the token endpoint: the
authorization URL is read with `googletest.ParseAuthURL` and the browser's
redirect is built with `googletest.RedirectURL`, so no consent screen and no
browser take part. The token answers expire after one second, so the first
token the grant hands out is already a refreshed one.

```go
dir, err := os.MkdirTemp("", "googleoauth-example")
if err != nil {
	log.Fatalf("create temp dir: %v", err)
}

defer func() { _ = os.RemoveAll(dir) }()

google := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
	accessToken := "access-1"

	if request.FormValue("grant_type") == "refresh_token" {
		accessToken = "access-2"
	}

	writer.Header().Set("Content-Type", "application/json")

	answer := `{"access_token":%q,"token_type":"Bearer","expires_in":1,"refresh_token":"refresh-1"}`

	fmt.Fprintf(writer, answer, accessToken)
}))
defer google.Close()

credentials := filepath.Join(dir, "client_secret.json")

secret := `{"installed":{"client_id":"example-client","client_secret":"example-secret","auth_uri":"` +
	google.URL + `/auth","token_uri":"` + google.URL + `/token","redirect_uris":["http://127.0.0.1"]}}`

err = os.WriteFile(credentials, []byte(secret), 0o600)
if err != nil {
	log.Fatalf("write credentials: %v", err)
}

client, err := googleoauth.LoadClient(credentials)
if err != nil {
	log.Fatalf("load credentials: %v", err)
}

store := googleoauth.NewFileStore(filepath.Join(dir, "google-token.json"))

signin, err := client.BeginSignIn(context.Background(), store, googleoauth.SignInOptions{
	Scopes:      []string{"https://www.googleapis.com/auth/gmail.modify"},
	CallbackURL: "http://127.0.0.1:8080",
})
if err != nil {
	log.Fatalf("begin sign-in: %v", err)
}

issued, err := googletest.ParseAuthURL(signin.AuthURL)
if err != nil {
	log.Fatalf("parse authorization URL: %v", err)
}

if issued.Challenge == "" {
	log.Fatal("the authorization URL carries no PKCE challenge")
}

err = client.CompleteSignIn(context.Background(), store, googletest.RedirectURL(issued, "4/0AQSTg"))
if err != nil {
	log.Fatalf("complete sign-in: %v", err)
}

grant, err := client.LoadGrant(context.Background(), store)
if err != nil {
	log.Fatalf("load grant: %v", err)
}

token, err := grant.TokenSource().Token()
if err != nil {
	log.Fatalf("get token: %v", err)
}

fmt.Println("signed in; the expired access token was refreshed to", token.AccessToken)

// Output:
// signed in; the expired access token was refreshed to access-2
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
| `Cause`                                          | the cause travelling beside a sentinel, for a caller that re-wraps it                                                                         |
| the fifteen `Err*` sentinels                     | see the error contract below                                                                                                                  |
| `googletest.NewTokenServer`                      | starts the fake Google; closed by `tb.Cleanup`                                                                                                |
| `googletest.WriteCredentials`                    | writes the fixture credentials file for `LoadClient`                                                                                          |
| `googletest.TokenServer`                         | fake endpoint: `Endpoint`, `BindCode`, `Revoke`, `FailWith`, `WithholdRefreshToken`, records `Exchanges`, `Refreshes`, `Issued`, field `HTTP` |
| `googletest.ParseAuthURL` / `RedirectURL`        | read what the auth URL asked for; build the redirect Google sends                                                                             |
| `googletest.Exchange` / `Refresh` / `IssuedAuth` | the recorded grants and the parsed auth request                                                                                               |

## Error contract

Failures are seventeen stdlib sentinels, classified with `errors.Is`, never by
message text. A sentinel and its cause travel together, so `errors.As`
reaches the cause (`*oauth2.RetrieveError`, `fs.ErrNotExist`, the store's own error),
and `Cause(err, sentinel)` hands that cause to a caller that re-wraps it into
its own error.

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

_, err = grant.TokenSource().Token()
if errors.Is(err, googleoauth.ErrClientRejected) {
	// The cause beside the sentinel is Google's own answer.
	log.Fatalf("Google rejected the client: %v", googleoauth.Cause(err, googleoauth.ErrClientRejected))
}
```

| Sentinel             | Reports                                                                                         |
| -------------------- | ----------------------------------------------------------------------------------------------- |
| `ErrCredentialsLoad` | the credentials file could not be read or decoded (cause kept)                                  |
| `ErrNoCredentials`   | no usable credentials: a zero `Client`, no `installed` or `web` entry, or an empty id or secret |
| `ErrNoScopes`        | a sign-in without scopes                                                                        |
| `ErrNoRedirectURI`   | no redirect anywhere: no automatic callback and no registered default                           |
| `ErrLoopback`        | the loopback sign-in could not run or finish (cause kept)                                       |
| `ErrPaste`           | the paste sign-in could not run or finish: print, prompt or wait failed (cause kept)            |
| `ErrNoGrant`         | the store holds no readable grant (cause kept)                                                  |
| `ErrGrantRevoked`    | a token refresh answered `invalid_grant`; only a fresh sign-in fixes it                         |
| `ErrClientRejected`  | a token refresh answered `invalid_client` or `unauthorized_client`; a sign-in does not fix it   |
| `ErrExchange`        | Google refused or failed the code exchange (cause kept)                                         |
| `ErrNoRefreshToken`  | consent returned no refresh token, so nothing renewable is stored                               |
| `ErrNoSignIn`        | the store holds no readable sign-in record, absent or corrupt (cause kept)                      |
| `ErrStaleSignIn`     | the redirect's state does not match the record; begin a new sign-in                             |
| `ErrStoreWrite`      | a store write failed: the record or the grant (cause kept)                                      |
| `ErrRedirectNoCode`  | no code can be read from the redirect address (cause kept when it cannot be parsed)             |
| `ErrRedirectNoState` | the redirect address carries no state                                                           |
| `ErrConsentRefused`  | the user refused the consent: the redirect carries Google's error (cause kept); nothing shared  |

Every failure of a flow carries exactly one package sentinel (a nil `Store`
has its own, unexported): `LoadClient` answers `ErrCredentialsLoad` or
`ErrNoCredentials`, `RunLoopbackSignIn` answers `ErrLoopback` or the sentinel
of the step that failed, `RunPasteSignIn` answers `ErrPaste`,
`ErrConsentRefused` or the sentinel of the step that failed, and
`CompleteSignInWithCode` has a closed taxonomy:
every failure is exactly one of `ErrNoSignIn`, `ErrStaleSignIn`,
`ErrExchange`, `ErrNoRefreshToken` or `ErrStoreWrite`; a stale or forged
state leaves the record in place. This package's own test suite walks every
flow and pins the one-sentinel count, so the contract cannot drift.

A failed refresh is `ErrGrantRevoked` (sign in again), `ErrClientRejected`
(fix the OAuth client) or neither: a transport error or any other answer is
transient, and a caller may retry it. Two seams answer without a sentinel by
design: a `Store` answers its own error (the flow wraps it), and a failed
persist reaches `OnPersistFailure` instead of the caller.

## Security notes

- The state is 32 random bytes; the compare against the record is constant time.
- The authorization URL carries a PKCE S256 challenge, so a stolen code alone is worthless.
- The record is consumed once; a forged or stale redirect cannot destroy the sign-in in flight.
- A loopback redirect whose state matches no sign-in answers `403` with an
  explanation page; nothing is consumed and the sign-in in flight survives.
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
`server.Revoke()` answers `invalid_grant` (the `ErrGrantRevoked` path),
`server.FailWith("invalid_client")` answers a refused client
(`ErrClientRejected`), and `server.WithholdRefreshToken()` stages a consent
that returns no refresh token.

## License

MIT; see [LICENSE](LICENSE).
