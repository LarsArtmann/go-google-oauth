# Status: The Docs-Gates Rescue — Release, Q30–Q37, the Archive, and the Corpus Brought to Green

**Scope of verification.** This report VERIFIES, with fresh commands at close
(2026-12-28 ~23:05 CET): the full docs-gates battery `run .` — **all ten
gates PASS** (freshness, audit-all, annotate, routing, cadence, stub,
citations, stamps, vocabulary, agents) over 15 files and 209 struck items;
`go test -count=1 ./...` (both packages ok), `golangci-lint run ./...` (0
issues), `dprint check .` (clean), the earlier-at-day full battery (race,
vet, strict erraudit, coverage 95.0%, govulncheck, art-dupl 0 new — run at
~17:00, nothing Go has changed since), the v0.3.0 release ritual (tag on
remote, proxy serves, clean-dir get+build+verify, pkg.go.dev renders,
`gh release view v0.3.0` = Latest), the git-sweep review (9ade080..HEAD:
15 files, all expected), and every index link (live table + manifest). It
does NOT verify: the consumers (private repos, R5 owner-side), a real CI
run of the new dedup job (proven locally with the exact command), remote
GitHub state beyond `gh` reads, and FEATURES.md (still untouched — the
oldest un-VERIFYed doc in the repo). Pinned commit at report time:
`12fd9a9`.

## a) FULLY DONE

| Item                                                                                                                                                                                                                                                                                                                                  | Proof                                                                                                                 |
| ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| **The docs corpus was brought from 4 red gates to all-green**: freshness, audit-all, annotate and cadence were FAIL when I first ran the judge; all ten gates PASS now                                                                                                                                                                | `docs-gates run .` → "PASS — all doc gates green" (10/10, 209 struck items, 0 findings)                               |
| The root cause of the red corpus: my first annotation script was broken (first-match needle + greedy section span) and mangled both archived reports; the pre-existing §d half-strikes from the earlier sessions had no verdicts at all                                                                                               | the annotate gate went 87 findings → 7 → 0; the rebuild used the pre-mangle commit `0112103` as the clean text source |
| Both 2026-12-27 reports re-annotated properly: §f rebuilt (50 verdicts each) with the canonical grammar (`done at \`<hash>\``,` **Won't implement — …** `,`NOT-DO — …`,`→ routed — …`) and real per-file hashes; §d rebuilt (5+5 items) with honest verdicts                                                                          | `docs/status/archived/2026-12-27_*`; annotate CLEAN                                                                   |
| The `<!-- fresh:skip -->` exemptions applied where sanctioned (owner answers pending, sibling-scoped daemon work, conditional standing instructions)                                                                                                                                                                                  | 4 skip markers across the 13-13 and 08-15 reports                                                                     |
| Freshness: the unharvested items now carry routed arrows quoting the exact TODO_LIST row titles ("erraudit upstream opt-in", "SECURITY.md", "ValidateGrant v0.4 lane", …)                                                                                                                                                             | freshness PASS; the quoted titles exist verbatim in TODO_LIST/ROADMAP                                                 |
| Cadence: the 22-day-old 12-06 report archived (its item 46 closed first — decided and shipped in v0.3.0), manifest row added, live-table row removed                                                                                                                                                                                  | `docs/status/archived/2026-12-06_…`; oldest live report is now 14 days (< 21 threshold)                               |
| The audit-all backlog cleared: ~32 unharvested historical items → every one now done-verdicted (work that shipped: sentinel walk, 300-line guard, strict-audit-in-CI, art-dupl numbers, human-first release notes, the sweep review) or routed to a living row                                                                        | audit-all PASS; 12 reports replayed, 0 unharvested open items                                                         |
| 12 new demand-gated ROADMAP Ideas rows (courtesy browser script, fuzz targets, multi-account naming, Windows ACLs, BeginSignIn example, changelog automation, dependency automation, CodeQL, license-header CI, tag-push workflow, DOMAIN_LANGUAGE drift guard, nightly docs-gates) + the ValidateGrant v0.4 lane as an Open question | ROADMAP.md; every routed arrow resolves                                                                               |
| TODO_LIST: Q38 added (SECURITY.md response-time commitment — the standing buildflow finding); the open surface is R5 + Q16/Q26/Q27 + Q38                                                                                                                                                                                              | TODO_LIST.md                                                                                                          |
| AGENTS.md gained the typed-nil trap note (04-18 §f 23 — the extraction trap that cost a test round), as a new "Go notes" section                                                                                                                                                                                                      | AGENTS.md Go notes; done with a path citation per the grammar's "cite a real hash/path"                               |
| The 13-13 brainstorm's actionable items executed or harvested: the daemon sweep reviewed (§f 50 — 15 files, nothing unintended), CI parity verified (§f 19), the rest routed                                                                                                                                                          | 13-13 §f rows verdict-carrying                                                                                        |
| **Everything from the earlier batch stands**: the v0.3.0 GitHub release (Latest), the CI dedup job, the synctest pin, the fileerror split, the plan banner, ROADMAP non-goals, the status index                                                                                                                                       | the 17-13 report §a, unchanged; re-verified by the gates at close                                                     |
| Index integrity: exactly one "Latest snapshot" row, every live-table and manifest link resolves (one wrong filename caught by my own check before finishing)                                                                                                                                                                          | the link loop over the index table                                                                                    |
| The staged-rename daemon blocker pre-empted again (`git reset --mixed` right after each `git mv`)                                                                                                                                                                                                                                     | git status clean of staged entries                                                                                    |

## b) PARTIALLY DONE

1. **The archive verdicts' provenance**: per-item hashes are the daemon's
   file-closing commits, not per-item work commits — the daemon's commit
   churn makes finer attribution unattributable after the fact; the verdicts
   say so by citing file hashes and the batch's reports.
2. **R5 and the owner rulings** — the SDK side is fully released and
   verified; the consumer flip and the ratifications (paste lifecycle,
   success line, ValidateGrant lane — now a ROADMAP Open question) wait on
   the owner.
3. **The 17-13 report's §f arrows** — routed correctly, but the 13-13
   report's superseded f-list rows needed the same treatment and got it
   only at the end (the audit-all catch).

## c) NOT STARTED

1. R5's consumer flip (owner, private repos — paths unknown here).
2. Q16/Q26/Q27 (erraudit, docs-gates repos) and Q38 (SECURITY.md) — the
   whole open TODO_LIST.
3. FEATURES.md VERIFY (stale >360h; the 2026-12-28 work is not reflected).
4. The ROADMAP Ideas backlog (12 demand-gated rows + the older ideas) — no
   consumer signal yet, by design.

## d) TOTALLY FUCKED UP

1. **My first annotation script corrupted the very reports it was
   annotating**: the needle `\n1.` matched the FIRST "1. " anywhere in the
   file (§d, not §f), and the end-anchor `\n\n` swallowed entire sections —
   verdicts landed on the wrong items, most §f verdicts were consumed by
   later replacements, and four survivor verdicts made the corruption look
   partial. The script printed "annotated: 50 items" while writing garbage.
   The commit history shows NO commit ever held the correct annotations —
   the bug produced plausible-looking half-strikes that dprint then
   normalized. **Fix**: rebuild from the pre-mangle commit as the text
   source, patch by section boundary, and validate with the judge
   immediately after every write.
2. **I trusted the script's success print over the file's content** — the
   annotate gate existed the whole time and I ran it only after the whole
   batch (and after writing a status report claiming the archive was done).
   Verify-then-claim, not claim-then-verify.
3. **The mutation/revert collision with the daemon** (from the earlier
   batch, still unfixed as a process): HEAD briefly held a broken channel
   send; the "revert" showed a diff against the mutation. The sweep review
   (13-13 §f 50) closed the loop — nothing unintended survived — but the
   window existed.
4. **Two stale TODO premises were minted yesterday** (Q32 "run by hand",
   Q34 filed while the index did not exist) and one wrong filename in the
   index (the 22-04 report) — all caught today, but each was written from
   memory instead of from the cited file.
5. **The wsl_v5 lesson had to be learned twice**: I dismissed the LSP's
   three warnings as stale noise, then the real gate flagged the same
   three. The rule is "the gate decides, but check before declaring either
   side wrong" — I applied it late.
6. **A chained-verdict monster line on 07-59 §d item 6** (six verdicts
   concatenated by the broken script) sat in the archive until the rebuild;
   the annotate gate's count told me something was wrong and I initially
   read the wrong end of the finding list (my §f items) instead of
   grepping every finding.
7. **The docs-gates judge was run for the first time only at the very end**
   — the repo's CI runs it on every push, so the corpus state I published
   into archived/ would have failed CI on the owner's next push. Local
   parity with CI is not optional in a repo whose CI runs docs gates.

## e) WHAT WE SHOULD IMPROVE

1. **Validate with the judge after every doc-writing step**, not at the
   end: `docs-gates run .` costs <1s and turns silent corruption into
   immediate findings.
2. **Section-boundary patching beats line-scanning**: rebuild from a clean
   source (the pre-mangle commit) split on `##` headers; never first-match
   a numbered needle in a file with many numbered lists.
3. **Learn the `annotate.go` writer before the next archive** — the hand
   script fought the grammar for an hour; the writer exists for exactly
   this (the 17-13 §e item stands).
4. **The daemon demands shorter mutation windows** (or a scratch worktree
   for mutation checks) — the committed-broken-window risk is real and
   recorded twice now.
5. **Row premises at harvest time**: read the cited file before minting a
   row (three stale/misspaced rows across two sessions, all avoidable).
6. **Per-item hash provenance**: capture the work-commit hash at execution
   time (a one-line `git log` note per item), not archaeologically after
   the daemon has interleaved everything.
7. **The release-notes-from-CHANGELOG extraction should be a script** —
   still hand-done; the sed recipe is known.
8. **ROADMAP Ideas rows should carry their report anchor** (`2026-12-28
   fNN`) so future harvests can trace the origin — done for the new rows;
   the older ideas predate the habit.
9. **fresh:skip is the sanctioned exemption for owner-pending and
   conditional items** — use it at report-write time, not after the gate
   flags the item.
10. **The 12 remaining live reports (12-14 era) will hit the cadence
    threshold in ~a week** — archive them proactively in the next session
    instead of letting the age gate turn red.

## f) NEXT

1. Owner: R5 — flip the three consumers to `v0.3.0`, re-run their lint
   against the tag (`buildflow -s nix-hash-fix --fix` per repo).
2. Owner: the rulings (paste lifecycle ratify-or-revert, success line,
   ValidateGrant lane — the ROADMAP Open questions row) and the provider-
   fallback policy.
3. Q38 SECURITY.md response-time commitment (bounded, this repo) → routed —
   TODO_LIST Quality gaps (the "SECURITY.md" row).
4. Q16/Q26/Q27 (erraudit, docs-gates repos) → routed to TODO_LIST Quality gaps,
   the "erraudit upstream opt-in" row, the "Annotator: place a routed verdict"
   row, and the "docs-gates guard: no routed arrow" row.
5. FEATURES.md VERIFY pass (stale >360h).
6. Archive the 12-14-era reports proactively (~7 days before the cadence
   gate turns red). <!-- fresh:skip: scheduled future work, nothing actionable today -->
7. Cut v0.3.1 when the owner wants the `[Unreleased]` Cause fix shipped
   (it also carries the tag's "fifteen"-sentinel README fix).
8. The 12 demand-gated ROADMAP Ideas — revisit on consumer signal.
9. Re-verify pkg.go.dev's index flip to v0.3.0 as "Latest" (indexing lag
   at last check).
10. Learn `annotate.go` before the next archive ritual (the 17-13 §e item).
    <!-- fresh:skip: skill-learning note, no repo change -->

## g) QUESTIONS FOR THE OWNER

1. **Archive provenance bar**: the 100+ archive verdicts cite per-FILE
   hashes and the batch reports, not per-item work commits (the daemon's
   interleaving makes per-item hashes unattributable after the fact). Is
   that bar acceptable, or should future archives wait for a quiet window
   and pin exact hashes?
2. **Release cadence**: ship `[Unreleased]` (the Cause nil fix + the tag's
   README fix) as v0.3.1 now that v0.3.0 is published, or accumulate?
3. **The validate-with-the-judge gate**: should `docs-gates run .` join the
   repo's standing local battery (AGENTS.md Commands) so every session
   closes with the corpus green, matching what CI enforces?
