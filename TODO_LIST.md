# Todo List

Actionable, bounded work for `go-google-oauth`. Open items only: a completed
row moves to `CHANGELOG.md`, and an idea or an owner decision lives in
`ROADMAP.md`. Evidence is the code path plus the report that raised it; the
source reports are `docs/status/2026-12-06_01-58_error-management-rework-uncommitted.md`
and `docs/status/2026-12-14_02-49_loopback-ux-polish-and-gates-status.md`.

## Release

| ID | Task                                                                                                                                                                                                                                                                                                                                              | Status |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| R2 | DONE 2026-12-27: both remaining consumers bumped (v0.2.0 `Cause`/`ErrClientRejected` adoption in the morning, then the 0.3.0 commit pin with the file helpers, `FileError` and `SignInRecordPath` adoptions); behaviour changes recorded in each consumer's private CHANGELOG; refused-client advice class + diagnostics row landed in InboxClean | DONE   |
| R3 | DONE 2026-12-27: v0.3.0 features (CHANGELOG section `[0.3.0] - 2026-12-26`)                                                                                                                                                                                                                                                                       | DONE   |
| R4 | DONE 2026-12-27: all gates green in a quiet window (race, vet, golangci, strict erraudit, coverage 94.1%, dprint, govulncheck, dedup 0 groups), annotated tag `v0.3.0` created locally — the owner pushes the tag                                                                                                                                 | DONE   |

## Quality gaps

| ID  | Task                                                                                                                                                                                                  | Status |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Q1  | One-sentinel contract test: walk every flow and assert exactly one package sentinel per failure, pinning the claim in `AGENTS.md`, `README.md` and `DOMAIN_LANGUAGE.md` (errors.go; report §f 8)      | TODO   |
| Q3  | ErrLoopback bind test: force a failed listener bind, which needs an unexported listen seam (`loopback.go:88`; report §f 5)                                                                            | TODO   |
| Q4  | ErrLoopback server test: force a failed redirect server (`loopback.go:118`; report §f 6)                                                                                                              | TODO   |
| Q10 | Split test files at the ceiling: four files sit at 297-300 lines before the next addition (`guards_test.go`, `filestore_test.go`, `loopback_test.go`, `googletest/tokenserver_test.go`; report §f 33) | TODO   |
| Q13 | Cause Example: a runnable godoc example, with its README block (`example_test.go`; report §f 40)                                                                                                      | TODO   |
| Q14 | Verify unauthorized_client: confirm Google answers a refresh with it, or map `invalid_client` only (`grant.go:238`; report §f 7)                                                                      | TODO   |
| Q16 | erraudit upstream opt-in: stop asserting the project enforces `samber/oops` unless it is configured (repo: erraudit; report §f 38)                                                                    | TODO   |
| Q17 | Courtesy page browser check: render the three pages in a real browser (dark mode, narrow viewport, favicon) and record the verdict (`loopback.go`; UX report §f 4, 35)                                | TODO   |
| Q23 | Inspect the 7 filtered suppressed `art-dupl` groups once and record what the filter hides (07-41 §f 30; 04-18 §f 6)                                                                                   | TODO   |
| Q24 | Spot-check a sample of the 106 non-actionable clone groups for a hidden harmful clone (07-41 §f 31; 04-18 §f 7)                                                                                       | TODO   |
| Q25 | Record the `art-dupl --type-aware -t 1` numbers in AGENTS Commands from a reproduced run over a recorded baseline (07-41 §f 29; 04-18 §f 2)                                                           | TODO   |
| Q26 | Annotator: place a routed verdict at the END of a multi-line prose item instead of mid-sentence (repo: docs-gates; 07-41 §f 46, §d 4)                                                                 | TODO   |
| Q27 | docs-gates guard: no routed arrow may cite a removed row — the 02:49 report's arrows went stale silently when rows were closed (repo: docs-gates; 07-41 §f 47)                                        | TODO   |
| Q28 | Cause nil-element join test: pin what `Cause` answers for a join whose cause element is nil (`errors.go:135`; session 2026-12-14)                                                                     | TODO   |
| Q29 | Private sentinel home: `errNilGrant` declares in `filestore.go` while its three siblings live in `errors.go`; consolidate (`filestore.go`; session 2026-12-14)                                        | TODO   |
