# Status report: consumer v0.2.0 bump and the corpus rescue

**Created:** 2026-12-14 22:40 CET (Sunday) · Crush session (continuation of the
02:49 loopback-UX session) · backlog basis: this session's own work since the
02:49 report, the three sibling reports on disk, and the TODO_LIST/ROADMAP
state at edit time.

## Scope

**Describes:** `git rev-parse --short HEAD` = `b1c8582` at report time (the
auto-commit daemon holds this session's edits and commits within seconds; the
tree was clean before each gate run). The work: the post-report follow-ups of
the 02:49 UX session, the pim-sync consumer bump to the released v0.2.0, and
bringing the docs-gates corpus back to green after concurrent peer sessions
left stale arrows and an unharvested report.

**Verified this session, with fresh commands (all exit 0 unless named):**
`go test -race -count=1 ./...` (both packages), `go vet ./...`,
`golangci-lint run ./...` (0 issues), `erraudit lint ./... --max` and
`--type-aware`, `dprint check .`, coverage **94.1%** (floor 90%),
`GOTOOLCHAIN=go1.27.5 govulncheck ./...` ("No vulnerabilities found.",
evidence under `~/.cache/go-google-oauth/`), `docs-gates run .` **10/10
PASS** after the rescue, and on the pim-sync side the full 20-package suite,
vet, `buildflow -s golangci-lint --format finding`, and
`erraudit lint ./... --type-aware` — all green on the v0.2.0 bump.

**NOT verified, and why:** real-browser rendering of the courtesy pages (no
chromium on this host; Q17 stays open), the other two private consumers (not
on disk; R2 remains open for them), real Google's `unauthorized_client`
answer (Q14), remote CI at the final HEAD (the release runs are the peer's),
the pim-sync docs-gates battery (red before this session on the cadence gate
— diagnosed as pre-existing time drift and ticketed, not repaired), and the
peer's in-flight 22:04 report (`error-system-verdict-and-cause-robustness`,
modified in the working tree while this report was written — not judged).

## a) FULLY DONE

1. **`courtesy.go` split**: the courtesy pages moved out of `loopback.go`
   (205/99 lines; the two-line headroom risk from the 02:49 report is gone);
   the AGENTS layout table carries the new row.
2. **Golden tests**: `TestCourtesyPagesGolden` pins all three rendered
   documents against `testdata/*.golden` (`UPDATE_COURTESY_GOLDENS=1`
   regenerates) — styling regressions now fail a test, not a code review.
3. **WCAG AA contrast test**: `TestCourtesyPagePaletteMeetsWCAGAA` holds all
   ten light/dark pairs to the 4.5:1 bar (the h1 renders at 20px regular, so
   no large-text allowance); every pair passes, no color change needed.
4. **Favicon/robots probe test**:
   `TestRunLoopbackSignInFaviconProbeAnswersNoSignIn` pins `/favicon.ico`,
   `/robots.txt` and `/` to answer 403 with the no-sign-in page and leave the
   one-shot code untouched for the real redirect.
5. **pim-sync v0.2.0 bump** (R2's pim-sync portion): `go get v0.2.0`; the
   private `sentinelCause` helper is deleted in favor of the SDK's exported
   `Cause` (which opens plain wraps above the join — a real improvement);
   `ErrClientRejected` re-exported in `internal/gcontacts/oauth.go`.
6. **Refused-client advice class** (cmd/pim-sync/advice.go):
   `clientRejectedAdvice()` with the five parts, a `classify()` case, and the
   `grantRevokedNote` → `persistFailureNote` rename so a refused client no
   longer gets the "re-consent" note (its fix is the credentials file /
   Cloud Console); pinned by a new `TestClassifyAdvice` row.
7. **`docs/ERROR_MODEL.md` updated**: the closed advice-class table gains the
   "refused OAuth client" class — this was FORGOTTEN during the bump and
   caught while writing this report (see e.1); fixed within minutes.
8. **Adapter output pin**: pim-sync's `TestRunAuthFlow` now pins the SDK's
   URL header line, the waiting line (with the minted redirect address) and
   the saved-token line — unblocked by the bump, the Q21 row is closed.
9. **pim-sync CHANGELOG**: the bump entry records the consumer-visible
   behaviour changes (Cause adoption, refused-client class, SDK sentinel
   rework and loopback UX riding in).
10. **TODO_LIST rebuilt**: Q18-Q24 closed (their work landed), Q21 closed
    (the pin landed with the bump), Q22-Q27 added from the two peer reports'
    unharvested items, Q28 added for the durable echo-ruling note.
11. **docs-gates corpus rescue**: the 02:49 report's stale arrows (rows this
    session closed) struck with done verdicts; the 07-41 and 04-18 reports
    fully harvested — every §f row now carries a verdict or a routed arrow
    with a quoted living row title; the battery went 10/10 PASS.
12. **ROADMAP questions added**: "Release prerelease flag",
    "Fake-server benchmark", "Post-tag version".
13. **Release checklist hardened** (AGENTS.md): the govulncheck step names
    the `GOTOOLCHAIN=go1.27.5` form (the bare command is red on this host's
    1.27.4 toolchain, not on the module) and a dedup-audit line; the CI patch
    claim (`go 1.27` + setup-go `go-version-file` resolves the newest patch)
    verified against go.mod and ci.yml.
14. **govulncheck reproduced**: `GOTOOLCHAIN=go1.27.5 govulncheck ./...`
    answers "No vulnerabilities found." on this host — the peer's AGENTS
    claim is no longer taken on trust.
15. **`googletest` mutex comment unified**: `issueToken` now says "Callers
    run with s.mu held." like the other three sites.
16. **pim-sync cadence failure diagnosed and ticketed**: the docs-gates
    cadence gate is red because the oldest live report (2026-11-18) crossed
    the 21-day bar with zero strike markers — pre-existing time drift, not
    this session's regression; TODO_LIST row D1 records the annotate-then-
    archive ritual.
17. **Final gate battery** over the finished tree: SDK (test -race, vet,
    lint 0, erraudit, dprint, govulncheck 1.27.5, coverage 94.1%) and
    pim-sync (20 packages, vet, lint, type-aware erraudit) all green.

## b) PARTIALLY DONE

1. **R2 consumer bump**: pim-sync is done end to end; the other two private
   consumers are not on this host, so their CHANGELOG entries, helper
   deletions and adapter fixes remain.
2. **Browser check (Q17)**: attempted — no chromium/chrome binary on this
   host; the pages are verified at the HTTP and parse level (goldens) only.
3. **Waiting-line echo ruling**: decided (echo, advice covers run-ending
   errors only) and struck into the 02:49 report, but the durable consumer-
   side record is still open (Q28).
4. **Q22-Q27**: routed with evidence but none worked yet — they are this
   report's handoff, not its results.
5. **pim-sync docs-gates**: freshness/annotate/routing gates pass; the
   cadence gate stays red until D1's archive ritual runs.

## c) NOT STARTED

1. Q1-Q17 in TODO_LIST (one-sentinel contract test, Cause sibling rule,
   ErrLoopback bind/server tests, 300-line guard test, README sentinel
   lockstep, strict audit in CI, the zero-Client loopback path, …).
2. Q22-Q27 (docs-gates into CI, the two clone-group inspections, art-dupl
   numbers from a reproduced baseline run, the two docs-gates upstream
   features).
3. The archive ritual for pim-sync's docs/status (D1).
4. The real-browser render check (Q17) and real Google's
   `unauthorized_client` answer (Q14).
5. Everything owner-decision-shaped: the eleven ROADMAP open questions
   (redirect echo, cleanup silence, fix-clause budget, Store sentinel,
   persist observability, ClientRejected helper, waiting-line order,
   success line, page language, mismatch semantics, prerelease flag,
   fake-server benchmark, post-tag version).

## d) TOTALLY FUCKED UP

Nothing is broken: every gate named in the scope line is green on the final
tree, and the corpus is 10/10. But two real mistakes happened and were
caught, recorded here honestly:

1. **The ERROR_MODEL contract was forgotten during the bump.** The
   refused-client advice class shipped in code and tests while the closed
   advice-class table — the contract the classifier's own doc comment
   points at — stayed without the new class. A textbook split brain; caught
   during the writing of this report (a18 above) and fixed on the spot. The
   lesson is in e.2.
2. **A TODO_LIST edit script crashed on a stale assumption** (asserted the
   pre-harvest section shape, `AssertionError`), and a later strike failed
   once on a dprint-reflowed table row. Wasted cycles, no damage; the house
   lesson (grep the actual shape before scripted edits) applied twice in one
   session.

Also worth naming: this session raced three concurrent peer sessions. The
peers deleted TODO rows my report's arrows cited (caught by the audit-all
gate), annotated my 02:49 report while I worked (no conflict, verified), and
left a fourth report mid-write. Every collision was caught by a gate, not by
luck — the gates earned their keep today.

## e) WHAT WE SHOULD IMPROVE

1. **Contract docs first**: adding an advice class should START at
   `docs/ERROR_MODEL.md`, not end there — the doc and the classifier are one
   contract, and the test pins only one half of it.
2. **Route-before-close**: closing a TODO row must re-point or strike the
   arrows that cite it in the same change (docs-gates #14 says so; today the
   audit-all gate had to catch it after the fact).
3. **Grep the shape, then script**: every scripted doc edit should begin
   with a fresh `grep` of the exact target — asserted shapes went stale
   twice this session.
4. **Run docs-gates between doc edits**, not only at the end: the corpus
   went red mid-session twice; each intermediate run would have named the
   finding while its cause was still on screen.
5. **`go mod tidy` immediately after any `go get`**: gopls served stale
   "undefined" diagnostics until the tidy/build forced the module reload.
6. **Reproduce before recording**: the govulncheck claim was re-proven with
   a fresh run and the evidence archived under `~/.cache/` — the peer's
   AGENTS note alone was not accepted as verification.
7. **The 04:18/07-41 reports' §f tables** needed per-cell strikes with
   verdicts in the cell — the whole-line strike form used on TODO_LIST is
   the wrong shape for report tables (PARTIAL-row gate).

## f) Up to 50 things we should get done next

Ranked by impact inside each tier; every item routes to a living row (arrow)
or is a marked contingency — nothing here is entombed.

| #      | Next thing                                                                                                                                            | Route                                                                                                                                                                                                                               |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| 1      | One-sentinel contract test (Q1)                                                                                                                       | **→ routed to TODO_LIST Quality gaps section, the "One-sentinel contract test" row**                                                                                                                                                |
| 2      | Cause sibling-rule test (Q2) — resolved by the 22:04 peer session: `Cause` answered the sibling of the wrong join, the fix landed and the row retired | ~~**→ routed to TODO_LIST Quality gaps section, the "Cause sibling rule test" row**~~ done — the peer's fix removes the need (22:04 report §a)                                                                                      |
| 3      | ErrLoopback bind test (Q3) and server test (Q4)                                                                                                       | **→ routed to TODO_LIST Quality gaps section, the "ErrLoopback bind test" row**                                                                                                                                                     |
| ~~4~~  | ~~ErrNoRefreshToken file-unchanged test (Q5)~~                                                                                                        | ~~**→ routed to TODO_LIST Quality gaps section, the "ErrNoRefreshToken file-unchanged test" row**~~ done — `TestCompleteSignInLeavesExistingGrantUntouchedWithoutRefreshToken` pins the byte-identical grant and the cleared record |
| ~~5~~  | ~~LoadClient permission-denied test (Q6)~~                                                                                                            | ~~**→ routed to TODO_LIST Quality gaps section, the "LoadClient permission-denied test" row**~~ done — `TestLoadClientPermissionDenied` pins `ErrCredentialsLoad` over `fs.ErrPermission` (skips under root)                        |
| ~~6~~  | ~~Stale-state message test (Q7)~~                                                                                                                     | ~~**→ routed to TODO_LIST Quality gaps section, the "Stale-state message test" row**~~ done — `TestStaleSignInNamesItsFix` pins the begin-a-new-sign-in fix clause                                                                  |
| ~~7~~  | ~~Zero-Client loopback test (Q8)~~                                                                                                                    | ~~**→ routed to TODO_LIST Quality gaps section, the "Zero-Client loopback test" row**~~ done — `TestRunLoopbackSignInZeroClient` pins the zero-Client path to `ErrNoRedirectURI` with the loopback hint                             |
| ~~8~~  | ~~300-line guard test (Q9) and the ceiling test-file split (Q10)~~                                                                                    | ~~**→ routed to TODO_LIST Quality gaps section, the "300-line guard test" row**~~ done — `TestNoGoFileExceeds300Lines` pins the cap; the ceiling-file split itself stays with the "Split test files at the ceiling" row             |
| ~~9~~  | ~~README sentinel lockstep test (Q11)~~                                                                                                               | ~~**→ routed to TODO_LIST Quality gaps section, the "README sentinel lockstep test" row**~~ done — `TestReadmeSentinelTableMatchesTheExportedSet` pins both directions of the table                                                 |
| ~~10~~ | ~~Sentinel contract test (Q12) and the Cause Example (Q13)~~                                                                                          | ~~**→ routed to TODO_LIST Quality gaps section, the "Sentinel contract test" row**~~ done — `TestSentinelsArePlainPrefixedErrors` pins the plain form and the prefix; the Cause Example stays with the "Cause Example" row          |
| 11     | Verify real Google's `unauthorized_client` answer or map `invalid_client` only (Q14)                                                                  | **→ routed to TODO_LIST Quality gaps section, the "Verify unauthorized_client" row**                                                                                                                                                |
| ~~12~~ | ~~Strict erraudit audit in CI (Q15)~~                                                                                                                 | ~~**→ routed to TODO_LIST Quality gaps section, the "Strict audit in CI" row**~~ done — ci.yml runs the strict `erraudit lint ./... --max` command at the pinned v0.8.0                                                             |
| 13     | erraudit upstream opt-in (Q16, repo: erraudit)                                                                                                        | **→ routed to TODO_LIST Quality gaps section, the "erraudit upstream opt-in" row**                                                                                                                                                  |
| 14     | Real-browser check of the three courtesy pages (Q17)                                                                                                  | **→ routed to TODO_LIST Quality gaps section, the "Courtesy page browser check" row**                                                                                                                                               |
| ~~15~~ | ~~Wire `docs-gates run .` into CI or a pre-commit hook (Q22)~~                                                                                        | ~~**→ routed to TODO_LIST Quality gaps section, the "Wire `docs-gates run .` into CI" row**~~ done — ci.yml gains a docs job running `docs-gates run .` at the pinned v0.6.0                                                        |
| 16     | Inspect the 7 filtered suppressed art-dupl groups (Q23)                                                                                               | **→ routed to TODO_LIST Quality gaps section, the "Inspect the 7 filtered suppressed" row**                                                                                                                                         |
| 17     | Spot-check the 106 non-actionable clone groups (Q24)                                                                                                  | **→ routed to TODO_LIST Quality gaps section, the "Spot-check a sample of the 106" row**                                                                                                                                            |
| 18     | art-dupl numbers into AGENTS Commands from a reproduced baseline (Q25)                                                                                | **→ routed to TODO_LIST Quality gaps section, the "Record the `art-dupl --type-aware -t 1` numbers" row**                                                                                                                           |
| 19     | Annotator item-end route placement (Q26, repo: docs-gates)                                                                                            | **→ routed to TODO_LIST Quality gaps section, the "Annotator: place a routed verdict" row**                                                                                                                                         |
| 20     | Arrow-cites-removed-row guard (Q27, repo: docs-gates)                                                                                                 | **→ routed to TODO_LIST Quality gaps section, the "docs-gates guard: no routed arrow" row**                                                                                                                                         |
| ~~21~~ | ~~Durable echo-ruling note on the consumer side (Q28, repo: pim-sync)~~                                                                               | ~~**→ routed to TODO_LIST Quality gaps section, the "Record the waiting-line echo ruling" row**~~ done — the adapter's `RunAuthFlowScopes` doc comment carries the ruling (pim-sync internal/gcontacts/flow.go)                     |
| 22     | R2 for the two off-host consumers (CHANGELOG entries, helper deletions, adapter fixes)                                                                | **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump for the remaining private consumers" row**                                                                                                                       |
| 23     | pim-sync archive ritual (D1)                                                                                                                          | <!-- fresh:skip: the row lives in the pim-sync repository's TODO_LIST, outside this corpus -->                                                                                                                                      |
| 24     | Post-tag version ruling (v0.2.1 vs v0.3.0)                                                                                                            | **→ routed to ROADMAP Open questions section, the "Post-tag version" item**                                                                                                                                                         |
| 25     | GitHub release prerelease flag                                                                                                                        | **→ routed to ROADMAP Open questions section, the "Release prerelease flag" item**                                                                                                                                                  |
| 26     | Fake-server benchmark decision                                                                                                                        | **→ routed to ROADMAP Open questions section, the "Fake-server benchmark" item**                                                                                                                                                    |
| 27     | Redirect-address echo ruling                                                                                                                          | **→ routed to ROADMAP Open questions section, the "Redirect-address echo" item**                                                                                                                                                    |
| 28     | Silent cleanup failure ruling                                                                                                                         | **→ routed to ROADMAP Open questions section, the "Silent cleanup failure" item**                                                                                                                                                   |
| 29     | Fix-clause length budget ruling, then re-audit every hint                                                                                             | **→ routed to ROADMAP Open questions section, the "Fix-clause length budget" item**                                                                                                                                                 |
| 30     | Store sentinel ownership, persist observability, ClientRejected helper rulings                                                                        | **→ routed to ROADMAP Open questions section, the "Store sentinel ownership" item**                                                                                                                                                 |
| 31     | Waiting-line order, success-line ownership, page language, mismatch semantics rulings                                                                 | **→ routed to ROADMAP Open questions section, the "Waiting-line order" item**                                                                                                                                                       |
| 32     | Exchange-code classification, context-free file helpers, revocation hook, constructor-from-parts, Vault store, opt-in pages, docs site (ROADMAP fuel) | **→ routed to ROADMAP Ideas section, the "Exchange-code classification" item**                                                                                                                                                      |
| 33     | Verify the refused-client advice end to end against a real refused client once credentials exist (extends Q14)                                        | <!-- fresh:skip: rides on the owner-provisioned credentials; not separately actionable -->                                                                                                                                          |
| 34     | Re-run `go mod tidy` discipline after every future `go get` (e.5)                                                                                     | <!-- fresh:skip: standing habit, no single task -->                                                                                                                                                                                 |
| 35     | Contract-doc-first for the next advice class (e.1)                                                                                                    | <!-- fresh:skip: standing habit, enforced by review not a task -->                                                                                                                                                                  |
| 36     | Route-before-close for every future TODO row removal (e.2)                                                                                            | <!-- fresh:skip: standing habit; Q27's guard will mechanize it -->                                                                                                                                                                  |
| 37     | Grep-the-shape-first for scripted doc edits (e.3)                                                                                                     | <!-- fresh:skip: standing habit -->                                                                                                                                                                                                 |
| 38     | Intermediate docs-gates runs during doc work (e.4)                                                                                                    | <!-- fresh:skip: standing habit; Q22 mechanizes it -->                                                                                                                                                                              |
| 39     | Keep release/gate evidence under `~/.cache/<topic>/` (done for govulncheck this session; keep doing it)                                               | <!-- fresh:skip: standing habit -->                                                                                                                                                                                                 |
| 40     | Re-verify the guide's code blocks compile at the next tag (the readme gate covers README; the guide rides the same check only on release)             | <!-- fresh:skip: contingent on the next tag -->                                                                                                                                                                                     |
| 41     | Re-run the full battery immediately before the next tag, never on cached verdicts (BuildFlow caches)                                                  | <!-- fresh:skip: contingent on the next tag -->                                                                                                                                                                                     |
| 42     | Watch pkg.go.dev render the next tag's doc.go (Cause/GrantRevoked verified for v0.2.0 by the peer; repeat per release)                                | <!-- fresh:skip: contingent on the next tag -->                                                                                                                                                                                     |
| 43     | Backfill the v0.2.0 verification bullet into the next release's checklist (the tagged tree cannot carry it)                                           | <!-- fresh:skip: contingent on the next release -->                                                                                                                                                                                 |
| 44     | Confirm the daemon's post-tag commits group the next release sensibly for diff review (07-41 §d 7 stands)                                             | <!-- fresh:skip: owner-level tooling, outside the repo -->                                                                                                                                                                          |
| 45     | Prefer explicit `git add <paths>` while peer sessions are active (07-41 §f 49)                                                                        | <!-- fresh:skip: standing process habit -->                                                                                                                                                                                         |
| 46     | Keep a declared release window / clean-tree check before tagging (07-41 §e 1)                                                                         | <!-- fresh:skip: owner process decision, recorded in its report -->                                                                                                                                                                 |
| 47     | Generate GitHub release notes from the CHANGELOG section (07-41 §e 10)                                                                                | <!-- fresh:skip: contingent on the next release; rides the release checklist -->                                                                                                                                                    |
| 48     | Re-check the 02:49 report's routed arrows if any Q row is renamed (the same staleness class, inbound direction)                                       | <!-- fresh:skip: contingent; Q27's guard mechanizes -->                                                                                                                                                                             |
| 49     | Consider `scripts/release.sh` (07-41 §f 45) when the next release approaches                                                                          | <!-- fresh:skip: contingent on the next release -->                                                                                                                                                                                 |
| 50     | Harvest this report's own verdicts forward when the Q rows land (HARVEST runs on the newest report)                                                   | <!-- fresh:skip: the standing harvest loop -->                                                                                                                                                                                      |

## g) Questions I cannot figure out myself

1. **Post-tag version ruling**: the ~14 commits since `v0.2.0` (courtesy
   split, goldens, contrast + probe tests, dedup pass, mutex wording, and on
   the consumer side the refused-client advice class) are unreleased. Do they
   ship as **v0.2.1** (fixes/hardening) or **v0.3.0** (behaviour — the
   consumer-visible waiting line landed in the adapter)? And is the GitHub
   release's `isPrerelease: false` deliberate or should v0.x releases stay
   prereleases?
2. **Where do the other two private consumers live?** R2 cannot complete
   from this host — I can see only pim-sync on disk. Names/paths (or "they
   move to the SDK later") decide whether R2 is a task or a note.
3. **Which browser path do you want for Q17?** No chromium exists on this
   host — should I `nix shell nixpkgs#chromium` for the render/screenshot
   verification next session, or do you run the three-page check on your
   machine (dark mode, narrow viewport, favicon) and paste the verdict?
