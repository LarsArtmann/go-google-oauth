# Status: Full Session Snapshot — Backlog Execution, Sentinel Contract, Loopback Failure Tests, Honest Review

**Scope of verification.** This report VERIFIES, with fresh commands at close
(2026-12-28 ~12:55–13:05 CET): `go test -race -count=1 ./...` (both packages
ok), `go vet ./...` (exit 0), `golangci-lint run ./...` (0 issues),
`erraudit lint ./... --max --disable stdlib_constructor --disable
generic_return` (exit 0), coverage 95.0% (`go tool cover -func`, floor 90),
`dprint check .` (clean), `GOTOOLCHAIN=go1.27.5 govulncheck ./...` (no
vulnerabilities), `art-dupl check .` (0 new groups vs baseline) and
`art-dupl --sort total-tokens -t 1 --suggest-generics .` (156 groups, 0
actionable), plus the browser render matrix (6 PNGs under
`~/.cache/go-google-oauth-q17/`) and the RFC 6749 §5.2 text fetched verbatim.
It does NOT verify: the three consumers (private repos — never built or
tested), remote CI (not attempted), real Google's `unauthorized_client`
answer (no live client; the z.ai research agent died to the 5-hour limit and
no provider switch was made per house rule), FEATURES.md freshness (never
re-checked this session), the daemon's ~10 mid-session commits beyond a
final `git status` (clean tree, contents not diff-audited), and the dark-mode
pref provenance (empirical only — the pref value that worked was recorded,
its documentation was not read). Pinned commit at report time: `9ade080`.

## a) FULLY DONE

| Item                                                                                                                                                                                                                                                                                                                                                                                                   | Proof                                                                                                                                                               |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| The repo was RED at session start (`filestore_test.go` 307 lines broke the 300-line guard); split by concern, guard green                                                                                                                                                                                                                                                                              | `TestNoGoFileExceeds300Lines` ok; filestore_test.go 307→184, new `filestore_record_test.go` 132                                                                     |
| `guards_test.go` split at exactly 300 (300→196): the loopback second-redirect concern moved to `loopback_second_redirect_test.go` (119)                                                                                                                                                                                                                                                                | race suite green                                                                                                                                                    |
| Q29: `errNilGrant` consolidated into errors.go beside its three siblings (was alone in filestore.go)                                                                                                                                                                                                                                                                                                   | errors.go 174; freeze test green (unexported — no surface change)                                                                                                   |
| Q28: real defect — `Cause` returned nil for a join whose cause element is nil, against its own contract; FIXED then pinned                                                                                                                                                                                                                                                                             | probe showed `Cause(join) = <nil>`; `causeBeside` skips nil elements; two table rows with a comparable `[3]error` join                                              |
| Q3+Q4: the last two untested `ErrLoopback` branches tested (failed bind, failed redirect server) via the unexported `Client.listenLoopback` seam — per-client, race-free, no package var                                                                                                                                                                                                               | `loopback_failure_test.go`; 14 loopback tests green; both branches assert the sentinel, the cause text, and the record state                                        |
| Q1: the one-sentinel contract pinned by a 26-scenario walk over every flow; exactly one sentinel per failure, the two zero-sentinel seams among them                                                                                                                                                                                                                                                   | `sentinel_contract_test.go` + `sentinel_cases_test.go` + `sentinel_flow_cases_test.go`; sentinel set cross-checked against errors.go by count                       |
| The pre-existing gate debt on pasteflow.go (err113 ×2, committed before the session) fixed with one reasoned `//nolint:err113`; the pinned refusal cause text survives byte-identical                                                                                                                                                                                                                  | golangci 0 issues; `pasteflow_test.go:201` green; `refusalCause` restructured to a single return                                                                    |
| Q13 + 13-01 §f 13/14: README gained `RunPasteSignIn`, `LoadGrantFile`, `SaveGrantFile`, `Cause` blocks; four new Example functions                                                                                                                                                                                                                                                                     | readme gate: 8 blocks ↔ 8 Examples matched; `readme_test.go` now globs every example file (survives the example split)                                              |
| 13-01 §f 27: the `assertWrap` unparam finding fixed at the root (the `text` param was "" at all six call sites — removed)                                                                                                                                                                                                                                                                              | golangci 0 issues; call sites updated in filestore_test.go and grantfile_test.go                                                                                    |
| Q17: all three courtesy pages rendered in a real browser (firefox headless), light AND dark, 390px narrow — clean everywhere                                                                                                                                                                                                                                                                           | 6 PNGs under `~/.cache/go-google-oauth-q17/`; dark via profile pref `layout.css.prefers-color-scheme.content-override=0`; favicon probes pinned server-side already |
| Q14: `unauthorized_client` spec-verified — RFC 6749 §5.2 fetched verbatim: "The authenticated client is not authorized to use this authorization grant type" — the token endpoint's answer for a client barred from the refresh grant                                                                                                                                                                  | verdict + residual (real Google never asked) recorded in the AGENTS.md error contract                                                                               |
| Q23+Q24+Q25: dedup audits reproduced (`--type-aware` is now the default `--semantic`; the old flag is gone): 156 groups, **0 actionable**; the 14 filtered groups are the test idioms (`t.Parallel()`, `t.Helper()`, one-line guards, lock pairs); the 14 pattern-actionable groups are README-example preambles (pinned verbatim by the readme gate — extraction would break it) and test scaffolding | `art-dupl check .` 0 new vs baseline; numbers + filter verdict recorded in AGENTS.md Commands                                                                       |
| 13-01 §f 26 root-caused: the LSP's err113 findings were (1) real gate findings from a pre-session daemon commit — now fixed — and (2) stale cache afterwards; an LSP restart clears them                                                                                                                                                                                                               | `lsp_diagnostics` zero findings project-wide after restart                                                                                                          |
| 13-01 §f 47 verdict: NOT-DO — the paste flow renders no browser page (courtesy pages are loopback-only, golden-pinned)                                                                                                                                                                                                                                                                                 | `courtesyPage` referenced only from loopback.go                                                                                                                     |
| 13-01 §f 32: the transport-seam doc correction got its CHANGELOG row (new `[Unreleased]` section, which also records the Cause fix and the test hardening)                                                                                                                                                                                                                                             | CHANGELOG.md Unreleased; its compare link was already present at the bottom                                                                                         |
| README staleness fixed on sight: "fifteen stdlib sentinels" → seventeen (the table always said 17)                                                                                                                                                                                                                                                                                                     | README error-contract intro                                                                                                                                         |
| TODO_LIST harvested per the docs-health skill: 14 completed rows deleted (substance lives in CHANGELOG/reports), 7 evidence-cited rows added, Q14 closed with its verdict                                                                                                                                                                                                                              | TODO_LIST.md (R5, Q16/Q26/Q27, Q30–Q37)                                                                                                                             |
| Q34 (done during THIS report): the status index `docs/status/README.md` now exists — live reports listed, exactly one "Latest snapshot" row                                                                                                                                                                                                                                                            | the index file; Q34 removed from TODO_LIST, recorded in CHANGELOG Unreleased                                                                                        |
| Full gate battery green at close: race, vet, golangci 0, strict erraudit 0, coverage **95.0%** (up from 94.2), dprint clean, govulncheck clean, art-dupl 0 new                                                                                                                                                                                                                                         | the Commands battery, run after the last edit                                                                                                                       |

## b) PARTIALLY DONE

1. **Q14's empirical leg.** The mapping is spec-verified (§5.2 verbatim), but
   whether real Google ever answers a refresh with `unauthorized_client` was
   never asked — the dispatched research agent died to the z.ai 5-hour limit
   (resets 06:58 2026-12-28) and no live OAuth client exists here. An
   unmapped code would be inert, so nothing is at risk while unverified.
2. **The consumer-CHANGELOG guardrail.** The Cause nil fix is a behaviour
   change; AGENTS.md requires every behaviour change listed in each
   consumer's private CHANGELOG. Recorded in THIS repo's CHANGELOG only —
   the three consumer rows are missing, and their repo paths are not known
   to this session (the public AGENTS.md names none of them). Surface in
   question g2.
3. **Dark-mode evidence provenance.** The pref value that forces dark was
   found empirically (first guess was wrong — see d5); its documentation was
   never read, so the recorded pref is verified-by-effect, not by spec.
4. **The status index (Q34).** Built minimally now (live reports + one
   Latest row); the `scripts/docs-index-check.sh` the skill references does
   not exist in this repo, so the index was verified by hand (exactly one
   Latest claim, links resolve).

## c) NOT STARTED

1. **R5 — the owner-gated release**: push tag `v0.3.0`, flip the three
   consumers off the commit pin, verify the proxy + pkg.go.dev. Untouched by
   design; it is the only release row left.
2. **The owner rulings the 13-01 report lists** (refused-client carve-out;
   paste record keep-until-completion; `ValidateGrant` v0.4 lane) —
   unanswered, not mine to decide.
3. **Q16, Q26, Q27** — erraudit and docs-gates repo work, out of this repo.
4. **Q30–Q33, Q35–Q37** — harvested into TODO_LIST this session; no work
   started (fileerror headroom, CI dedup + coverage gates, synctest for the
   abandoned read, plan-doc banner, archive ritual, ROADMAP non-goals).
5. **FEATURES.md** — not verified or updated (stale >336h at the last
   buildflow run; the session's Cause fix and new test files are not
   reflected).
6. **ROADMAP.md** — never opened this session; Q37 (record the rejected
   candidates as non-goals) is the row that would touch it.

## d) TOTALLY FUCKED UP

1. **I broke the lint gate myself, twice, while fixing it.** The first
   `fmt.Errorf("%s", code)` attempt did NOT clear err113 (it also flags
   `%w`-less fmt.Errorf — I edited before verifying the rule's scope), and
   the first `//nolint:wrapcheck` was reformatted onto the wrong line
   (nolintlint "unused"). Each cost a re-run; the lesson: run the gate
   between attempts, never trust linter-name intuition.
2. **A multiedit landed half-applied** on loopback_failure_test.go (a no-op
   edit reported as failed, a `bindConfig` line misplaced) — I caught it
   only by re-reading the file. "3 of 4 applied" is not "applied".
3. **A no-op whitespace edit corrupted readme_test.go** (two closing braces
   merged onto one line) and the compiler caught it, not me.
4. **The daemon committed my work ~10 times mid-session**, and at one point
   I built a git worktree "against HEAD" to compare the gate — the worktree
   contained MY OWN changes because HEAD had already moved. The pre-session
   comparison had to be redone against `0a36390` by name. In this repo,
   always re-read `git log` before reasoning about HEAD.
5. **The first dark-mode screenshot batch silently produced light renders**
   (identical file sizes were the tell; I had guessed a pref value without
   verifying it). The corrected run is what the reports record.
6. **I FORGOT the status-report skill's indexing step for my own 08-15
   report** — it sat unindexed for hours, and the repo had NO
   `docs/status/README.md` at all. Fixed during this report (that build is
   Q34, now done), but the miss is real: a status report nobody can find
   from the index is half-delivered.
7. **The consumer-CHANGELOG guardrail went unflagged for the whole
   session**: the Cause fix is a behaviour change and the three private
   consumers' CHANGELOG rows were never requested, attempted, or routed —
   I noticed only while writing this report. That is exactly the class of
   miss the AGENTS.md guardrail exists for.
8. **The 08-15 report's section (f) carried 10 items against the "up to 50"
   mandate** — thin. This report carries the fuller list (f).
9. **A standing buildflow finding I saw and did not route**: SECURITY.md has
   no vulnerability-response-time commitment (yesterday's run flagged it;
   I neither fixed it nor added a row — it appears in (f) only now).
10. **Dedup numbers recorded without the tool version** (noted in the 08-15
    report's §e and still unfixed) — the numbers are unreproducible once the
    binary changes.

## e) WHAT WE SHOULD IMPROVE

1. **Gate-between-edits discipline**: any lint-suppression or
   error-construction change should be followed immediately by the one
   linter command it concerns, not by a batch of further edits.
2. **Treat "N of M applied" tool results as suspect**: re-read the file
   after every multiedit, especially no-op-looking edits.
3. **Never reason about "HEAD" in an auto-commit repo without `git log`
   first**; pin comparisons to explicit shas.
4. **Rendered-output checks need an expectation**: compare file sizes /
   pixel samples against a hypothesis ("dark = light render + palette
   flip"), so a silently-wrong screenshot fails loudly.
5. **nolint directives must fit on the finding line** (under the formatter
   wrap width) or the formatter moves them off the finding and nolintlint
   fires.
6. **Report the tool version beside tool numbers** (art-dupl, golangci):
   unreproducible numbers rot into decoration.
7. **Index every status report the moment it is written** — the skill's
   step 3 exists because an unindexed report is invisible to the next
   session; consider a small guard script (the repo lacks
   `docs-index-check.sh`).
8. **Behaviour-change → consumer-CHANGELOG should be a reflex**: when a
   CHANGELOG.md Fixed entry is written here, the same moment should produce
   the consumer rows (or an explicit TODO row with their paths).
9. **The empirical-only evidence habit**: where a claim rests on an observed
   effect (the dark-mode pref), say so in the evidence line — the next
   reader must know what kind of proof backs the number.
10. **Wait-state hygiene for blocked external work**: a dead subagent should
    immediately produce either a hand-tool replacement plan or a TODO row —
    this session did the former for Q14 only after the delay had already
    cost an hour.

## f) Up to 50 things to get done next

Owner actions first (O), TODO_LIST rows next (T), then repo-quality and
ROADMAP fuel (R, brainstorm — not commitments).

| #      | Item                                                                                                                                                                                                  | Class                                                                                                                           |
| ------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------- |
| 1      | Push tag `v0.3.0`, verify module proxy + pkg.go.dev render (R5)                                                                                                                                       | O                                                                                                                               |
| 2      | Flip the three consumers from the commit pin to the tag; `go mod verify` per consumer                                                                                                                 | O                                                                                                                               |
| 3      | Ratify the refused-client carve-out + paste keep-until-completion rulings (13-01)                                                                                                                     | O                                                                                                                               |
| 4      | Rule on the `SignInOptions.ValidateGrant` v0.4 lane (13-01 §f 20)                                                                                                                                     | O — → routed — ROADMAP Open questions (the "ValidateGrant v0.4 lane" question)                                                  |
| 5      | Answer g1–g3 below (tag timing, consumer CHANGELOG paths, err113 ruling)                                                                                                                              | O — done (g1 resolved: the release is published; g2/g3 re-asked in the 17-13 report) <!-- fresh:skip: owner answers pending --> |
| 6      | Q16 erraudit opt-in (repo: erraudit)                                                                                                                                                                  | T                                                                                                                               |
| 7      | Q26 annotator end-of-item verdict (repo: docs-gates)                                                                                                                                                  | T                                                                                                                               |
| 8      | Q27 docs-gates stale-arrow guard (repo: docs-gates)                                                                                                                                                   | T                                                                                                                               |
| ~~9~~  | ~~Q30 fileerror_test.go headroom before the next FileError test~~ done at `6582cd7` (292→196 plus fileerror_contract_test.go 112)                                                                     | T                                                                                                                               |
| 10     | Q31 CI: `art-dupl check .` step (zero-new-clones enforced)                                                                                                                                            | T                                                                                                                               |
| 11     | Q32 CI: coverage-floor step (the 90% gate is hand-run today)                                                                                                                                          | T                                                                                                                               |
| 12     | Q33 synctest test for the paste flow's abandoned-goroutine read (re-check `testing/synctest` status on Go 1.27 first)                                                                                 | T                                                                                                                               |
| 13     | Q35 plan-doc execution banner pointing at the two status reports                                                                                                                                      | T — done at `f16a34b` (the Executed banner, links updated to the archived paths)                                                |
| 14     | Q36 archive the two 2026-12-27 reports per the manifest ritual (their items are landed or routed now)                                                                                                 | T                                                                                                                               |
| 15     | Q37 record the consolidation plan's rejected candidates as ROADMAP non-goals                                                                                                                          | T                                                                                                                               |
| 16     | Consumer CHANGELOG rows for the Cause nil fix (needs the three private repo paths — g2)                                                                                                               | O/T                                                                                                                             |
| 17     | FEATURES.md VERIFY pass (stale >336h; reflect the Cause fix + new test files)                                                                                                                         | T                                                                                                                               |
| 18     | SECURITY.md: add the vulnerability-response-time commitment (standing buildflow finding)                                                                                                              | T — → routed — TODO_LIST Quality gaps (the "SECURITY.md" row)                                                                   |
| 19     | CI: confirm golangci-lint + race steps exist and pin the versions CI uses (CI parity with the local battery)                                                                                          | T — done at `809fc68` (verified 2026-12-28: race, golangci pinned, erraudit, dprint, govulncheck, docs-gates all wired)         |
| 20     | `scripts/docs-index-check.sh`: port the fleet index checker so the index cannot rot (this repo lacks it)                                                                                              | T                                                                                                                               |
| 21     | Record the art-dupl binary version beside the recorded dedup numbers                                                                                                                                  | T                                                                                                                               |
| 22     | Automate the courtesy-page browser matrix (script the 6 renders + size/colour assertions so Q17 is repeatable)                                                                                        | R — → routed — ROADMAP Ideas (the "Courtesy-page browser matrix script" row)                                                    |
| 23     | Fuzz `ParseRedirect` and `refusalCause` (pure functions on untrusted strings)                                                                                                                         | R — → routed — ROADMAP Ideas (the "Fuzz targets" row)                                                                           |
| 24     | Benchmark the persisting token source's persist path (the guardrail "persist never fails the call" deserves a cost number)                                                                            | R                                                                                                                               |
| 25     | Add a `String()` on `FileErrorKind` (demand-gated, 13-01 §f 30)                                                                                                                                       | R                                                                                                                               |
| 26     | Promote the stray-paste hint to a named constant (13-01 §f 31)                                                                                                                                        | R                                                                                                                               |
| 27     | doc.go: flows subsection when a fifth flow arrives (13-01 §f 35, conditional)                                                                                                                         | R                                                                                                                               |
| 28     | Sign-out / token revocation helper (`Revoke()` on Grant)? — Google supports revocation; SDK has none                                                                                                  | R                                                                                                                               |
| 29     | Multi-account / multi-token-path story (one FileStore per path today; naming convention for several grants)                                                                                           | R — → routed — ROADMAP Ideas (the "Multi-account / multi-token-path naming" row)                                                |
| 30     | A second Store implementation (e.g. sqlite) — only on a real consumer demand signal                                                                                                                   | R                                                                                                                               |
| 31     | Concurrent-process token-file locking (two daemons sharing one token path: atomic write exists, no advisory lock)                                                                                     | R                                                                                                                               |
| 32     | Windows ACL semantics check for the 0600 permission contract (does atomicwrite map it?)                                                                                                               | R — → routed — ROADMAP Ideas (the "Windows ACL semantics" row)                                                                  |
| 33     | Symlinked token-path security note (does the atomic write follow a planted symlink?)                                                                                                                  | R                                                                                                                               |
| 34     | README: a googletest usage section beside the "whole flow without Google" block                                                                                                                       | R                                                                                                                               |
| 35     | Example for `SignInRecordPath` + the legacy bare-state record (the compatibility story is undocumented by example)                                                                                    | R                                                                                                                               |
| 36     | `BeginSignIn`-only example (mint-without-run, for custom flows)                                                                                                                                       | R — → routed — ROADMAP Ideas (the "BeginSignIn-only example" row)                                                               |
| 37     | Changelog automation (release drafter or a purge script — the repo forbids CHANGELOG appends per session)                                                                                             | R — → routed — ROADMAP Ideas (the "Changelog automation" row)                                                                   |
| 38     | Dependabot/renovate for the two dependencies + the golangci-lint version                                                                                                                              | R — → routed — ROADMAP Ideas (the "Dependency automation" row)                                                                  |
| 39     | CodeQL or govulncheck as a CI step (govulncheck is hand-run today)                                                                                                                                    | R — done at `809fc68` (govulncheck was already a CI step; CodeQL stays a ROADMAP idea)                                          |
| 40     | License-year / header check in CI (goheader is configured locally)                                                                                                                                    | R — → routed — ROADMAP Ideas (the "License header check" row)                                                                   |
| 41     | Tag-push automation: a workflow that publishes the GitHub Release on tag (R5 follow-up)                                                                                                               | R — → routed — ROADMAP Ideas (the "Tag-push release workflow" row)                                                              |
| 42     | Post-tag verification script (proxy + pkg.go.dev + `go mod verify` in one command — the release checklist as code)                                                                                    | R                                                                                                                               |
| 43     | DOMAIN_LANGUAGE drift guard: the fleet census script wired as a check                                                                                                                                 | R — → routed — ROADMAP Ideas (the "DOMAIN_LANGUAGE drift guard" row)                                                            |
| 44     | Consider `errors.AsType` adoption review once the erraudit linter's stdlib_constructor rule is configurable (Q16 lands)                                                                               | R — → routed — TODO_LIST Quality gaps (the "erraudit upstream opt-in" row)                                                      |
| 45     | Re-run the Q23/Q24 inspection paragraphs whenever the dedup numbers move (never trust recorded counts)                                                                                                | R — done (the AGENTS Commands paragraph carries the standing instruction) <!-- fresh:skip: conditional standing instruction --> |
| 46     | The empirical `unauthorized_client` check when a live Google client exists (b1) — attach the answer to the AGENTS bullet                                                                              | O                                                                                                                               |
| 47     | Provider-fallback policy: codify "dead subagent → hand tools or TODO row" so the next blocked item does not cost an hour                                                                              | O — Won't implement here — a fleet policy question for the owner (asked in the 17-13 report) <!-- fresh:skip: owner policy -->  |
| 48     | Nightly/weekly `buildflow -s docs-gates` cadence so doc staleness alarms before a session opens                                                                                                       | R — → routed — ROADMAP Ideas (the "Nightly docs-gates cadence" row)                                                             |
| 49     | Trim `~/.cache/go-google-oauth-q17/` evidence policy (keep the PNGs? they are the only render proof) — decide retention                                                                               | O                                                                                                                               |
| ~~50~~ | ~~Verify the daemon's session commits once: `git log --stat` review that nothing unintended (temp files, scratch) landed~~ done (the 9ade080..HEAD sweep reviewed 2026-12-28: 15 files, all expected) | T                                                                                                                               |

## g) Questions I can NOT figure out myself

1. **Tag timing**: is `v0.3.0` cleared to push now (R5), or do you want the
   `[Unreleased]` section released first as `v0.3.1` (the Cause nil fix is
   the only behaviour change in it)?
2. **Consumer CHANGELOG paths**: the Cause fix is a behaviour change and
   AGENTS.md requires a row in each consumer's private CHANGELOG — I do not
   know the three repos' paths (the public AGENTS.md names none). Are the
   paths available to me, or should a `repo:`-tagged TODO row carry this
   until you route it?
3. **The err113 ruling on `refusalCause`**: keep the reasoned
   `//nolint:err113` (Google's refusal text is data beside the sentinel;
   the exact cause text is pinned by tests), or restructure to a static
   refusal sentinel wrapped under the dynamic text and re-pin the message
   (the message would grow a prefix)? I can execute either; the call is
   yours because it shapes the public error text.

---

## Addendum (2026-12-28, later the same day): the mandate re-armed

The batch after this report was written: the v0.3.0 GitHub release is
published and Latest (the full release ritual verified: tag on remote,
proxy serves, clean-dir `go get @v0.3.0` + `go mod verify` pass, pkg.go.dev
renders — the tag's rendered README still carries the stale "fifteen"
count, fixed post-tag); Q30–Q37 executed (CI dedup job; the CI coverage
floor was already wired, the row's premise was stale; the synctest
abandoned-read test, mutation-verified; the fileerror split 196+112; the
plan banner; ROADMAP non-goals + two demand-gated Ideas rows; the status
index) — and both 2026-12-27 reports were annotated item by item (100
verdicts) and archived under `archived/` with manifest rows; this report's
links above still name their pre-archive paths.
