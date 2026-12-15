# Status report: CI wiring, contract pins, and the consumer note

**Created:** 2026-12-15 12:19 CET (Monday) · Crush session (continuation of
the 22:40 consumer-bump session) · backlog basis: this session's work since
the 22:40 report — the TODO_LIST rows it routed, the sibling reports on
disk, and the gate verdicts at edit time.

## Scope

**Describes:** `git rev-parse --short HEAD` = `e8efcd7` at report time. The
work: the CI wiring (docs-gates and the strict erraudit audit), seven new
contract and failure-path tests, the closure of ten TODO rows, the route-
before-close arrow maintenance across four status reports, and the durable
echo-ruling record on the consumer side.

**Verified this session, with fresh commands (all exit 0 unless named):**
`go test -race -count=1 ./...` (both packages), `go vet ./...`,
`golangci-lint run ./...` (0 issues after the wsl/gci/golines fixes),
`erraudit lint ./... --max --disable stdlib_constructor --disable
generic_return`, `dprint check .`, coverage **94.3%** (floor 90%),
`docs-gates run .` **PASS** after every arrow change, the pinned CI tools
reproduced locally (`go run github.com/Artmann-Technologies/docs-gates/
cmd/docs-gates@v0.6.0 run .` → PASS; `go run
github.com/larsartmann/erraudit/cmd/erraudit@v0.8.0 lint ./... --max …` →
clean), the ci.yml YAML shape (parser), and the full 20-package pim-sync
suite (the only non-ok line is the benign `[no test files]` marker).

**NOT verified, and why:** remote CI on the new steps (not attempted this
session; the runs that exist predate them), real-browser rendering (no
chromium; Q17), real Google's `unauthorized_client` answer (Q14; needs
credentials), the peer sessions' concurrent edits (three TODO rows and one
report were rewritten mid-session by peers; the gates caught every drift),
and `erraudit lint --type-aware` on the SDK after the final test additions
(the pinned `--max` pair ran green; the type-aware gate ran earlier in the
session, before the last test file).

## a) FULLY DONE

1. **docs-gates wired into CI (Q22)**: ci.yml gains a dedicated `docs` job
   running `go run github.com/Artmann-Technologies/docs-gates/cmd/
   docs-gates@v0.6.0 run .` — the corpus can no longer go red unobserved.
   The pinned version was reproduced locally first (PASS on this repo).
2. **Strict erraudit audit in CI (Q15)**: the lint job runs the exact
   pinned command (`go run github.com/larsartmann/erraudit/cmd/erraudit@
   v0.8.0 lint ./... --max --disable stdlib_constructor --disable
   generic_return`), reproduced locally first (clean). The word "gate" is
   now true.
3. **Sentinel contract test (Q12)**: `TestSentinelsArePlainPrefixedErrors`
   scans errors.go and fails if any exported sentinel is assigned anything
   but a plain `errors.New` or lacks the `googleoauth:` prefix.
4. **README sentinel lockstep test (Q11)**:
   `TestReadmeSentinelTableMatchesTheExportedSet` pins the README table to
   the exported set in BOTH directions (no ghost rows, no missing rows).
5. **300-line guard test (Q9)**: `TestNoGoFileExceeds300Lines` walks every
   Go file (testdata and dot-dirs skipped) and fails over the house cap —
   the rule AGENTS states is now mechanized.
6. **Stale-state fix clause pinned (Q7)**:
   `TestStaleSignInNamesItsFix` pins the "begin a new sign-in" clause of
   `ErrStaleSignIn`.
7. **LoadClient permission-denied test (Q6)**:
   `TestLoadClientPermissionDenied` pins `ErrCredentialsLoad` over
   `fs.ErrPermission` (skips under root, where permissions cannot deny).
8. **Zero-Client loopback test (Q8)**: `TestRunLoopbackSignInZeroClient`
   pins the zero-`Client` path through `RunLoopbackSignIn` to
   `ErrNoRedirectURI` with the loopback hint text, and that no record or
   token file is left behind.
9. **ErrNoRefreshToken file-unchanged test (Q5)**:
   `TestCompleteSignInLeavesExistingGrantUntouchedWithoutRefreshToken`
   completes one grant, then a second consent with the fake's
   `WithholdRefreshToken` refuses with `ErrNoRefreshToken` while the stored
   grant stays byte-identical and the record clears.
10. **Ten TODO rows closed** (Q5, Q6, Q7, Q8, Q9, Q11, Q12, Q15, Q22, Q30)
    with their work landed; my Q28 collision with the peer's same-numbered
    row was renumbered to Q30.
11. **Route-before-close maintenance**: every arrow that cited a closed row
    was struck with done verdicts in the same change — across this
    session's 22:40 report AND the 2026-12-06, 07-41 and 22:04 reports,
    whose rows cited the same TODO rows. The audit-all gate named each one;
    all are resolved.
12. **Durable echo-ruling record (Q30)**: the adapter's `RunAuthFlowScopes`
    doc comment (pim-sync `internal/gcontacts/flow.go`) now carries the
    ruling — SDK progress output echoes through `out` untouched; advice
    formatting covers run-ending errors only.
13. **Lint findings from the new tests fixed**: the three wsl_v5, one gci
    and one golines finding the new test code introduced were auto-fixed
    (`buildflow -s golangci-lint --fix`), back to the 0 baseline.
14. **Final gate battery green**: test -race, vet, lint 0, erraudit, dprint,
    coverage 94.3%, docs-gates PASS (go-google-oauth), and the full
    pim-sync suite, vet, lint and type-aware erraudit on the v0.2.0 bump.

## b) PARTIALLY DONE

1. **Remote CI verification**: the new `docs` job and erraudit step are
   pushed but no run has executed them yet; the local reproductions stand
   in. The first real run needs a push triage (remote CI history: the
   billing blocker was resolved for this repo — the release runs went
   green — so the next push should run them).
2. **Q14 (real `unauthorized_client`)**: the SDK-side mapping and the
   consumer advice class are pinned by tests against the fake's answer;
   the REAL Google answer remains unverified until credentials exist.
3. **pim-sync docs-gates**: freshness/annotate/routing pass; the cadence
   gate stays red until D1's archive ritual (ticketed in pim-sync's
   TODO_LIST, not this repo's).
4. **The 22:04 peer report** was in flight while this session edited
   sibling reports; its ledger rows pointing at closed Q rows were struck
   with evidence, but the file itself was the peer's live edit target —
   the final state is verified by the green battery, not by agreement with
   the peer.

## c) NOT STARTED

1. Q1 (one-sentinel contract test walking every flow) — the largest
   remaining quality row.
2. Q3/Q4 (ErrLoopback bind and server tests) — both need an unexported
   listen/serve seam before they can force the failures.
3. Q10 (split the four ceiling test files: guards_test.go at 300,
   filestore_test.go and loopback_test.go at ~250+).
4. Q13 (the runnable Cause Example with its README block).
5. Q16 (erraudit upstream opt-in, repo: erraudit), Q17 (browser check),
   Q23-Q25 (clone-group inspections and art-dupl numbers), Q26/Q27 (the
   two docs-gates upstream features), Q29 (the private sentinel home).
6. Everything owner-decision-shaped: the ROADMAP open questions (post-tag
   version, prerelease flag, fake-server benchmark, mismatch semantics,
   success line, page language, waiting-line order, redirect echo, cleanup
   silence, fix-clause budget, Store sentinel, persist observability) and
   R2's two off-host consumers.

## d) TOTALLY FUCKED UP

Nothing broken: every gate named in the scope line is green on the final
tree. Honest mistakes of this session:

1. **Two of my first test drafts were wrong about the SDK** — Q5's first
   draft used `CompleteSignInWithCode` for a paste-flow record, whose
   record carries an empty `redirect_uri`, which the fake Google answers
   `invalid_grant` for; and my first `errors.Is` sanity check wrapped an
   error by REBUILDING its text (no identity survives). Both were caught
   by the tests themselves (that is what tests are for), and the
   corrected tests now pin the real semantics — including the subtle
   WithCode-vs-paste redirect_uri behavior the row did not know about.
2. **A stale-shape assertion crashed a scripted edit again** (the 22:40
   report's table had been dprint-reflowed between my read and my edit);
   line-indexed edits fixed it. Third occurrence of the same lesson class
   this session-set.
3. **The lint findings I shipped in the new test code** (wsl_v5 ×3, gci,
   golines) reached the final battery before I fixed them — the battery
   caught them, but `buildflow -s golangci-lint` should have run right
   after the test files were written, not after the suite.

## e) WHAT WE SHOULD IMPROVE

1. **Run the lint gate when the code lands, not at the end** — the 5-minute
   `buildflow -s golangci-lint --fix` after each new test file would have
   kept the final battery clean on the first pass.
2. **Probe the API before drafting the test**: Q5's wrong first draft came
   from assuming `WithCode` carries the redirect; a 30-second read of
   `SignInRecord.RedirectURI` ("empty means the operator pastes") would
   have saved the round trip.
3. **Route-before-close is a discipline, not a gate escape**: closing ten
   rows staled arrows in THREE other reports; the audit-all gate found
   them, but the closure change should have swept `docs/status/` for
   citing arrows first (`grep -l "row-title" docs/status/`).
4. **Peer sessions and this session both mint Q-numbered rows
   independently** (two Q28s collided); a row-creation tail check
   (`grep -oE '\| Q[0-9]+' TODO_LIST.md | sort -u`) before minting avoids
   the renumber.
5. **The `go run tool@version` CI pattern works well** — it pins the tool,
   needs no install step, and was reproduced locally first; keep it for
   the next tool the repo adopts.
6. **`go install` into GOBIN is yolo-blocked on this host** — `go run
   module@version` does the same verification without the blocked command;
   stop reaching for `go install` in scratch verification.

## f) Up to 50 things we should get done next

Every item routes to a living row or carries a skip marker; nothing is
entombed.

| #  | Next thing                                                                                           | Route                                                                                                         |
| -- | ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------- |
| 1  | One-sentinel contract test walking every flow (Q1)                                                   | **→ routed to TODO_LIST Quality gaps section, the "One-sentinel contract test" row**                          |
| 2  | ErrLoopback bind test behind an unexported listen seam (Q3)                                          | **→ routed to TODO_LIST Quality gaps section, the "ErrLoopback bind test" row**                               |
| 3  | ErrLoopback server test (Q4)                                                                         | **→ routed to TODO_LIST Quality gaps section, the "ErrLoopback server test" row**                             |
| 4  | Split the four ceiling test files (Q10)                                                              | **→ routed to TODO_LIST Quality gaps section, the "Split test files at the ceiling" row**                     |
| 5  | Runnable Cause Example with its README block (Q13)                                                   | **→ routed to TODO_LIST Quality gaps section, the "Cause Example" row**                                       |
| 6  | Verify real Google's `unauthorized_client` answer (Q14)                                              | **→ routed to TODO_LIST Quality gaps section, the "Verify unauthorized_client" row**                          |
| 7  | erraudit upstream opt-in (Q16, repo: erraudit)                                                       | **→ routed to TODO_LIST Quality gaps section, the "erraudit upstream opt-in" row**                            |
| 8  | Real-browser check of the courtesy pages (Q17)                                                       | **→ routed to TODO_LIST Quality gaps section, the "Courtesy page browser check" row**                         |
| 9  | Inspect the 7 filtered suppressed art-dupl groups (Q23)                                              | **→ routed to TODO_LIST Quality gaps section, the "Inspect the 7 filtered suppressed" row**                   |
| 10 | Spot-check the 106 non-actionable clone groups (Q24)                                                 | **→ routed to TODO_LIST Quality gaps section, the "Spot-check a sample of the 106" row**                      |
| 11 | art-dupl numbers into AGENTS from a reproduced baseline (Q25)                                        | **→ routed to TODO_LIST Quality gaps section, the "Record the `art-dupl --type-aware -t 1` numbers" row**     |
| 12 | Annotator item-end route placement (Q26, repo: docs-gates)                                           | **→ routed to TODO_LIST Quality gaps section, the "Annotator: place a routed verdict" row**                   |
| 13 | Arrow-cites-removed-row guard (Q27, repo: docs-gates)                                                | **→ routed to TODO_LIST Quality gaps section, the "docs-gates guard: no routed arrow" row**                   |
| 14 | Cause nil-element join test (peer Q28)                                                               | **→ routed to TODO_LIST Quality gaps section, the "Cause nil-element join test" row**                         |
| 15 | Private sentinel home consolidation (Q29)                                                            | **→ routed to TODO_LIST Quality gaps section, the "Private sentinel home" row**                               |
| 16 | R2 for the two off-host consumers                                                                    | **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump for the remaining private consumers" row** |
| 17 | pim-sync archive ritual (D1, repo: pim-sync)                                                         | <!-- fresh:skip: the row lives in the pim-sync repository's TODO_LIST -->                                     |
| 18 | Post-tag version ruling (v0.2.1 vs v0.3.0)                                                           | **→ routed to ROADMAP Open questions section, the "Post-tag version" item**                                   |
| 19 | GitHub release prerelease flag ruling                                                                | **→ routed to ROADMAP Open questions section, the "Release prerelease flag" item**                            |
| 20 | Fake-server benchmark decision                                                                       | **→ routed to ROADMAP Open questions section, the "Fake-server benchmark" item**                              |
| 21 | Redirect-address echo ruling                                                                         | **→ routed to ROADMAP Open questions section, the "Redirect-address echo" item**                              |
| 22 | Silent cleanup failure ruling                                                                        | **→ routed to ROADMAP Open questions section, the "Silent cleanup failure" item**                             |
| 23 | Fix-clause length budget ruling, then the hint re-audit                                              | **→ routed to ROADMAP Open questions section, the "Fix-clause length budget" item**                           |
| 24 | Store sentinel ownership ruling                                                                      | **→ routed to ROADMAP Open questions section, the "Store sentinel ownership" item**                           |
| 25 | Persist observability ruling                                                                         | **→ routed to ROADMAP Open questions section, the "Persist observability" item**                              |
| 26 | Waiting-line order ruling                                                                            | **→ routed to ROADMAP Open questions section, the "Waiting-line order" item**                                 |
| 27 | Success-line ownership ruling                                                                        | **→ routed to ROADMAP Open questions section, the "Success-line ownership" item**                             |
| 28 | Page language ruling                                                                                 | **→ routed to ROADMAP Open questions section, the "Page language" item**                                      |
| 29 | Mismatch status semantics ruling (403 vs 200)                                                        | **→ routed to ROADMAP Open questions section, the "Mismatch status semantics" item**                          |
| 30 | Exchange-code classification (ROADMAP fuel)                                                          | **→ routed to ROADMAP Ideas section, the "Exchange-code classification" item**                                |
| 31 | Context-free file helpers (ROADMAP fuel)                                                             | **→ routed to ROADMAP Ideas section, the "Context-free file helpers" item**                                   |
| 32 | Revocation hook (ROADMAP fuel)                                                                       | **→ routed to ROADMAP Ideas section, the "Revocation hook on the grant" item**                                |
| 33 | Constructor from parts, Vault store, opt-in pages, docs site (ROADMAP fuel)                          | **→ routed to ROADMAP Ideas section, the "Constructor from parts for env-held credentials" item**             |
| 34 | Loopback UX doctrine note (ROADMAP idea)                                                             | **→ routed to ROADMAP Ideas section, the "Loopback UX doctrine note" item**                                   |
| 35 | Triage the first remote CI run that executes the new docs and erraudit steps                         | <!-- fresh:skip: contingent on the next push; the billing blocker is resolved for this repo -->               |
| 36 | Re-run `erraudit lint ./... --type-aware` on the SDK after the final test additions                  | <!-- fresh:skip: standing gate ritual, one command -->                                                        |
| 37 | Sweep `docs/status/` for citing arrows BEFORE closing any future TODO row (e.3)                      | <!-- fresh:skip: standing habit; Q27's guard mechanizes it -->                                                |
| 38 | Mint TODO rows only after a fresh `grep` of existing Q numbers (e.4)                                 | <!-- fresh:skip: standing habit -->                                                                           |
| 39 | Run `buildflow -s golangci-lint --fix` when a test file lands, not at session end (e.1)              | <!-- fresh:skip: standing habit -->                                                                           |
| 40 | Probe the API surface before drafting its test (e.2)                                                 | <!-- fresh:skip: standing habit -->                                                                           |
| 41 | Prefer `go run tool@version` over `go install` for scratch tool verification (e.6)                   | <!-- fresh:skip: standing habit -->                                                                           |
| 42 | Keep release and gate evidence under `~/.cache/<topic>/`                                             | <!-- fresh:skip: standing habit -->                                                                           |
| 43 | Re-verify the guide's code blocks at the next tag                                                    | <!-- fresh:skip: contingent on the next tag -->                                                               |
| 44 | Full battery immediately before the next tag, never cached verdicts                                  | <!-- fresh:skip: contingent on the next tag -->                                                               |
| 45 | Watch pkg.go.dev render the next tag's doc.go                                                        | <!-- fresh:skip: contingent on the next tag -->                                                               |
| 46 | Generate GitHub release notes from the CHANGELOG section (07-41 §e 10)                               | <!-- fresh:skip: contingent on the next release -->                                                           |
| 47 | Consider `scripts/release.sh` when the next release approaches (07-41 §f 45)                         | <!-- fresh:skip: contingent on the next release -->                                                           |
| 48 | Sweep this report's routed arrows if any cited row is renamed or closed                              | <!-- fresh:skip: contingent; Q27's guard mechanizes -->                                                       |
| 49 | Harvest this report's verdicts forward when the open Q rows land (HARVEST runs on the newest report) | <!-- fresh:skip: the standing harvest loop -->                                                                |
| 50 | Re-run the whole battery on both repos after the next peer-session push lands                        | <!-- fresh:skip: contingent on peer pushes -->                                                                |

## g) Questions I cannot figure out myself

1. **Post-tag version ruling**: the commits since `v0.2.0` (courtesy split,
   goldens, contrast/probe tests, dedup pass, CI wiring, ten contract and
   failure-path tests, and on the consumer side the refused-client advice
   class) are unreleased. **v0.2.1 or v0.3.0** — and does the answer change
   if the refused-client advice class ships in the same tag (it is
   consumer-visible behaviour)?
2. **Where do the other two private consumers live?** R2 needs their repo
   names/paths (or a ruling that they adopt the SDK later) — they are not
   on this host, and I will not guess their locations.
3. **For Q17's browser check**: is `nix shell nixpkgs#chromium` on this
   host the blessed path for the render/dark-mode screenshot verification,
   or does the check run on your machine (paste the verdict into the Q17
   row)?
