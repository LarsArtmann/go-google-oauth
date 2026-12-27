# Domain Language: go-google-oauth

A shared vocabulary for the OAuth grant SDK, used consistently in code, docs,
and conversations. One sentence per definition.

| Term                     | Definition                                                                                                                                                                                    | Context                     |
| ------------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------- |
| Client                   | A Google OAuth app as its Cloud Console credentials file describes it (id, secret, endpoint, registered redirects)                                                                            | `googleoauth`, client.go    |
| Grant                    | A stored OAuth token wrapped for use: auto-renewing, with every refreshed token persisted back through the `Store`                                                                            | `googleoauth`, grant.go     |
| SignIn                   | The result of `BeginSignIn`: the auth URL to open, the state, and the callback URL Google was asked for (empty means the operator pastes the redirect)                                        | `googleoauth`, signin.go    |
| sign-in record           | The JSON file at `<tokenPath>.state` (`{state, verifier, redirect_uri}`) that holds an in-flight sign-in                                                                                      | Store, on-disk contract     |
| legacy bare-state record | A pre-SDK `<tokenPath>.state` file holding only the raw state string; it still decodes (no verifier, no redirect URI)                                                                         | Store, compatibility        |
| Store                    | The persistence seam for grants and sign-in records (load, save, clear)                                                                                                                       | `googleoauth`, store.go     |
| FileStore                | The built-in `Store`: the token file at `<tokenPath>` plus the sign-in record at `<tokenPath>.state`                                                                                          | `googleoauth`, filestore.go |
| automatic callback       | A sign-in whose redirect Google returns the browser to on its own; an empty callback means the redirect must be pasted                                                                        | signin.go, redirect rules   |
| loopback receiver        | The one-shot local HTTP server `RunLoopbackSignIn` binds on `127.0.0.1` at a free port to catch the redirect                                                                                  | `googleoauth`, loopback.go  |
| paste flow               | The `RunPasteSignIn` sign-in the operator finishes by pasting the redirect address; it keeps the record on every exit that did not complete, and `ErrConsentRefused` names a declined consent | `googleoauth`, pasteflow.go |
| courtesy page            | The self-contained page the loopback receiver answers the browser with: granted, declined, or, on a state mismatch with its 403, no sign-in waiting                                           | `googleoauth`, loopback.go  |
| dead grant               | A stored token Google no longer honors (7-day Testing expiry, revocation); `GrantRevoked` detects it, a fresh sign-in heals it                                                                | grant.go, consumers         |
| refused client           | An OAuth client Google turns away at refresh (`invalid_client`, `unauthorized_client`); `ErrClientRejected` names it and, unlike a dead grant, a fresh sign-in does not heal it               | grant.go, consumers         |
| cause                    | The error travelling beside a sentinel in a two-`%w` join; `Cause(err, sentinel)` hands it to a consumer that re-wraps it                                                                     | `googleoauth`, errors.go    |
| sentinel                 | One of the fifteen package-level `Err*` values every failure of a flow carries, so a consumer classifies by `errors.Is` and never by message text                                             | `googleoauth`, errors.go    |
| redirect rules           | Google's constraints on the browser's return address: Desktop clients to loopback only (any port), Web clients to exactly one registered URI, never `.lan` or `.local`                        | client.go, `CallbackFor`    |
| fake Google (googletest) | The `TokenServer` test double that answers token requests offline, records exchanges and refreshes, and can revoke or withhold refresh tokens                                                 | `googletest`                |

## Invariants

1. Every error keeps its cause: wrapping uses `%w`, and a sentinel travels
   with its cause (`fmt.Errorf("%w: %w", ErrNoGrant, err)`); the join is the
   outermost error of a library failure, and `Cause` hands the cause beside
   the sentinel over, even under plain wraps or a caller's own join above.
2. `ErrGrantRevoked` is answered only for `invalid_grant`, and
   `ErrClientRejected` only for `invalid_client` and `unauthorized_client`;
   every other refresh error (network, `slow_down`) is transient and carries
   no sentinel.
3. A stale or forged redirect never destroys the in-flight sign-in; the record
   is consumed exactly once, by a matching redirect.
4. A grant is persisted only when the token changed, and a failed persist
   never fails the call (`OnPersistFailure` observes it).
5. The dependency set is closed: `golang.org/x/oauth2` and `go-atomic-write`,
   never `golang.org/x/oauth2/google`, never a logging or telemetry dependency.
6. Sources use `encoding/json/v2` only; files stay at most 300 lines and
   functions at most 30 lines where a split is natural.
7. Every failure of a flow carries exactly one package sentinel, and an
   operator-facing failure names its fix after the cause; the one-sentinel
   walk (`sentinel_contract_test.go`) pins the count over every flow.
