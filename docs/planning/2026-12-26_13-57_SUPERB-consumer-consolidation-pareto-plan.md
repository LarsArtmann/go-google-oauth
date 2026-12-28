# SUPERB Plan: Consolidate Consumer OAuth Code into go-google-oauth

> **Executed.** The SDK-side extractions shipped in v0.3.0 (the paste sign-in,
> `FileError`, `SignInRecordPath`, `LoadGrantFile`, `SaveGrantFile`) and the
> consumer work is recorded in the two status reports of the execution, both
> archived 2026-12-28 with every item verdict-carrying:
> `docs/status/archived/2026-12-27_07-59_consumer-consolidation-execution-and-0.3.0-release-status.md`
> and
> `docs/status/archived/2026-12-27_13-01_backlog-execution-refused-client-reach-and-tag-honesty-status.md`.
> This plan is the intent of record; the reports are the outcome of record.

Born 2026-12-26 13:57 CET from a three-consumer audit. Evidence-first: every
claim below was read in the cited file, not inferred.

## 1. Context

`go-google-oauth` (this repo, v0.2.0) serves three private consumers:
InboxClean (`internal/gmail/auth`), crm (`internal/gcontacts`), pim-sync
(`internal/gcontacts`). The 2026-12-26 audit compared all three adapters
against the SDK's frozen surface and found code living in consumers that
belongs here. pim-sync's own library review
(`pim-sync/docs/review/libs/go-google-oauth.md`, findings F1-F7) plus its
TODO row 96 already asked for two of the extractions; the audit added the
rest.

### Findings (the full list)

| ID | Finding                                                                                                                              | Evidence                                                                                                                                                                                                                                        |
| -- | ------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| A  | Three consumers hand-roll context-free token file helpers over `NewFileStore(path).LoadGrant(context.Background())`                  | crm `LoadToken`/`SaveToken` (`crm/internal/gcontacts/oauth.go:206-240`), pim-sync `LoadStoredToken`/`SaveToken` (`pim-sync/internal/gcontacts/flow.go:108-131`), InboxClean ctx-free seam comments (`consent.go:78-81`)                         |
| B  | pim-sync's 250-line paste flow re-composes what the SDK ships as parts                                                               | `pim-sync/internal/gcontacts/paste.go` (context-safe stdin read :107-162, retry on stray paste, record cleared on every exit :54); InboxClean re-composes completion in its dashboard (`consent.go:109-125`)                                    |
| C  | Six hand-rolled read-vs-parse classifications via `errors.AsType[*fs.PathError]`                                                     | InboxClean `consent.go:48-63`, `auth.go:100-113`, `consent.go:252-266`; crm `mapFileError` (`oauth.go:88-106`); pim-sync `oauth.go:46-57`, `flow.go:187-193`                                                                                    |
| D  | InboxClean re-derives the frozen `<tokenPath>.state` contract                                                                        | `consent.go:24` (`stateFileSuffix`), `:190-192` (`stateFilePath`); the suffix is the SDK's `filestore.go:25`                                                                                                                                    |
| E  | `"Token saved to", tokenPath` printed identically by two consumers                                                                   | crm `oauth.go:145`; pim-sync `flow.go:51`, `paste.go:64`; SDK ROADMAP open question (ROADMAP.md:66-68)                                                                                                                                          |
| F  | Refresh-leg transport knowledge lives in a crm comment                                                                               | `budgetedBase` (`crm/internal/gcontacts/oauth.go:250-266`): x/oauth2's refresh posts through `oauth2.HTTPClient` in ctx, not the client `Grant.HTTPClient` returns; pim-sync's production path sets no refresh budget                           |
| G  | Wrong-account grant persists before identity is known                                                                                | InboxClean TODO row 557 names the SDK fix (verify-before-persist); crm is multi-account, pim-sync per-account                                                                                                                                   |
| H  | InboxClean and crm still pin v0.1.0; both carry pre-v0.2.0 cause-digging copies; InboxClean classifies a refused client as transient | SDK TODO R2; InboxClean `causeBeside` (`auth.go:35-48`); crm `sdkCause` (`oauth.go:114-126`); InboxClean transient branch (`auth.go:153-156`) vs `ErrClientRejected` arriving in v0.2.0 (CHANGELOG.md:52); pim-sync deleted its copy 2026-12-17 |

### Explicitly rejected candidates (checked, consumer-side by design)

Error-family/advice mapping (the SDK delegates it, `doc.go:33-37`),
`ClientSecret` aliases and sentinel re-exports ("cmd never imports the
SDK"), `classifyingTokenSource`, scope constants, `LoginHint` wiring.

## 2. Pareto

- **The 1% that delivers 51%: context-free grant file helpers
  (`LoadGrantFile`/`SaveGrantFile`).** Two functions, asked for by name
  three times, closes the only class where a consumer carries a _parallel
  reader of the frozen on-disk format_ (the invariant the store exists to
  own). Smallest surface, highest drift kill.
- **The 4% that delivers 64%: the 1% + `RunPasteSignIn`.** The
  operator-facing win: dead-grant recovery directly on the headless fleet
  host, ending pim-sync's two-host sops dance for the failure class its
  best advice was written for.
- **The 20% that delivers 80%: the 4% + typed `FileError` + the v0.2.0
  bump wave (R2).** The typed error deletes six duplicated
  classifications; the bump wave fixes InboxClean's live misclassification
  (refused client advised as transient) and deletes two stale
  cause-digging copies, making every later adoption possible at all.
- **The remaining 80% to 100%:** `SignInRecordPath` export, the success
  line ruling, the refresh-transport doc note, the verify-before-persist
  hook (v0.4 lane), pim-sync's googletest failure-mode tests (F4) and the
  doctor refresh-less row alignment.

## 3. Comprehensive plan (30-100 min tasks)

Sorted by importance / impact / effort / customer-value. Every row lists
its gates. The public API is a compatibility contract: any Phase 1 row
touches the freeze oracle and needs a CHANGELOG entry.

| Rank | ID                         | Task (30-100 min)                                                                                                                                                                                                                                                                                                                          | Phase        | Impact                                  | Effort | Customer value                                                                                   | Gate                                                                                |
| ---- | -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------ | --------------------------------------- | ------ | ------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------- |
| 1    | P0-1                       | Bump InboxClean to v0.2.0: `go get`, tidy, vendorHash via `buildflow -s nix-hash-fix --fix`, adopt `googleoauth.Cause` at both sites, delete `causeBeside`, wire `ErrClientRejected` into `classifyingTokenSource` (refused client gets its own rejection class, never transient), private CHANGELOG row                                   | 0            | fixes a live wrong-advice bug           | M      | InboxClean operators get the correct fix text for refused clients                                | race tests, vet, lint, `GOWORK=off` build                                           |
| 2    | P0-2                       | Bump crm to v0.2.0: `go get`, tidy, vendorHash fix, adopt `Cause`, delete `sdkCause`, private CHANGELOG row                                                                                                                                                                                                                                | 0            | deletes a lagging algorithm copy        | M      | crm error causes stay correct under consumer-side joins                                          | build, vet, lint                                                                    |
| 3    | P1-1                       | Implement context-free file helpers `LoadGrantFile(path)` / `SaveGrantFile(path, token)` + tests + freeze oracle + README/CHANGELOG/DOMAIN_LANGUAGE rows                                                                                                                                                                                   | 1            | kills the parallel-format-reader drift  | M      | every consumer drops its hand-rolled wrapper                                                     | freeze, race tests, coverage floor 90                                               |
| 4    | P1-2                       | Implement `RunPasteSignIn(ctx, store, opts, out, read func() string)` beside `RunLoopbackSignIn`: print URL + paste instructions, retry loop on stray paste, refused-consent detection, record cleared on every exit; extract from pim-sync `paste.go`; tests over `googletest` (happy, stray paste, declined, ctx cancel) + freeze + docs | 1            | headless recovery becomes one call      | L      | pim-sync (and any future consumer) recovers dead grants on the fleet host without the sops dance | freeze, race tests, courtesy/record lifecycle pins                                  |
| 5    | P1-3                       | Typed file-error contract: design + implement `FileError{Kind: FileRead\|FileParse, Path, Err}` returned (wrapped, sentinel contract intact) by `LoadClient`, `FileStore.LoadGrant`, `FileStore.LoadSignIn`; `fs.ErrNotExist` still reachable; tests for read vs parse across all three loaders + freeze + docs                            | 1            | deletes six duplicated classifications  | M      | adapters shrink; read-vs-parse becomes a type switch, not cause archaeology                      | freeze, race tests, compat test that old `AsType[*fs.PathError]` matches still hold |
| 6    | P1-4                       | Export `SignInRecordPath(tokenPath string) string` + test + freeze + one-line docs                                                                                                                                                                                                                                                         | 1            | tiny; stops contract re-derivation      | S      | InboxClean drops `stateFileSuffix`                                                               | freeze                                                                              |
| 7    | P1-5                       | Success-line ruling (ROADMAP open question) and, if yes, SDK-owned "Grant saved to <path>" line on loopback + paste completion; update consumer output pins                                                                                                                                                                                | 1            | removes a duplicated print              | S      | consistent terminal output across consumers                                                      | freeze (if exported), output-pin tests                                              |
| 8    | P1-6                       | Refresh-transport doc note in `doc.go` + README: the `oauth2.HTTPClient` ctx seam bounds the refresh leg (crm's `budgetedBase` knowledge, 12 lines)                                                                                                                                                                                        | 1            | documents a footgun the SDK already has | S      | consumers stop re-discovering the hung-token-endpoint wedge                                      | dprint, docs review                                                                 |
| 9    | P2-1                       | pim-sync adopts the new surface: route `doctorToken` through `LoadGrantFile`, reduce `SaveToken` to a test shim or delete, replace `paste.go` choreography with `RunPasteSignIn`, delete `awaitPastedRedirect`/`completePasted`/`printPasteInstructions`/`redirectAddress`, re-point paste tests, gates                                    | 2            | adapter shrinks by ~200 lines           | M      | one reader and one writer of the token format; advice classes unchanged                          | race tests, vet, lint, coverage                                                     |
| 10   | P2-2                       | crm adopts `LoadGrantFile`/`SaveGrantFile` + `FileError`: delete `LoadToken`/`SaveToken` bodies and `mapFileError`'s cause digging, gates                                                                                                                                                                                                  | 2            | adapter shrinks                         | M      | crm rides the sentinel contract for free                                                         | build, vet, lint                                                                    |
| 11   | P2-3                       | InboxClean adopts helpers + `FileError` + `SignInRecordPath`: delete `stateFilePath`, `loadOAuthClient`'s and `noTokenError`'s classifications, gates                                                                                                                                                                                      | 2            | adapter shrinks                         | M      | InboxClean matches the other two adapters                                                        | race tests, vet, lint                                                               |
| 12   | P2-4                       | pim-sync googletest failure-mode tests (review F4): `FailWith("invalid_client")` end-to-end for the refused-client advice class, `WithholdRefreshToken` pinning raw `ErrNoRefreshToken`; align `doctor.go:129` with the store contract or mark it the legacy-file check                                                                    | 2            | closes the unpinned advice branches     | S      | both operator-visible classifications proven against the real Google answers                     | race tests                                                                          |
| 13   | P1-7 (optional, v0.4 lane) | Verify-before-persist hook: `SignInOptions.ValidateGrant func(ctx, token) error` run between `exchangeCode` and `saveNewGrant` (`signin.go:214-219`); on failure the record is cleared, the grant never stored, a new sentinel names the refusal; design + implement + tests + freeze + docs                                               | 1 (optional) | closes the wrong-account grant hole     | L      | no wrong-account grant ever reaches a token file in any consumer                                 | freeze, race tests, record-lifecycle pins                                           |
| 14   | P3-1                       | Release v0.3.0: version decision (v0.3.0, features), CHANGELOG section, all gates green in a quiet machine window (test, vet, lint, strict `erraudit`, coverage floor 90, dprint, `GOTOOLCHAIN=go1.27.5 govulncheck`), dedup audit at the agreed threshold with zero actionable clones                                                     | 3            | release gate                            | M      | a taggable state                                                                                 | every gate                                                                          |
| 15   | P3-2                       | Cut the release: annotated tag (immutable), release verification, then the consumer cascade: pim-sync to v0.3.0 (helpers + paste), P0 rows' consumers re-verified, private CHANGELOG rows in all three consumers, `buildflow -s nix-hash-fix --fix` per consumer                                                                           | 3            | lands the value                         | M      | operators get the features                                                                       | consumer gates                                                                      |

## 4. Micro plan (each task max 12 min)

Same content, execution-sized. Order is the execution order within each
phase; phases stay strictly ordered (P0 before P1 before P2 before P3).

| #    | Task (max 12 min)                                                                                                                                                                                                                                                         | From |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---- |
| 0.1  | InboxClean: `go get github.com/larsartmann/go-google-oauth@v0.2.0`, `go mod tidy`                                                                                                                                                                                         | P0-1 |
| 0.2  | InboxClean: swap both `causeBeside` call sites to `googleoauth.Cause`, delete `causeBeside` + its test                                                                                                                                                                    | P0-1 |
| 0.3  | InboxClean: `classifyingTokenSource` gains the `ErrClientRejected` branch (its own rejection class, fix text "check the OAuth client in the Cloud Console"), test it with `googletest.FailWith` if the harness allows, else a hand-wrapped sentinel pinned to identity    | P0-1 |
| 0.4  | InboxClean: `buildflow -s nix-hash-fix --fix`, `GOWORK=off go build ./...`, `go mod verify`                                                                                                                                                                               | P0-1 |
| 0.5  | InboxClean: `go test -race -count=1 ./...` + vet + lint; fix fallouts                                                                                                                                                                                                     | P0-1 |
| 0.6  | InboxClean: private CHANGELOG row (behaviour change: refused-client advice class)                                                                                                                                                                                         | P0-1 |
| 0.7  | crm: `go get ...@v0.2.0`, `go mod tidy`                                                                                                                                                                                                                                   | P0-2 |
| 0.8  | crm: swap `sdkCause` call sites to `googleoauth.Cause`, delete `sdkCause` + `sdkJoinedSize`                                                                                                                                                                               | P0-2 |
| 0.9  | crm: build + vet + lint + focused gcontacts tests                                                                                                                                                                                                                         | P0-2 |
| 0.10 | crm: `buildflow -s nix-hash-fix --fix` + private CHANGELOG row                                                                                                                                                                                                            | P0-2 |
| 1.1  | Design ruling: helpers are package functions (not methods), nil-token refused with `errNilGrant` semantics, no context anywhere in the signatures                                                                                                                         | P1-1 |
| 1.2  | Implement `LoadGrantFile(path) (*oauth2.Token, error)` delegating to `FileStore`                                                                                                                                                                                          | P1-1 |
| 1.3  | Implement `SaveGrantFile(path, token) error` delegating to `FileStore`                                                                                                                                                                                                    | P1-1 |
| 1.4  | Tests: missing file (`fs.ErrNotExist` + `ErrNoGrant`), corrupt body, happy round-trip, nil token                                                                                                                                                                          | P1-1 |
| 1.5  | Freeze oracle: add the two declarations, raise `surfaceDeclarationsPerPackage`, run the freeze test                                                                                                                                                                       | P1-1 |
| 1.6  | README example block (byte-pinned to an Example function), CHANGELOG `[Unreleased]` row, DOMAIN_LANGUAGE row, guide section                                                                                                                                               | P1-1 |
| 1.7  | Design ruling: `RunPasteSignIn` signature `func (c Client) RunPasteSignIn(ctx, store Store, opts SignInOptions, out io.Writer, read func() string) error`; the `read` func is the consumer's blocking stdin seam; SDK owns retry, prompting, completion, record lifecycle | P1-2 |
| 1.8  | Implement: BeginSignIn, print URL + redirect expectation (port pim-sync's `printPasteInstructions` incl. `redirectAddress`), prompt line                                                                                                                                  | P1-2 |
| 1.9  | Implement: retry loop (empty line and non-redirect lines ask again via `ParseRedirect` + `consentRefused` detection), `CompleteSignIn` on a match                                                                                                                         | P1-2 |
| 1.10 | Implement: `defer store.ClearSignIn(context.WithoutCancel(ctx))` on every exit; success line per the P1-5 ruling                                                                                                                                                          | P1-2 |
| 1.11 | googletest tests: happy paste, stray line asks again, declined consent ends with `ErrRedirectNoCode`, ctx cancel returns without parking the read                                                                                                                         | P1-2 |
| 1.12 | Freeze + README/CHANGELOG/DOMAIN_LANGUAGE rows + guide "headless consent" section                                                                                                                                                                                         | P1-2 |
| 1.13 | Design `FileError`: kind enum `FileRead`/`FileParse`, `Path`, wrapped `Err`; `Unwrap` hands `Err`; compat proof: `errors.Is` sentinels unchanged, `errors.AsType[*fs.PathError]` still matches through it, `Cause(err, sentinel)` still answers the innermost cause       | P1-3 |
| 1.14 | Implement `FileError` in a new `fileerror.go` (file ceiling: filestore.go is near 300 lines)                                                                                                                                                                              | P1-3 |
| 1.15 | Wrap the read and decode failures in `filestore.go` (grant + sign-in record) and `client.go` (credentials); keep the hints and the sentinel joins byte-identical in message shape                                                                                         | P1-3 |
| 1.16 | Tests: read vs parse for credentials, grant, sign-in record; the three compat assertions from 1.13 as a pinned test                                                                                                                                                       | P1-3 |
| 1.17 | Freeze + CHANGELOG row + docs row                                                                                                                                                                                                                                         | P1-3 |
| 1.18 | Implement `SignInRecordPath(tokenPath string) string` (one line over `stateFileSuffix`) + test + freeze                                                                                                                                                                   | P1-4 |
| 1.19 | Write the success-line ruling into ROADMAP "Decided" (owner call: SDK owns the line or not); if yes, implement in loopback + paste completion and update the consumer pins                                                                                                | P1-5 |
| 1.20 | doc.go + README refresh-transport note: "the refresh leg posts through the `oauth2.HTTPClient` client in ctx, not through `Grant.HTTPClient`'s transport; bound it there"                                                                                                 | P1-6 |
| 1.21 | (v0.4 lane, only on demand) Design + implement `SignInOptions.ValidateGrant`, new sentinel `ErrGrantRejected`, record cleared on refusal, tests                                                                                                                           | P1-7 |
| 2.1  | pim-sync: bump go.mod to the new tag, tidy                                                                                                                                                                                                                                | P2-1 |
| 2.2  | pim-sync: `doctorToken` routes through `LoadGrantFile` + `mapStoredGrantError` keeps its wording via `FileError`                                                                                                                                                          | P2-1 |
| 2.3  | pim-sync: delete `LoadStoredToken`; `SaveToken` reduced to the test shim or deleted with its fixtures updated                                                                                                                                                             | P2-1 |
| 2.4  | pim-sync: `RunAuthFlowPaste` body becomes one `RunPasteSignIn` call + advice mapping                                                                                                                                                                                      | P2-1 |
| 2.5  | pim-sync: delete `awaitPastedRedirect`, `completePasted`, `printPasteInstructions`, `redirectAddress`, `pastePrompt`                                                                                                                                                      | P2-1 |
| 2.6  | pim-sync: paste tests re-pointed at the SDK flow (stray-paste and declined cases ride the SDK's behavior now)                                                                                                                                                             | P2-1 |
| 2.7  | pim-sync: race tests + vet + lint + `buildflow -s nix-hash-fix --fix`                                                                                                                                                                                                     | P2-1 |
| 2.8  | crm: adopt helpers + `FileError` in `oauth.go`, delete the hand-rolled bodies                                                                                                                                                                                             | P2-2 |
| 2.9  | crm: build + vet + lint + focused tests + vendorHash fix                                                                                                                                                                                                                  | P2-2 |
| 2.10 | InboxClean: adopt helpers + `FileError` + `SignInRecordPath`; delete `stateFilePath`, the two classifications                                                                                                                                                             | P2-3 |
| 2.11 | InboxClean: race tests + vet + lint + vendorHash fix                                                                                                                                                                                                                      | P2-3 |
| 2.12 | pim-sync: F4 tests — `FailWith("invalid_client")` end-to-end, `WithholdRefreshToken` refusal, doctor row alignment                                                                                                                                                        | P2-4 |
| 3.1  | Version decision row in ROADMAP "Decided" (v0.3.0) + full CHANGELOG section                                                                                                                                                                                               | P3-1 |
| 3.2  | Gates in a quiet window, one per run: `go test -race -count=1 ./...`, `go vet`, `golangci-lint run`, `erraudit lint ./... --max --disable stdlib_constructor --disable generic_return`                                                                                    | P3-1 |
| 3.3  | Coverage `go test -coverprofile=coverage.out -covermode=atomic` floor 90 + `dprint check .` + `GOTOOLCHAIN=go1.27.5 govulncheck ./...`                                                                                                                                    | P3-1 |
| 3.4  | Dedup audit at the agreed threshold: zero actionable clone groups against the recorded baseline                                                                                                                                                                           | P3-1 |
| 3.5  | Annotated tag v0.3.0, release verification (proxy serves it, clean-dir `go get`, `go mod verify`)                                                                                                                                                                         | P3-2 |
| 3.6  | Consumer cascade: pim-sync bump + adapters (2.1-2.7 re-run against the tag), InboxClean/crm re-verified on the tag, private CHANGELOG rows in all three                                                                                                                   | P3-2 |

## 5. Execution graph

```mermaid
flowchart TD
    subgraph P0["Phase 0: v0.2.0 bump wave (prerequisite)"]
        A1["0.1-0.6 InboxClean bump<br/>+ Cause + ErrClientRejected"]
        A2["0.7-0.10 crm bump<br/>+ Cause"]
    end

    subgraph P1["Phase 1: SDK v0.3.0 surface"]
        B1["1.1-1.6<br/>LoadGrantFile/SaveGrantFile"]
        B2["1.7-1.12<br/>RunPasteSignIn"]
        B3["1.13-1.17<br/>FileError"]
        B4["1.18 SignInRecordPath"]
        B5["1.19 success line<br/>1.20 transport doc"]
    end

    subgraph P2["Phase 2: consumer adoption"]
        C1["2.1-2.7 pim-sync<br/>helpers + paste"]
        C2["2.8-2.9 crm<br/>helpers + FileError"]
        C3["2.10-2.11 InboxClean<br/>helpers + FileError + path"]
        C4["2.12 pim-sync F4 tests"]
    end

    subgraph P3["Phase 3: release + cascade"]
        D1["3.1-3.4 gates + dedup"]
        D2["3.5-3.6 tag + consumer cascade"]
    end

    A1 --> P1
    A2 --> P1
    B1 --> C1
    B1 --> C2
    B1 --> C3
    B2 --> C1
    B3 --> C2
    B3 --> C3
    B3 --> C1
    B4 --> C3
    P1 --> C4
    C1 --> D1
    C2 --> D1
    C3 --> D1
    C4 --> D1
    D1 --> D2
```

## 6. Guardrails (the "do not Verschlimmbesser" list)

- The freeze test (`api_freeze_test.go`) is the contract: every Phase 1
  addition updates the oracle and `surfaceDeclarationsPerPackage`, never
  removes a line. Additive only; the three adapters must compile
  unchanged until Phase 2.
- The on-disk contract is frozen (0600 files, 0700 dirs, atomic writes,
  `<tokenPath>.state`): the helpers delegate to `FileStore`, they do not
  re-implement it.
- The dependency set stays closed: `golang.org/x/oauth2` and
  go-atomic-write, nothing else. `RunPasteSignIn` takes a `read func()`
  instead of growing a terminal or TUI dependency.
- pim-sync's record-lifecycle ruling survives extraction: the paste flow
  keeps the record until completion and clears it on every exit; a stale
  or forged redirect never destroys the in-flight sign-in.
- Files at most 300 lines, functions at most 30 where a split is natural;
  `fileerror.go` is new rather than growing `filestore.go`.
- Every consumer behaviour change lands in that consumer's private
  CHANGELOG (house guardrail); tags here are immutable; the owner pushes
  tags.
- InboxClean and crm bumps ride `buildflow -s nix-hash-fix --fix`, never a
  pasted vendorHash.

## 7. What stays out

The rejected candidates (Section 1), the documentation website (ROADMAP),
a vault-backed Store (lives in go-credentials-store on demand), the
revocation hook (its own ROADMAP idea, separate demand gate), and any
consumer-side error-family reshaping beyond what the adoption rows name.
