# Status: Backlog Execution — Sentinel Contract, Loopback Failure Tests, Docs Examples, Browser Verdict

**Created:** 2026-12-28 · Crush session (glm-5.3-flash main, no subagents — the
one dispatched research agent died to the z.ai 5-hour limit and was not
replaced per the provider rule) · backlog basis: `TODO_LIST.md` quality gaps
plus the 13-01 report's SDK leftovers.

## a) Fully done

| Item                                                                                                                                                                                                                                                | Proof                                                                                                                                                                                                                                                                                                                                                                                      |
| --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| The repo was RED at session start: `TestNoGoFileExceeds300Lines` failed (filestore_test.go 307). Split by concern, guard green                                                                                                                      | `go test -run TestNoGoFileExceeds300Lines` ok; filestore_test.go 307→184, new filestore_record_test.go 132                                                                                                                                                                                                                                                                                 |
| Q10 half 2: guards_test.go split (300→196), the loopback second-redirect concern moved out                                                                                                                                                          | loopback_second_redirect_test.go 119; race suite green                                                                                                                                                                                                                                                                                                                                     |
| Q29: `errNilGrant` consolidated into errors.go beside its three siblings (was alone in filestore.go)                                                                                                                                                | errors.go 174, filestore.go 167; `go build` ok; freeze test green (unexported, no surface change)                                                                                                                                                                                                                                                                                          |
| Q28: `Cause` returned nil for a join whose cause element is nil — a real defect against its own contract; FIXED, then pinned                                                                                                                        | probe (deleted after use) showed `Cause(join) = <nil>`; errors.go causeBeside skips nil elements; two table rows in errors_cause_test.go (comparable `[3]error` join type)                                                                                                                                                                                                                 |
| Q3+Q4: the last two untested `ErrLoopback` branches now tested via the unexported `Client.listenLoopback` seam (per-client, race-free — no package var)                                                                                             | loopback_failure_test.go: failed bind (`ErrLoopback` + cause + no record written) and failed server (closed listener → `ErrLoopback` "redirect server" + record cleared); 14 loopback tests green                                                                                                                                                                                          |
| Q1: the one-sentinel contract is pinned by a walk over every flow — 26 scenarios, exactly one sentinel each, the two zero-sentinel seams among them                                                                                                 | sentinel_contract_test.go + sentinel_cases_test.go + sentinel_flow_cases_test.go; the sentinel set is cross-checked against errors.go by count, so a new sentinel cannot dodge the walk                                                                                                                                                                                                    |
| The pre-existing gate debt on pasteflow.go (err113 x2, committed before this session) fixed with one reasoned `//nolint:err113` (the refusal text is data beside the sentinel; consumers classify by `ErrConsentRefused`)                           | golangci 0 issues; refusalCause single-return restructure keeps the pinned cause text byte-identical (pasteflow_test.go:201 green)                                                                                                                                                                                                                                                         |
| Q13 + 13-01 §f 13/14: README gained `RunPasteSignIn`, `LoadGrantFile`, `SaveGrantFile`, and `Cause` blocks; four new Example functions                                                                                                              | readme gate: 8 blocks ↔ 8 Examples, all matched; readme_test.go now globs every example file so the gate survives the example split                                                                                                                                                                                                                                                        |
| 13-01 §f 27: the `assertWrap` unparam finding fixed at the root (the `text` parameter was "" at all six call sites — removed)                                                                                                                       | golangci 0 issues; call sites updated in filestore_test.go + grantfile_test.go                                                                                                                                                                                                                                                                                                             |
| Q17: all three courtesy pages rendered in a real browser (firefox headless), light AND dark, 390px narrow viewport — verdict: clean everywhere                                                                                                      | 6 PNGs under `~/.cache/go-google-oauth-q17/`; dark forced via profile pref `layout.css.prefers-color-scheme.content-override=0`; favicon: the pages carry no favicon link, and the browser's /favicon.ico probe is pinned server-side by `TestRunLoopbackSignInFaviconProbeAnswersNoSignIn`                                                                                                |
| Q14: the `unauthorized_client` mapping is spec-verified — RFC 6749 §5.2 fetched verbatim: "The authenticated client is not authorized to use this authorization grant type", the token endpoint's answer for a client barred from the refresh grant | RFC text in this report; verdict + the honest residual (real Google never asked — provider limit) recorded in AGENTS.md error contract                                                                                                                                                                                                                                                     |
| Q23+Q24+Q25: the dedup audits reproduced with the current binary (`--type-aware` is now the default `--semantic`; the old flag is gone)                                                                                                             | `-t 1` over 48 files: 156 groups, **0 actionable** (142 non-actionable boilerplate, 14 filtered single-statement test idioms — `t.Parallel()`, `t.Helper()`, one-line error guards, lock pairs); the 14 pattern-actionable groups are README-example preambles (pinned verbatim by the readme gate — extraction would break it) and test scaffolding; `art-dupl check .` 0 new vs baseline |
| Q25 recorded: the command + today's numbers live in AGENTS.md Commands, with the filter-inspection verdict                                                                                                                                          | AGENTS.md Commands + the paragraph after it                                                                                                                                                                                                                                                                                                                                                |
| 13-01 §f 26: root-caused — the LSP's err113 findings were (1) real gate findings from a pre-session daemon commit, now fixed, and (2) stale cache afterwards; an LSP restart clears them, gate and LSP agree                                        | lsp_diagnostics: zero findings project-wide after restart                                                                                                                                                                                                                                                                                                                                  |
| 13-01 §f 47 verdict: NOT-DO — the paste flow renders no browser page (courtesy pages are loopback-only, golden-pinned); the report's premise was wrong                                                                                              | `courtesyPage` referenced only from loopback.go; pasteflow.go touches no renderer                                                                                                                                                                                                                                                                                                          |
| 13-01 §f 32: the transport-seam doc correction got its CHANGELOG row (new `[Unreleased]` section, which also records the Cause fix and the test hardening)                                                                                          | CHANGELOG.md Unreleased                                                                                                                                                                                                                                                                                                                                                                    |
| README staleness fixed on sight: "Failures are fifteen stdlib sentinels" → seventeen (the table always said 17)                                                                                                                                     | README error contract intro                                                                                                                                                                                                                                                                                                                                                                |
| TODO_LIST harvested per the docs-health skill: 14 completed rows deleted (substance now in CHANGELOG/reports), 7 new evidence-cited rows added, Q14 closed with its verdict                                                                         | TODO_LIST.md (R5 + Q16/Q26/Q27 + Q30–Q37)                                                                                                                                                                                                                                                                                                                                                  |
| Full gate battery green at close: race (both packages), vet, golangci 0, strict erraudit 0, coverage **95.0%** (was 94.2%), dprint clean, govulncheck "No vulnerabilities found" (go1.27.5), art-dupl 0 new                                         | the commands in AGENTS.md Commands, run after the last edit                                                                                                                                                                                                                                                                                                                                |

## b) Partially done

- **Q14's empirical leg**: whether real Google ever answers a refresh with
  `unauthorized_client` was not asked — the one research subagent died to
  the z.ai 5-hour limit (resets 06:58 on 2026-12-28) and no live OAuth
  client exists here. The spec-verified verdict stands on its own; an
  unmapped code would be inert, so nothing is at risk while it stays
  unverified.

## c) Not started

- The owner-gated items (R5 tag push, consumer flips, GitHub Release) and
  the rows harvested into TODO_LIST (Q30–Q37) — untouched by design.
- FEATURES.md freshness (336h at the last buildflow run) — no feature
  changed this session, but the doc deserves a VERIFY pass soon.

## d) Totally fucked up (honest)

1. **I broke the lint gate myself, twice, while fixing it**: the first
   `fmt.Errorf("%s", code)` attempt on refusalCause did NOT clear err113
   (it flags `%w`-less fmt.Errorf too — I had not verified the rule's
   scope before editing), and my first `//nolint:wrapcheck` placement was
   reformatted onto the wrong line (nolintlint "unused"). Both cost a
   re-run each; the empirical lesson: run the gate between attempts
   instead of trusting the linter-name intuition.
2. **The multiedit on loopback_failure_test.go landed half-applied** (a
   no-op edit reported as a failure, a misplaced `bindConfig` line), and I
   caught it only by re-reading the file — the tool result said "3 of 4"
   and I nearly moved on.
3. **A no-op whitespace edit corrupted readme_test.go** (two closing
   braces merged onto one line) and I did not notice for two tool calls —
   the compiler caught it, not me.
4. **The daemon committed my work ~10 times mid-session**, including the
   moment I assumed `git worktree HEAD` was "pre-session" — the worktree I
   built to compare the gate against HEAD contained my own changes, and
   the pre-session comparison had to be redone against `0a36390` by name.
   Check `git log` before reasoning about "HEAD" in this repo.
5. **The first dark-mode screenshot batch silently produced light
   renders** (identical file sizes were the tell); I had guessed a pref
   value without verifying it. The corrected run (pref value 0, not 1) is
   the one this report records.

## e) What to improve

- The `--type-aware` flag name in the two old reports no longer exists
  (the tool renamed it to `--semantic`, on by default): future audits
  should record the binary version beside the numbers (2026-12-28: not
  recorded — one more thing to add to the AGENTS line next time it
  changes).
- A rendered-image check should compare against expectation (file size
  deltas flagged the dark failure) — "no error output" is not a verdict.
- nolint directives survive `golangci-lint fmt` only when the line stays
  under the formatter's wrap width: keep reasons short enough to fit on
  the finding line.

## f) Up to 50 things to do next (owner actions first)

1. Owner: push tag `v0.3.0` (R5), then flip the three consumers.
2. Owner: ratify the two rulings the 13-01 report lists (refused-client
   carve-out; paste record keep-until-completion) — still unanswered.
3. Owner: the `SignInOptions.ValidateGrant` v0.4 lane (13-01 §f 20) → routed —
   ROADMAP Open questions (the "ValidateGrant v0.4 lane" question).
4. Q30–Q37 as harvested into TODO_LIST (fileerror headroom, CI dedup +
   coverage gates, synctest for the abandoned read, status index,
   plan-doc banner, archive ritual, ROADMAP non-goals).
5. Q16/Q26/Q27 stay with the erraudit and docs-gates repos → routed to TODO_LIST
   Quality gaps, the "erraudit upstream opt-in" row, the "Annotator: place a
   routed verdict" row, and the "docs-gates guard: no routed arrow" row.
6. FEATURES.md VERIFY pass (stale >336h).
7. The empirical `unauthorized_client` check whenever a live Google client
   exists (b) — attach the answer to the AGENTS.md error-contract bullet.
8. The `String()` on `FileErrorKind` and the stray-paste hint constant
   stay ROADMAP demand-gated (13-01 §f 30/31).
9. Q33's synctest work may want `testing/synctest`'s experimental status
   re-checked first (Go 1.27).
10. When the dedup numbers next change, re-run the inspection paragraphs
    of Q23/Q24 rather than trusting the recorded counts. <!-- fresh:skip: conditional standing instruction, nothing actionable today -->

## g) Questions for the owner

1. **Tag**: R5 is the only release row left — may the tag push happen next
   session (unchanged from 13-01)?
2. **Provider rule check**: the research subagent died to the z.ai 5-hour
   limit; per the standing rule I did not switch providers and did the
   verification by hand where possible. Is the fall-back-to-hand-tools
   path the one you want, or should blocked external research park as a
   TODO row instead?
