# Todo List

Actionable, bounded work for `go-google-oauth`. Open items only: a completed
row moves to `CHANGELOG.md`, and an idea or an owner decision lives in
`ROADMAP.md`. Evidence is the code path plus the report that raised it; the
source reports are `docs/status/2026-12-06_01-58_error-management-rework-uncommitted.md`
and `docs/status/2026-12-14_02-49_loopback-ux-polish-and-gates-status.md`.

## Release

| ID | Task                                                                                                                                                                                                            | Status |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| R1 | Release v0.2.0: choose the scope (`ROADMAP.md` Open questions), cut the CHANGELOG section, tag, then verify the module proxy and pkg.go.dev (`CHANGELOG.md`; report §f 41, 42)                                  | TODO   |
| R2 | Consumer v0.2.0 bump: record the six behaviour changes in each private CHANGELOG, delete the private cause helpers, and fix the two adapters that misclassify a refresh or a loopback failure (report §f 17-23) | TODO   |

## Quality gaps

| ID  | Task                                                                                                                                                                                                  | Status |
| --- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| Q1  | One-sentinel contract test: walk every flow and assert exactly one package sentinel per failure, pinning the claim in `AGENTS.md`, `README.md` and `DOMAIN_LANGUAGE.md` (errors.go; report §f 8)      | TODO   |
| Q2  | Cause sibling rule test: a second join on top answers its sibling (`errors.go`; report §f 11)                                                                                                         | TODO   |
| Q3  | ErrLoopback bind test: force a failed listener bind, which needs an unexported listen seam (`loopback.go:88`; report §f 5)                                                                            | TODO   |
| Q4  | ErrLoopback server test: force a failed redirect server (`loopback.go:118`; report §f 6)                                                                                                              | TODO   |
| Q5  | ErrNoRefreshToken file-unchanged test: an existing grant file stays byte identical when consent returns no refresh token (`signin.go:227`; report §f 12)                                              | TODO   |
| Q6  | LoadClient permission-denied test: `ErrCredentialsLoad` with `fs.ErrPermission` (`client.go`; report §f 13)                                                                                           | TODO   |
| Q7  | Stale-state message test: pin the "begin a new sign-in" text (`errors.go:73`; report §f 14)                                                                                                           | TODO   |
| Q8  | Zero-Client loopback test: the zero `Client` path through `RunLoopbackSignIn` (`loopback.go`; report §f 15)                                                                                           | TODO   |
| Q9  | 300-line guard test: fail on any Go file over 300 lines, the rule `AGENTS.md` states without a test (report §f 32)                                                                                    | TODO   |
| Q10 | Split test files at the ceiling: four files sit at 297-300 lines before the next addition (`guards_test.go`, `filestore_test.go`, `loopback_test.go`, `googletest/tokenserver_test.go`; report §f 33) | TODO   |
| Q11 | README sentinel lockstep test: hold the sentinel table to the exported `Err*` names (`README.md`; report §f 34)                                                                                       | TODO   |
| Q12 | Sentinel contract test: every exported `Err*` is a plain `errors.New` value with the `googleoauth:` prefix (`errors.go`; report §f 39)                                                                | TODO   |
| Q13 | Cause Example: a runnable godoc example, with its README block (`example_test.go`; report §f 40)                                                                                                      | TODO   |
| Q14 | Verify unauthorized_client: confirm Google answers a refresh with it, or map `invalid_client` only (`grant.go:238`; report §f 7)                                                                      | TODO   |
| Q15 | Strict audit in CI: run the `erraudit` command in `ci.yml`, or stop calling it a gate (`.github/workflows/ci.yml`; report §f 35)                                                                      | TODO   |
| Q16 | erraudit upstream opt-in: stop asserting the project enforces `samber/oops` unless it is configured (repo: erraudit; report §f 38)                                                                    | TODO   |
| Q17 | Courtesy page browser check: render the three pages in a real browser (dark mode, narrow viewport, favicon) and record the verdict (`loopback.go`; UX report §f 4, 35)                                | TODO   |
| Q18 | Courtesy page golden test: pin the full documents, not fragments, so a styling regression fails a test (`loopback_pages_test.go`; UX report §f 5)                                                     | TODO   |
| Q19 | Contrast audit: WCAG-check the accent colors in the light and dark variants (`loopback.go`; UX report §f 6)                                                                                           | TODO   |
| Q20 | Split courtesy pages file: move the page renderer out of `loopback.go` before its next edit (two lines of headroom; UX report §f 7)                                                                   | TODO   |
| Q21 | Consumer adapter output test: pin the auth flow's printed URL and waiting line in an adapter test (repo: pim-sync; UX report §f 8)                                                                    | TODO   |
| Q22 | Courtesy page render and well-formedness test: render every kind through a template directly and re-parse with HTMLParser (`loopback_pages_test.go`; UX report §f 29, 30)                             | TODO   |
| Q23 | Robots and favicon test: pin that such probes get no channel send and a harmless page (`loopback.go`; UX report §f 34)                                                                                | TODO   |
| Q24 | Consumer waiting-line policy: decide whether the consumer's advice formatter suppresses or echoes the waiting line (repo: pim-sync; UX report §f 43)                                                  | TODO   |
