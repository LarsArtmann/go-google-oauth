# AGENTS.md

Concise, enduring context for every AI session working in `go-google-oauth`.
Each statement here is mirrored by a test or by the code it names; when they
disagree, the code wins and this file is corrected in the same change.

## What This Is

A two-package Go **library** (not an app). Package `googleoauth` (module root)
turns a Google Cloud Console credentials file into working OAuth grants: a
sign-in flow with PKCE, loopback or pasted-redirect completion, and a grant
that renews itself and persists every refreshed token back to disk. Package
`googletest` beside it is a fake Google token endpoint for tests. Module
`github.com/larsartmann/go-google-oauth`, Go 1.27, public, MIT, flat layout
(no `internal/`, no `pkg/`).

## Consumers

Three private in-house services consume this library. Their adapters live in
their private repositories, so this public file names none of them.

## Commands

```bash
go test -race -count=1 ./...
go vet ./...
golangci-lint run ./...
erraudit lint ./... --max --disable stdlib_constructor --disable generic_return  # strict audit; exit 0 is the gate
go test -count=1 ./... -coverprofile=coverage.out -covermode=atomic && go tool cover -func=coverage.out | tail -1  # coverage; floor 90%
dprint check .  # markdown format gate (fmt to fix)
govulncheck ./...
art-dupl --sort total-tokens -t 1 --suggest-generics .  # dedup audit; 2026-12-28 over 48 files: 156 groups, 0 actionable (142 non-actionable boilerplate, 14 filtered single-statement test idioms); art-dupl check . must stay 0 new groups against the committed baseline
```

The dedup audit's filtered and non-actionable groups were inspected once
(2026-12-28): the filter hides the test-file idioms (`t.Parallel()`,
`t.Helper()`, one-line error guards, lock pairs) and the example/test
preambles — the Example preambles are pinned verbatim by the readme gate, so
extracting them would break the gate; no harmful clone hides behind the
filter.

`govulncheck` needs Go 1.27.5 or newer: on 1.27.4 it reports five standard
library findings (GO-2026-7052 among them) that 1.27.5 fixes. CI installs the
newest 1.27 patch from `go.mod`; a local red scan on an older patch is the
toolchain, not this module.

## Layout

| File                        | Content                                                                                       |
| --------------------------- | --------------------------------------------------------------------------------------------- |
| `doc.go`                    | the package doc: the flow's four parts and the deliberate non-goals                           |
| `client.go`                 | `LoadClient`, `CallbackFor`, `IsLoopbackHost`, endpoint resolution                            |
| `errors.go`                 | the seventeen package sentinels, `GrantRevoked` and `Cause`                                   |
| `store.go`                  | the `Store` interface and `SignInRecord`                                                      |
| `filestore.go`              | `FileStore` and the on-disk formats                                                           |
| `fileerror.go`              | `FileError`: the read-vs-parse classification of file loads (`FileRead`, `FileParse`)         |
| `grantfile.go`              | `LoadGrantFile`/`SaveGrantFile`: the context-free grant file helpers                          |
| `signin.go`                 | `BeginSignIn`, `MatchesSignIn`, `ParseRedirect`, `CompleteSignIn*`                            |
| `grant.go`                  | `Grant`, the persisting token source, `LoadGrant`                                             |
| `loopback.go`               | `RunLoopbackSignIn`, the one-shot loopback receiver                                           |
| `courtesy.go`               | the courtesy pages the receiver answers the browser with (`courtesyKind`, renderer, template) |
| `pasteflow.go`              | `RunPasteSignIn`, the paste sign-in (`ErrPaste`, `ErrConsentRefused`)                         |
| `googletest/googletest.go`  | the fake Google server: lifecycle, credentials, failure modes, recording                      |
| `googletest/tokenserver.go` | the token endpoint: PKCE-verified codes, grants, `ParseAuthURL`, `RedirectURL`                |
| `*_test.go`                 | the tests of both packages                                                                    |
| `api_freeze_test.go`        | pins the exact exported surface of `googleoauth` and `googletest`                             |
| `docs/`                     | `DOMAIN_LANGUAGE.md` and the guide `add-a-google-grant.md`                                    |

## On-disk contract (frozen)

- The token file `<tokenPath>` holds `encoding/json/v2` of an `oauth2.Token`,
  written with permission 0600.
- The sign-in record at `<tokenPath>.state` holds JSON
  `{state, verifier, redirect_uri}`, written with permission 0600.
- A legacy bare-state record (an empty or non-JSON body) still decodes, to a
  record that carries only the state.
- Directories are created with permission 0700.
- Every write goes through go-atomic-write (`atomicwrite.WriteWithPerm`).

## Record lifecycle

- `BeginSignIn` writes the record.
- A matching redirect consumes it once: `CompleteSignIn*` clears it after the
  constant-time state match succeeds.
- A stale or forged redirect leaves it: `ErrStaleSignIn` removes nothing.
- The loopback runner clears it on every exit (success, server error, or
  context end); its receiver reads headers within 5 seconds and drains within
  1 second, bounds that hold for the courtesy page bodies.
- The paste flow keeps it until completion, so the operator can retry.

## Google redirect rules

- A Desktop (`installed`) client redirects to loopback only, at any port; the
  receiver answers at its root and the path is dropped.
- A Web client redirects to exactly one registered URI, matched exactly.
- `.lan` and `.local` hosts never work: Google authorizes automatic returns
  only under a public-suffix TLD.
- While the OAuth app is in Testing status, a Desktop client's consent expires
  after 7 days; that is how grants die and why re-consent exists.

## Error contract

- Sentinels are plain stdlib `errors.New` values in one package-level var
  block; match them with `errors.Is`.
- A load failure of a built-in file seam (`LoadClient`, `FileStore.LoadGrant`,
  `FileStore.LoadSignIn`) carries a `*FileError` (`FileRead` or `FileParse`
  beside the path and cause) inside its sentinel join: consumers classify
  read-vs-parse with `errors.AsType[*FileError]`, and the underlying
  `*fs.PathError` stays reachable through `FileError.Unwrap`. Writes carry
  no `FileError`.
- Wrapping keeps the cause (`fmt.Errorf("...: %w", err)`); a sentinel and its
  cause travel together via two `%w`
  (`fmt.Errorf("%w: %w", ErrNoGrant, err)`), and `Cause(err, sentinel)`
  hands that cause to a consumer that re-wraps it: the cause beside the
  sentinel in the deepest join that holds it, seen through plain wraps and
  through a consumer's own joins above.
- Every failure of a flow carries exactly one package sentinel:
  `LoadClient` answers `ErrCredentialsLoad` or `ErrNoCredentials`,
  `ParseRedirect` answers `ErrRedirectNoCode` or `ErrRedirectNoState`,
  `RunLoopbackSignIn` answers `ErrLoopback` or the sentinel of the step that
  failed, `RunPasteSignIn` answers `ErrPaste`, `ErrConsentRefused` or the
  sentinel of the step that failed, and a sign-in that cannot complete is
  `ErrNoSignIn` (absent or
  corrupt record; the cause tells which), `ErrStaleSignIn`, `ErrExchange`,
  `ErrNoRefreshToken` or `ErrStoreWrite`. The one-sentinel walk
  (`sentinel_contract_test.go`) pins the claim: it drives every flow into a
  failure and counts the exported sentinels each error matches.
- Two seams answer without a sentinel by design: a `Store` answers its own
  error (the flow wraps it), and a failed refresh that is neither
  `ErrGrantRevoked` nor `ErrClientRejected` is transient (a transport error,
  `slow_down`, any other answer) and a caller may retry it.
- `ErrGrantRevoked` is produced only for `invalid_grant` from an
  `*oauth2.RetrieveError`; `ErrClientRejected` only for `invalid_client` and
  `unauthorized_client` from one. Network errors and `slow_down` are neither.
  The `unauthorized_client` half is spec-verified (2026-12-28, RFC 6749
  §5.2): at the token endpoint it is the answer for an authenticated client
  not authorized to use the grant type — a refresh is such a grant — so it
  is owner-action in the Console, not a re-consent; whether real Google
  ever emits it on a refresh was not asked (no live client available), and
  an unmapped code would be inert, so the mapping is kept.
- An operator-facing failure names its fix after the cause, held in a named
  constant beside the wrap site (`revokedHint`, `freshSignInHint`).
  Consumers classify by sentinel, never by message text.
- Plain `erraudit lint --max` fails by design: `--max` also enables the
  `stdlib_constructor` check (it assumes samber/oops) and `generic_return`;
  both contradict this contract and the closed dependency set, so the strict
  audit disables exactly those two.

## Non-negotiable guardrails

- Never import `golang.org/x/oauth2/google` (an in-house decision, recorded privately).
- No `replace` directive in `go.mod`.
- No telemetry or logging dependency; hooks are nil-default func fields.
- No new dependency without an ADR-sized reason (today: `golang.org/x/oauth2`
  and `go-atomic-write`, nothing else).
- The public API is a compatibility contract, pinned by the freeze test.
- Files at most 300 lines.
- Every behaviour change is listed in each consumer's private CHANGELOG.
- Tags are immutable.

## Go notes

- The typed-nil trap bites helper extractions: a concrete nil check like
  `if g.source == nil` does not survive being lifted into a helper that
  takes an interface — a typed nil pointer passed as an interface compares
  non-nil. When a helper receives an interface to nil-check it, keep the
  check on the concrete field, or pass the zero value the helper expects
  (the `hookedSource` extraction in grant.go works because the nil case
  never reaches it as an interface).

## Release checklist

1. All gates green in a quiet machine window, with the machine load noted:
   test, vet, lint, the strict `erraudit` audit, coverage, `dprint` and
   `govulncheck` (on this host run govulncheck as
   `GOTOOLCHAIN=go1.27.5 govulncheck ./...`; the bare command fails on a
   1.27.4 toolchain, not on the module).
2. A dedup audit at the agreed threshold with zero actionable clone
   groups (the dedup pass records the baseline; new actionable groups
   block the release).
3. A CHANGELOG section for the release.
4. An annotated tag.
5. The owner pushes.
