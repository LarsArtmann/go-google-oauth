# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Fixed

- `Cause(err, sentinel)` never answers nil for a non-nil error: a join whose
  cause element is nil is skipped in the search for the cause, so an error
  like a hand-rolled join carrying nil beside the sentinel returns the join
  itself, as the doc contract already promised.

### Added

- Release verification of v0.3.0 (2026-12-28): the annotated tag (`5214ead`)
  is on the remote and served by the module proxy, a clean-directory
  `go get github.com/larsartmann/go-google-oauth@v0.3.0` builds a program
  that imports both packages and passes `go mod verify`, pkg.go.dev renders
  both packages, and the GitHub release is published (Latest). The tag's
  rendered README still says "fifteen" sentinels (the table below it says
  seventeen); the fix ships with the next release.

### Documentation

- The status index exists: `docs/status/README.md` lists every live status
  report newest first and carries exactly one "Latest snapshot" row, so a
  session can find the newest snapshot without listing the directory.
- The transport-seam correction that shipped with 0.3.0's docs is recorded
  here: the code exchange that completes a sign-in and every token refresh
  take their HTTP client from the caller's context (`oauth2.HTTPClient`),
  never from `Grant.HTTPClient`'s base argument, which bounds only the calls
  the returned client makes itself.

### Tests

- The one-sentinel contract is pinned by a walk over every flow
  (`sentinel_contract_test.go`): each failure carries exactly one package
  sentinel, and the two seams that answer without one stay without one.
- The failed-bind and failed-redirect-server branches of `RunLoopbackSignIn`
  are tested through the unexported listen seam (the last two untested
  `ErrLoopback` branches).
- The paste flow's README examples and the `Cause`, `LoadGrantFile`,
  `SaveGrantFile` examples complete the README's lockstep gate.
- The abandoned-read contract of the paste flow is pinned by a synctest
  bubble (`pasteflow_synctest_test.go`): a cancelled wait returns
  `ErrPaste` beside the context error, and the read goroutine it abandons
  ends — the bubble fails the whole test if a regression parked it.
- CI enforces zero new clone groups (`art-dupl check .` against the
  committed `.art-dupl-baseline.json`); the coverage floor (90%) was
  already enforced by the coverage job.

## [0.3.0] - 2026-12-26

### Added

- `RunPasteSignIn(ctx, store, opts, out, read)`: the paste sign-in beside
  `RunLoopbackSignIn` — the headless counterpart that prints the
  authorization URL, reads pasted redirect addresses through the caller's
  read function (`func() (string, error)`: an error from it, a closed stdin
  among them, ends the flow with `ErrPaste` beside that error), asks again
  on a stray paste, and leaves the sign-in record in place on every exit
  that did not complete, so the operator can retry.
- `ErrPaste`: the paste sign-in could not print, prompt, or wait — the cause
  is the writer's error, or the context error when the wait ended.
- `ErrConsentRefused`: the pasted redirect carries an OAuth error, the answer
  to a consent the user refused; nothing was shared, and Google's error text
  travels as the cause.

- Release verification of v0.2.0 (2026-12-14): the annotated tag (commit
  `1fca796`) is served by the module proxy, a clean-directory
  `go get github.com/larsartmann/go-google-oauth@v0.2.0` builds a program that
  imports both packages and passes `go mod verify`, CI is green on the tagged
  commit, pkg.go.dev renders both packages, and the GitHub release is
  published.

- Test hardening behind the courtesy pages: the three rendered documents are
  pinned by golden files (`testdata/*.golden`,
  `UPDATE_COURTESY_GOLDENS=1 go test` regenerates), the light and dark
  palettes are held to the 4.5:1 WCAG AA bar by a test, and a favicon or
  robots probe is pinned to answer the no-sign-in page without consuming the
  one-shot code.
- The courtesy page renderer lives in `courtesy.go` (moved out of
  `loopback.go`; no behavior change, the receiver stays put).
- `SignInRecordPath(tokenPath)` exported: consumers stop re-deriving the
  frozen `<tokenPath>.state` sign-in record path by hand.
- `LoadGrantFile(path)`: the context-free read of a stored grant, so
  consumers without a context in hand (one-shot CLI checks) keep the
  `ErrNoGrant` error contract of the file store unchanged.
- `SaveGrantFile(path, token)`: the context-free write of a grant, so
  consumers without a context in hand inherit the atomic 0600 write and the
  nil-token refusal of the file store unchanged.
- `FileError` (`Kind` `FileRead` or `FileParse`, `Path`, `Err`): the typed
  cause beside the sentinel when a grant, a sign-in record or a credentials
  file cannot be loaded, so consumers tell a missing or unreadable file from
  a corrupt one with `errors.AsType[*FileError]` and its `Kind`, not by
  digging the `*fs.PathError` out of the cause chain. The sentinel contract
  is unchanged: `ErrNoGrant`, `ErrNoSignIn` and `ErrCredentialsLoad` still
  match, the chain still reaches `fs.ErrNotExist` and still yields the
  `*fs.PathError` for a read failure, and the fix hints stay in the
  messages.

### Changed

- Load-failure messages may differ while sentinels and causes are
  unchanged: a file that cannot be read now names the step
  (`read <path>: ...`), and a corrupt grant or sign-in record names its
  file (`decode <path>: ...`). `Cause(err, sentinel)` now answers the
  `*FileError` beside the sentinel, which unwraps to the read or decode
  error it answered before.

### Fixed

- `Cause(err, sentinel)` survives a caller's own join above the library's:
  it answers the cause beside the sentinel in the deepest join holding it,
  where before it answered the sibling of the outermost join (a second
  sentinel, not the cause). New Cause tests pin the shapes: the sibling
  rule from the reports is replaced, not pinned.

## [0.2.0] - 2026-12-14

### Added

- Release verification of v0.1.0 (2026-12-04): the module proxy serves the
  annotated tag (commit `54c2645`), a clean-directory
  `go get github.com/larsartmann/go-google-oauth@v0.1.0` builds a program that
  imports both packages and passes `go mod verify`, CI is green on the tagged
  commit, pkg.go.dev renders both packages, and the GitHub release is published.
- `Cause(err, sentinel)`: the cause travelling beside a sentinel in a
  two-`%w` join, seen through any plain wraps above it (an `*http.Client`
  error, for example); it replaces the private cause-digging helpers the
  consumers wrote against the join shape.
- Three sentinels for failures that carried none: `ErrCredentialsLoad` (the
  credentials file cannot be read or decoded), `ErrLoopback` (the loopback
  sign-in could not run or finish: bind, print, redirect server, or an ended
  context) and `ErrClientRejected` (a refresh answered `invalid_client` or
  `unauthorized_client`; unlike a dead grant, a sign-in does not fix it).

### Changed

- Every operator-facing failure names its fix after the cause: a revoked
  grant (`a fresh sign-in restores it`, with the 7-day Testing expiry), a
  refused client, a missing or corrupt grant or sign-in record, an unusable
  credentials file, a stale state, and a zero `Client` (which now says so
  instead of reading like a bad credentials file).
- `ParseRedirect` answers an address that cannot be parsed with
  `ErrRedirectNoCode` (the parse cause kept) instead of an unclassified
  error.
- A refresh Google answers `invalid_client` or `unauthorized_client` now
  carries `ErrClientRejected`; it was returned unchanged.
- `generateState` no longer returns an error: `crypto/rand.Read` never does
  (it crashes the program when the system's random source fails).
- The exported surface grows by the four names above; the freeze oracle is
  re-frozen. No existing name changed or moved, so this is additive.
- `github.com/larsartmann/go-atomic-write` moves from v0.6.2 to v0.7.0
  (Dependabot pull request #1; the file store writes through it, and the
  suite, lint and coverage are green on the bump).
- The loopback receiver answers the browser with a proper page instead of a
  bare paragraph: a titled, self-contained document (system fonts, no
  scripts, no external resources, a dark variant) for granted and declined
  redirects, and a new page for a redirect whose state matches no sign-in
  (a stale tab, a manual visit, a retry after the flow finished), which
  keeps its 403 status but now carries an explanation instead of an empty
  body.
- `RunLoopbackSignIn` prints a waiting line under the sign-in URL naming
  the address the browser is sent back to, so an operator can tell a
  waiting flow from a hung one.
- `BeginSignIn`'s `ErrNoScopes` names the fix (set the scopes on
  `SignInOptions.Scopes`).

### Fixed

- `RunLoopbackSignIn` with a nil output writer returns an error naming the
  fix instead of panicking at the print.

## [0.1.0] - 2026-12-04

### Added

- Client identity and Google's redirect rules: `LoadClient` reads a Cloud
  Console credentials file (an `installed` entry wins over `web`),
  `CallbackFor` resolves the redirect Google may return to (a bare loopback
  origin for Desktop, the exact registered URI for Web), and `IsLoopbackHost`
  classifies loopback hosts.
- Sign-in with PKCE S256 and the on-disk record: `BeginSignIn` persists a
  32-byte state and the verifier, `MatchesSignIn` compares in constant time,
  `ParseRedirect` reads a pasted redirect, `CompleteSignIn` and
  `CompleteSignInWithCode` consume the record and save the grant, and
  `RunLoopbackSignIn` adds the one-shot loopback receiver.
- The grant as a refreshing, persisting token source: `LoadGrant`,
  `Grant.TokenSource` and `Grant.HTTPClient` refresh expired access tokens
  and persist every changed token back through the store, and `GrantRevoked`
  classifies a dead grant (`invalid_grant`).
- The twelve stdlib sentinel errors (`ErrNoCredentials` through
  `ErrRedirectNoState`), matched with `errors.Is`, causes kept.
- `googletest`, the fake Google token endpoint for tests: bound PKCE codes,
  revocation, withheld refresh tokens, exchange and refresh recording.
- The exported-surface freeze test (`api_freeze_test.go`) that pins the
  public API of both packages as a compatibility contract.
- The guide `docs/add-a-google-grant.md`: add a Google grant to a
  repository, step by step, with every code block verified to compile.

[Unreleased]: https://github.com/LarsArtmann/go-google-oauth/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/LarsArtmann/go-google-oauth/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/LarsArtmann/go-google-oauth/releases/tag/v0.2.0
[0.1.0]: https://github.com/LarsArtmann/go-google-oauth/releases/tag/v0.1.0
