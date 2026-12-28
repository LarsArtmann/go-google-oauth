# Status: The Batch After the Review — Release Published, Q30–Q37 Executed, 12-27 Reports Archived

**Scope of verification.** This report VERIFIES, with fresh commands at close
(2026-12-28 ~17:00–17:13 CET): `go test -race -count=1 ./...` (both packages
ok), `go vet ./...` (0), `golangci-lint run ./...` (0 issues), the strict
erraudit (0), coverage **95.0%**, `dprint check .` (clean),
`GOTOOLCHAIN=go1.27.5 govulncheck ./...` (no vulnerabilities),
`art-dupl check .` (0 new clones), the 300-line guard plus the readme and
sentinel contract tests, and the full v0.3.0 release ritual (tag on remote
`0eb5b807`, `go list -m …@v0.3.0` through the proxy, a clean-directory
`go get @v0.3.0` + build + `go mod verify` passing, pkg.go.dev fetched and
rendering both packages, `gh release view v0.3.0` = Latest). It does NOT
verify: the three consumers (private repos — the flip is R5, owner-side),
remote CI (the new dedup job is proven locally with the exact command, not
by a CI run), the CI coverage floor's premise (verified by reading
ci.yml, not by a CI run), and pkg.go.dev's index staleness beyond the one
page fetched. Pinned commit at report time: `2ad32c1`.

## a) FULLY DONE

| Item                                                                                                                                                                                              | Proof                                                                                                                                              |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------- |
| **The v0.3.0 GitHub release is published and Latest** — notes drafted from the tag's own `[0.3.0]` CHANGELOG section (not the working tree's `[Unreleased]`)                                      | `gh release view v0.3.0` → Latest; https://github.com/LarsArtmann/go-google-oauth/releases/tag/v0.3.0                                              |
| The release ritual verified end to end: tag on remote, proxy serves, clean-dir get+build+verify, pkg.go.dev renders both packages                                                                 | `go list -m …@v0.3.0`, the relcheck module under `~/.cache/go-google-oauth-relcheck/`, the pkg.go.dev fetch                                        |
| Q31: CI gains a `dedup` job running `art-dupl check .` against the committed baseline — zero-new-clones is enforced, not hand-audited                                                             | `.github/workflows/ci.yml`; the exact `go run …art-dupl/cmd/art-dupl@v0.7.2 check .` command proven locally (0 new)                                |
| Q32: resolved as already-wired — the CI `coverage` job enforces the 90% floor; the TODO row's premise ("run by hand today") was stale                                                             | `.github/workflows/ci.yml:50-61` (read, not changed)                                                                                               |
| Q33: the paste flow's abandoned-read contract pinned by a synctest bubble — a cancelled wait returns `ErrPaste` beside the context error and the abandoned goroutine ENDS                         | `pasteflow_synctest_test.go`; passes under -race; **mutation-verified** (unbuffered + unconditional send → the bubble fails; planted and reverted) |
| Q30: `fileerror_test.go` headroom — the three behavior tests moved out                                                                                                                            | fileerror_test.go 292→196, new `fileerror_contract_test.go` (112); all FileError tests green                                                       |
| Q35: the consolidation plan doc carries the Executed banner pointing at both execution reports (now their archived paths)                                                                         | `docs/planning/2026-12-26_13-57_SUPERB-consumer-consolidation-pareto-plan.md` header                                                               |
| Q37: the plan's rejected candidates are ROADMAP non-goals — error-family/advice mapping, ClientSecret aliases, sentinel re-exports, `classifyingTokenSource`, scope constants, `LoginHint` wiring | ROADMAP "Deliberate non-goals", the consumer-consolidation extras row                                                                              |
| Q36: both 2026-12-27 reports annotated item by item — **100 inline verdicts** (done / Won't implement here (repo: …) / NOT-DO / routed arrows) — then archived with manifest rows                 | `docs/status/archived/2026-12-27_*` (git mv), `docs/status/archived/MANIFEST.md` (no live remainder)                                               |
| Two demand-gated ideas got living-doc homes so their routings resolve: `FileErrorKind` String() and the stray-paste hint constant                                                                 | ROADMAP "Ideas" (both rows)                                                                                                                        |
| ROADMAP freshness fixed on sight: the "Status report index" idea was shipped today (struck, with the date); the revocation hook's stale "candidate for v0.3.0" clause dropped                     | ROADMAP.md                                                                                                                                         |
| TODO_LIST: Q30–Q37 deleted (completed), R5 narrowed to the consumer flip (the tag push and release are done), only Q16/Q26/Q27 (cross-repo) remain                                                | TODO_LIST.md — three open rows, all owned by other repos                                                                                           |
| CHANGELOG: the `[Unreleased]` section now records the release verification (with the tag's stale-rendered-README caveat) and the synctest + CI dedup gate                                         | CHANGELOG.md                                                                                                                                       |
| The staged-rename daemon blocker pre-empted: `git reset --mixed` right after the `git mv`, per the recorded lesson                                                                                | git status clean of staged entries; the daemon sweeps                                                                                              |
| Full gate battery green at close: race, vet, golangci 0, strict erraudit 0, coverage 95.0%, dprint clean, govulncheck clean, dedup 0 new, contract tests green                                    | the Commands battery, run after the last edit                                                                                                      |

## b) PARTIALLY DONE

1. **The release ritual's consumer leg** — the three consumers still pin the
   commit; flipping them is R5 and lives in their private repos (paths
   unknown to this session). Everything SDK-side is done and verified.
2. **pkg.go.dev freshness** — the fetched page renders v0.3.0 but its index
   still lists v0.2.0 as "Latest" at fetch time (indexing lag, not an
   error); the tag's rendered README also still carries the stale
   "fifteen"-sentinel sentence (fixed post-tag; ships with the next
   release). Both recorded in the CHANGELOG release-verification bullet.
3. **The owner rulings** (paste lifecycle ratify-or-revert, success line,
   v0.4 ValidateGrant lane, refused-client carve-out ratification) —
   adopted/recorded where the SDK is concerned, but the owner's answer is
   still out (13-13 report g1-g3).

## c) NOT STARTED

1. R5's consumer flip (owner, private repos).
2. Q16/Q26/Q27 (erraudit, docs-gates repos).
3. The ROADMAP Ideas backlog (revocation hook, exchange-code classification,
   `FileErrorKind` String(), stray-paste constant, vault Store, docs
   website) — all demand-gated, no consumer signal yet.
4. FEATURES.md VERIFY pass — still stale (>360h), untouched this batch.

## d) TOTALLY FUCKED UP

1. **The synctest mutation check misfired on the first try**: my planned
   mutation (unbuffered channel) did NOT fail the test — the inner
   select's `ctx.Done` escape is what ends the goroutine, not the buffer.
   I had written the test against my own mental model of the doc comment
   ("the buffered channel takes it") instead of against the code. The
   sharper mutation (unbuffered + unconditional send) is the one the test
   catches; I proved that one, then reverted.
2. **The mutation/revert dance collided with the daemon**: HEAD briefly
   contained the mutated `readPastedLine` (a daemon commit landed between
   mutation and revert), so the "revert" showed a diff against a mutated
   HEAD. The working tree was correct throughout, but for a moment the
   committed state was a broken channel send — in a repo whose daemon
   commits every few minutes, mutations must be shorter or the tree must
   be checked before every commit lands.
3. **A wsl_v5 lint finding batch on the new synctest file** — the LSP had
   flagged exactly those three warnings earlier and I dismissed it as the
   usual stale noise before the real gate confirmed it. The reflex
   "LSP = stale" is wrong in both directions: trust the gate, but check
   it before declaring either side wrong.
4. **Two stale TODO premises shipped in yesterday's harvest** (Q32 "run by
   hand today", Q34 filed while the index did not exist): the harvest
   verified code paths for the rows it added but not the CI file's actual
   contents. Read the cited file before minting the row, not after.
5. **The archive annotations cite "done 2026-12-28" with the batch's
   evidence but not per-item commit hashes** — the daemon's commit churn
   made per-item hashes unreliable; the verdicts lean on today's report
   and the commands instead. Honest, but weaker provenance than the
   ritual's ideal.

## e) WHAT WE SHOULD IMPROVE

1. **Mutation checks need the right mutation**: derive the failing
   mutation from the code's actual mechanism (which select arm, which
   buffer), run it, and only then claim the test pins the contract.
2. **Never plant a mutation without checking `git log` right after** — the
   daemon commits between steps, so "revert" can mean "diff against the
   mutation". Consider doing mutation checks in a `git stash`-free
   scratch worktree or accepting a short committed window.
3. **Verify a row's premise in the cited file at harvest time** — two of
   yesterday's seven rows were stale on arrival; the harvest guide's
   "grep before adding" applies to premises, not just to completed work.
4. **The archive ritual scales badly by hand**: 50 items × 2 reports took
   a full scripted pass and careful verdict mapping; the `annotate.go`
   writer exists for exactly this and should be learned next time.
5. **Release notes should be generated from the tag's CHANGELOG section
   mechanically** (a small script: sed the section, strip the
   markdown-only decorations) — today's hand-draft was faithful but
   manual.
6. **Record per-item commit hashes in archive verdicts when the daemon
   allows** (or state plainly why not, as this archive does).

## f) NEXT (the open surface is now small)

1. Owner: R5 — flip the three consumers to `v0.3.0`, re-run their lint
   against the tag (`buildflow -s nix-hash-fix --fix` per repo).
2. Owner: answer g1-g3 of the 13-13 report (paste-lifecycle ratification,
   success line, v0.4 ValidateGrant lane).
3. Q16/Q26/Q27 in the erraudit and docs-gate repos → routed to TODO_LIST
   Quality gaps, the "erraudit upstream opt-in" row, the "Annotator: place a
   routed verdict" row, and the "docs-gates guard: no routed arrow" row.
4. FEATURES.md VERIFY pass (stale >360h; the Cause fix, the splits, the
   synctest and CI gates are not reflected).
5. The next release carries the tag's two cosmetic debts: the
   "fifteen"-sentinel README sentence (fixed in the working tree) and
   whatever `[Unreleased]` accumulates (the Cause nil fix is the
   behaviour change; cut it as v0.3.1).
6. ROADMAP Ideas stay demand-gated; revisit when a consumer asks.

## g) QUESTIONS FOR THE OWNER

1. **R5 consumer flip**: are the three private repos' paths available to a
   session in this repo, or do you run the flip? (Everything SDK-side is
   released and verified; only the flips remain.)
2. **Release cadence**: should the `[Unreleased]` section (the Cause nil
   fix is its only behaviour change) ship as v0.3.1 now that v0.3.0's
   release is published, or accumulate until more lands?
3. **Archive provenance bar**: the 100 archive verdicts cite commands and
   reports rather than per-item hashes (daemon churn made hashes
   unreliable). Is that bar acceptable to you, or should the next archive
   wait for a quiet window and pin hashes?
