# Todo List

Actionable, bounded work for `go-google-oauth`. Open items only: a completed
row moves to `CHANGELOG.md`, and an idea or an owner decision lives in
`ROADMAP.md`. Evidence is the code path plus the report that raised it; the
source reports are `docs/status/2026-12-06_01-58_error-management-rework-uncommitted.md`,
`docs/status/2026-12-14_02-49_loopback-ux-polish-and-gates-status.md`, and
`docs/status/2026-12-27_13-01_backlog-execution-refused-client-reach-and-tag-honesty-status.md`.

## Release

| ID | Task                                                                                                                                                     | Status |
| -- | -------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| R5 | Owner: push tag `v0.3.0`, then flip the three consumers from the commit pin to the tag and verify the proxy (the 13-01 report's §f 1, 7, 8, 9)          | TODO   |

## Quality gaps

| ID  | Task                                                                                                                                                                                       | Status |
| --- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------ |
| Q3  | ErrLoopback bind test: force a failed listener bind, which needs an unexported listen seam (`loopback.go:88`; report §f 5)                                                                | TODO   |
| Q16 | erraudit upstream opt-in: stop asserting the project enforces `samber/oops` unless it is configured (repo: erraudit; report §f 38)                                                         | TODO   |
| Q26 | Annotator: place a routed verdict at the END of a multi-line prose item instead of mid-sentence (repo: docs-gates; 07-41 §f 46, §d 4)                                                     | TODO   |
| Q27 | docs-gates guard: no routed arrow may cite a removed row — the 02:49 report's arrows went stale silently when rows were closed (repo: docs-gates; 07-41 §f 47)                             | TODO   |
| Q30 | Give `fileerror_test.go` (292 lines) headroom before the next FileError test breaks the 300-line guard (`fileerror_test.go`; 13-01 §f 24)                                                 | TODO   |
| Q31 | CI: add the `art-dupl check .` step so zero-new-clones is enforced, not audited by hand (`.github/workflows/ci.yml`; 13-01 §f 18, 46; the baseline is `.art-dupl-baseline.json`)          | TODO   |
| Q32 | CI: consider a coverage-floor step (the 90% gate is run by hand today) (`.github/workflows/ci.yml`; 13-01 §f 19)                                                                          | TODO   |
| Q33 | Synctest-based test for the paste flow's abandoned-goroutine read (coverage headroom for `readPastedLine`, `pasteflow.go:153`; 13-01 §f 34)                                               | TODO   |
| Q34 | Add the status-index convention (`docs/status/README.md` live-reports table); the repo now holds enough live reports to want it (13-01 §f 16)                                             | TODO   |
| Q35 | Write the plan-doc execution banner in `docs/planning/2026-12-26_13-57_SUPERB-consumer-consolidation-pareto-plan.md` pointing at the two status reports (13-01 §f 17)                      | TODO   |
| Q36 | Archive the 2026-12-27 status reports per the manifest ritual once their items land (13-01 §f 49)                                                                                         | TODO   |
| Q37 | Record the consolidation plan's rejected candidates (scope constants, error-family mapping in the SDK) as ROADMAP non-goals so they stop resurfacing (13-01 §f 28)                        | TODO   |
