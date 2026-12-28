# Todo List

Actionable, bounded work for `go-google-oauth`. Open items only: a completed
row moves to `CHANGELOG.md`, and an idea or an owner decision lives in
`ROADMAP.md`. Evidence is the code path plus the report that raised it; the
source reports are `docs/status/2026-12-06_01-58_error-management-rework-uncommitted.md`,
`docs/status/2026-12-14_02-49_loopback-ux-polish-and-gates-status.md`, and
the two archived 2026-12-27 reports (`docs/status/archived/MANIFEST.md`).

## Release

| ID | Task                                                                                                                                                        | Status |
| -- | ----------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| R5 | Owner: flip the three consumers from the commit pin to the tag `v0.3.0` and re-run each repo's lint against it (`buildflow -s nix-hash-fix --fix` per repo) | TODO   |

## Quality gaps

| ID  | Task                                                                                                                                                                  | Status |
| --- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Q16 | erraudit upstream opt-in: stop asserting the project enforces `samber/oops` unless it is configured (repo: erraudit; 07-59 report §f 38)                              | TODO   |
| Q26 | Annotator: place a routed verdict at the END of a multi-line prose item instead of mid-sentence (repo: docs-gates; 07-41 report §f 46, §d 4)                          | TODO   |
| Q27 | docs-gates guard: no routed arrow may cite a removed row — the 02:49 report's arrows went stale silently when rows were closed (repo: docs-gates; 07-41 report §f 47) | TODO   |
| Q38 | SECURITY.md: add the vulnerability-response-time commitment (the standing buildflow finding; the 2026-12-28 13-13 report f18)                                         | TODO   |
