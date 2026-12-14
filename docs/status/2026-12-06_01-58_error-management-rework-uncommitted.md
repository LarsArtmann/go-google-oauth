# Status report: error management rework, uncommitted

Written 2026-12-06 01:58 CET (Sunday), about the session that started with
`erraudit lint ./... --max` reporting 64 findings (46 uses of stdlib error constructors and 18 bare
`error` return advisories, counted from the pasted output) and ended with an
error handling rework of the `googleoauth` package.

## Scope

**Describes:** `git rev-parse --short HEAD` = `d29dcf8`, plus an uncommitted
working tree of 18 modified files and 2 new test files (`git status --short`
at report time). ~~Nothing from this session is committed or pushed.~~
Committed as `6da371a` and pushed; CI run 47606620793 passed on it.

**Verified at report time, with fresh commands (every one exit 0):**

| Check            | Command                                                                                        | Result                                                               |
| ---------------- | ---------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| Vet              | `go vet ./...`                                                                                 | clean                                                                |
| Tests, CI parity | `go test -shuffle=on -count=1 ./... -race`                                                     | both packages ok                                                     |
| Coverage         | `go test -count=1 ./... -race -coverprofile=... -covermode=atomic`, then `go tool cover -func` | 93.5% (floor 90%; 92.8% measured at session start before the change) |
| Lint             | `golangci-lint run ./...`                                                                      | "0 issues."                                                          |
| Strict audit     | `erraudit lint ./... --max --disable stdlib_constructor --disable generic_return`              | no findings                                                          |
| Vulnerabilities  | `govulncheck ./...`                                                                            | "No vulnerabilities found."                                          |
| Markdown format  | `dprint check .`                                                                               | clean, re-run after this report was written                          |
| File size rule   | `wc -l *.go googletest/*.go`                                                                   | largest file 300 lines (`guards_test.go`)                            |

`govulncheck` note (2026-12-14): the row above is what the scan answered at
report time. A local scan on Go 1.27.4 now reports five standard-library
findings (GO-2026-7052 among them) that Go 1.27.5 fixes; `GOTOOLCHAIN=go1.27.5
govulncheck ./...` answers "No vulnerabilities found."

Statement coverage of the new or changed functions, from the same run:
`Cause` 100%, `classifyRefreshError` 100%, `LoadClient` 100%,
`ParseRedirect` 100%, `generateState` 100%, `RunLoopbackSignIn` 88.2%,
`bindLoopbackReceiver` 80%.

Consumer evidence: the three consumers' adapters were read with `rg` and
`sed`, read only, to see how they classify this package's errors.

**Not verified here:**

- The three consumers were not built or tested against the new code. They
  pin a released version, and no workspace build was attempted. Which
  version each one pins was not read.
- `ErrClientRejected` also covers `unauthorized_client`. That mapping rests
  on RFC 6749 section 5.2 and on the fake's answers; real Google was never
  asked.
- Two of the four `ErrLoopback` branches have no test: a failed listener bind
  and a failed redirect server. I found no way to force either from outside
  the package.
- ~~CI was not run on this change.~~ done — CI run 47606620793 passed on
  `6da371a`; its jobs were also mirrored locally (vet, race with shuffle,
  coverage, dprint, lint). `erraudit` is not part of CI.
- No message was exercised against real Google; every run used `googletest`.
- The claims "every failure of a flow carries exactly one package sentinel"
  and "a second join on top makes `Cause` answer its sibling" are true by my
  reading of the code. No test enumerates return sites or pins the sibling
  case.
- GitHub state (issues, pull requests, the dependabot bump in the changelog)
  was not looked at, out of scope.
- "Files at most 300 lines" is a guardrail in `AGENTS.md`; a search of the
  test files found no test that enforces it.

## The three questions, answered first

**What did you forget?**

- `doc.go`, the package doc that pkg.go.dev shows. It still names only
  `ErrGrantRevoked` for a failed refresh and does not mention `Cause`.
- The `FEATURES.md` header still says "what v0.1.0 does" and now carries rows
  for unreleased behaviour.
- Tests for the bind and redirect server branches of `ErrLoopback`.
- A test for the join rule I wrote into `AGENTS.md`.
- Building the consumers against the change before calling it additive.
- `TODO_LIST.md`: nothing harvested, and its adoption rows look stale (see f).
- Running with `-shuffle=on`, the CI flag, until this report.

**What could you have done better?**

- The first answer equated "lint is clean" with "error handling is good" and
  answered a request for better error management with one config line. It
  took two pushes to get me to read the code and its consumers.
- I did not say that I had only read the linter output. The reply read like
  a verdict.
- One sentence in my last message was wrong: "all three consumers already
  add their own error family". Two do; the third has that library only as an
  indirect dependency and wraps with plain `fmt.Errorf`. The other two
  reasons against oops stand (verified: its `go.mod` requires an
  OpenTelemetry module; the house policy names a different error library).
- The test file started at 408 lines against a 300 line rule and had to be
  cut up after the fact, with a clumsy intermediate step.
- A "did I verify each sentence" pass was missing before the last message.
- The first draft of this report repeated that mistake: it said 72 findings
  and "about 340 inserted lines" from memory. Both were recounted and fixed.

**What could you still improve?**

- Close the two untested `ErrLoopback` branches and pin the sentinel
  completeness with a test instead of a sentence.
- Update `doc.go` and the `FEATURES.md` header.
- Decide where fix clauses belong and how long they may get.
- Decide whether the SDK should keep echoing the redirect address in errors.
- Adopt the change in the consumers (six behaviour changes to record, three
  private helpers to delete).
- Add the missing guards: a test for the 300 line rule, the strict audit in
  CI or the word "gate" removed.

## a) FULLY DONE

~~All of it is in the working tree, uncommitted,~~ Committed as `6da371a`,
and it passes the gates in the scope table.

| #  | What                                                                                                                                                                                                                                             | Where                                                  | Evidence                                                      |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------ | ------------------------------------------------------------- |
| 1  | The `erraudit` posture: plain `--max` enables two checks that contradict this repo's contract; the strict command with both disabled is the audit                                                                                                | `AGENTS.md` Commands and Error contract                | strict audit exit 0 at report time                            |
| 2  | `Cause(err, sentinel)`: the cause beside a sentinel, seen through plain wraps above the join                                                                                                                                                     | `errors.go:104`                                        | 8 shape rows and 7 joined failure rows; 100% coverage         |
| 3  | `ErrCredentialsLoad`: `LoadClient` could not read or decode the file                                                                                                                                                                             | `client.go`                                            | `TestLoadClientFailuresNameSentinelAndFix`; `LoadClient` 100% |
| 4  | `ErrLoopback`: bind, print, redirect server, ended context in `RunLoopbackSignIn`                                                                                                                                                                | `loopback.go`                                          | print and context branches tested; see b) for the other two   |
| 5  | `ErrClientRejected`: a refresh answered `invalid_client` or `unauthorized_client`                                                                                                                                                                | `grant.go:238`                                         | `TestTokenSourceClassifiesTheRefreshFailure`; 100% coverage   |
| 6  | `ParseRedirect` answers an unparseable address with `ErrRedirectNoCode`                                                                                                                                                                          | `signin.go`                                            | the "unparseable" row in `redirect_test.go`                   |
| 7  | A zero `Client` now says so instead of reading like a bad credentials file                                                                                                                                                                       | `errors.go` (`errZeroClient`), `signin.go`, `grant.go` | `TestZeroClientNamesTheFix`                                   |
| 8  | Fix clauses after the cause in the messages for a revoked grant, a refused client, a missing or corrupt grant or record, an unusable credentials file, a stale state, a token without refresh token                                              | `client.go`, `filestore.go`, `grant.go`, `errors.go`   | asserted by the two new test files                            |
| 9  | Dead error path removed: `generateState` returns no error (`crypto/rand.Read` never does, per `go doc`)                                                                                                                                          | `signin.go:127`                                        | 100% coverage; existing state shape tests unchanged           |
| 10 | Freeze oracle re-frozen for the four new names                                                                                                                                                                                                   | `exported_surface_oracle_test.go`                      | `TestExportedSurfaceIsFrozen` ok                              |
| 11 | Docs: README API table, error contract and example block (mirrored in `example_test.go`), `FEATURES.md`, `CHANGELOG.md` Unreleased, `AGENTS.md`, `DOMAIN_LANGUAGE.md`, the guide (new snippet compile checked), ROADMAP idea for `Cause` removed | the named files                                        | README lockstep test ok; `dprint check .` clean               |

## b) PARTIALLY DONE

<!-- check-rows:ledger -->

| #     | What works now                                                                   | What remains open                                                                                                                    | Blocker                                                | Effort |
| ----- | -------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------ | ------ |
| 1     | `ErrLoopback` on a failed print and on an ended context, both tested             | No test for a failed bind or a failed redirect server (the two untested branches)                                                    | Neither failure can be forced from outside the package | M      |
| 2     | The change is additive and documented                                            | Consumer side untouched: six behaviour changes to record, three private cause helpers to delete, two adapters that misclassify today | Private repositories; a version bump                   | M to L |
| ~~3~~ | ~~Every doc except one is updated~~ done — doc.go updated (this pass)            | ~~`doc.go` not updated~~                                                                                                             | ~~Forgotten, not blocked~~                             | ~~S~~  |
| ~~4~~ | ~~`FEATURES.md` rows are current~~ done — FEATURES.md header updated (this pass) | ~~Its header still scopes the table to v0.1.0~~                                                                                      | ~~Forgotten, not blocked~~                             | ~~S~~  |
| 5     | CHANGELOG has a complete Unreleased section                                      | No version chosen, no tag                                                                                                            | Owner decision (question 2)                            | S      |
| ~~6~~ | ~~The code passes every gate locally~~ done at `6da371a`                         | ~~Not committed, not in CI~~                                                                                                         | ~~Harness forbids commits without a request~~          | ~~S~~  |

## c) NOT STARTED

<!-- check-rows:ledger -->

| #     | What is planned                                                                                                                                                             | Why not started                                                          | Still wanted? |
| ----- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ | ------------- |
| ~~1~~ | ~~Commit of the 20 files~~ done at `6da371a`                                                                                                                                | ~~Harness rule; the auto-commit daemon had not picked them up by 01:58~~ | ~~Yes~~       |
| ~~2~~ | ~~A CI run on the change~~ done — CI run 47606620793 passed on 6da371a                                                                                                      | ~~Nothing pushed~~                                                       | ~~Yes~~       |
| 3     | Consumer adoption: changelog entries, helper removal, two adapter fixes, a build against the new version                                                                    | Private repositories, out of this session's scope                        | Yes           |
| 4     | A test that walks every flow and asserts exactly one package sentinel                                                                                                       | Written as a doc claim first                                             | Yes           |
| 5     | A test for the `Cause` sibling rule                                                                                                                                         | Same                                                                     | Yes           |
| 6     | A guard test for "files at most 300 lines"                                                                                                                                  | Pre-existing gap, noticed while editing                                  | Yes           |
| 7     | `erraudit` in CI                                                                                                                                                            | Pre-existing gap, noticed while reading `ci.yml`                         | Decide        |
| ~~8~~ | ~~Harvest of this report into `TODO_LIST.md` and `ROADMAP.md`~~ done — this run harvested the report into TODO_LIST and ROADMAP                                             | ~~This report is the input~~                                             | ~~Yes~~       |
| 9     | Roadmap items, untouched: revocation hook, context-free file helpers, env-held credentials constructor, vault backed store, sign-in pages sub-module, documentation website | Demand-gated in `ROADMAP.md`                                             | When demanded |

## d) TOTALLY FUCKED UP

<!-- check-rows:ledger -->

| #      | What is wrong                                                                                                                                                                                                                                              | Severity                                                                                                                      | Root cause                                                         | Mitigation                                                                    |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ | ----------------------------------------------------------------------------- |
| ~~1~~  | ~~The first two answers of the session were a config line and a defence of it, for a request that asked for better error handling~~ done — resolved in the reporting session; the lesson is in e)                                                          | ~~Cost the owner two prompts~~                                                                                                | ~~Judged from linter output instead of code and consumers~~        | ~~Done in this session; the lesson is in e)~~                                 |
| ~~2~~  | ~~My last message overstated one fact ("all three consumers add their own error family")~~ done — corrected in the report body                                                                                                                             | ~~Low; the conclusion survives~~                                                                                              | ~~No verification pass before sending~~                            | ~~Corrected here~~                                                            |
| ~~3~~  | ~~`doc.go`, the public package doc, is stale by omission while every other doc was updated~~ done — doc.go updated (this pass)                                                                                                                             | ~~Medium; it is what pkg.go.dev shows~~                                                                                       | ~~Forgot the file exists~~                                         | ~~Not fixed at report time; f item 3~~                                        |
| 4      | "Every failure of a flow carries exactly one package sentinel" is written in `AGENTS.md`, the README and the glossary, on reading alone                                                                                                                    | Medium; a doc claim without a pin                                                                                             | Wrote the claim before the test                                    | Not fixed; f item 8                                                           |
| 5      | A sentinel was added to two branches that have no test (bind failure, server failure)                                                                                                                                                                      | Medium                                                                                                                        | No seam to force the failures                                      | Not fixed; f items 5 and 6                                                    |
| 6      | Four test files sit at 297 to 300 lines (`guards_test.go`, `googletest/tokenserver_test.go`, `filestore_test.go`, `loopback_test.go`) and no test enforces the 300 line rule                                                                               | Medium; the next test line breaks it                                                                                          | Pre-existing; `client_test.go` hit the ceiling during this session | Not fixed; f items 32 and 33                                                  |
| ~~7~~  | ~~Pre-existing: `ROADMAP.md` names one private consumer in this public repo while `AGENTS.md` says the public file names none~~ done — ROADMAP no longer names a consumer (this pass)                                                                      | ~~Low; a disclosure question~~                                                                                                | ~~Pre-existing~~                                                   | ~~Question 3~~                                                                |
| 8      | Pre-existing: the README says never log a redirect address, yet `ErrRedirectNoCode` and `ErrRedirectNoState` put the whole address into the error, and an address missing its state still carries the code. I matched that behaviour for the parse failure | Low (the README notes a stolen code alone is worthless because of PKCE) but it is a contradiction between two README sections | Pre-existing design choice                                         | Decision; f item 25                                                           |
| ~~9~~  | ~~Nothing is committed: 337 inserted lines across 18 tracked files plus two new test files of 460 lines exist only in the working tree~~ done at `6da371a`                                                                                                 | ~~Medium until committed~~                                                                                                    | ~~Harness rule~~                                                   | ~~f item 10~~                                                                 |
| ~~10~~ | ~~The editor's diagnostics were stale the whole session (reporting a deleted file and parse errors on files that compile)~~ **NOT-DO — tooling, not the repository; the CLI gates were used instead.**                                                     | ~~None for the repo~~                                                                                                         | ~~Tooling; cause not investigated~~                                | ~~I relied on the CLI gates; do not trust those diagnostics until restarted~~ |

## e) WHAT WE SHOULD IMPROVE

<!-- check-rows:ledger -->

| #     | What is suboptimal                                                                                                  | Impact                                    | Suggested fix                                                                     |
| ----- | ------------------------------------------------------------------------------------------------------------------- | ----------------------------------------- | --------------------------------------------------------------------------------- |
| 1     | Judging a library's error handling from a linter                                                                    | Two wasted prompts; a wrong first verdict | Read the package and its consumers before answering "can this be better"          |
| 2     | Not saying what was and was not looked at                                                                           | The reply reads as a verdict              | State the evidence and its limit in the first sentence                            |
| 3     | Doc claims about error completeness with no test behind them                                                        | Regressions would be silent               | A test that walks every flow and asserts one package sentinel per failure         |
| 4     | No seam to force a bind or server failure in the loopback receiver                                                  | Two sentinel branches are untested        | An unexported hook for the listen call, or an injected listener factory           |
| 5     | Fix clauses are mixed into SDK strings; one is about 110 characters                                                 | Long log lines; taste unclear             | Decide the length budget; consider exposing the clause as data if a consumer asks |
| 6     | A flow level sentence ("a fresh sign-in writes a new one") lives in the storage layer (`FileStore`)                 | Small layering smell                      | Accept, or move it once a re-wrap that keeps the join shape exists                |
| ~~7~~ | ~~The house error library is not used here, and nothing says so~~ done — AGENTS.md records the stdlib-only decision | ~~Future sessions re-litigate it~~        | ~~One line in `AGENTS.md`: stdlib only, closed dependency set, by decision~~      |
| 8     | Under `--max`, `erraudit` reports "project enforces samber/oops" here, where nothing configures that                | Misleading findings in stdlib projects    | Upstream in erraudit: opt in per project                                          |
| 9     | The strict audit is called a gate but CI does not run it                                                            | The gate depends on someone remembering   | Add it to `ci.yml` or drop the word                                               |
| 10    | No guard test for the 300 line rule                                                                                 | The rule breaks silently                  | A test that fails on any file over 300 lines                                      |
| 11    | Four test files at the 300 line edge                                                                                | The next addition breaks the rule         | Split them by theme before adding tests                                           |
| 12    | The README sentinel table is kept in step with code by hand                                                         | Silent drift                              | A lockstep test like the README code block test                                   |

## f) Up to 50 things to get done next

Ranked by impact inside each tier. "Now" means before this change is tagged.
"At bump" means in the consumers' private repositories. "Fuel" is roadmap
material, not a commitment.

<!-- check-rows:ledger -->

| #      | Task                                                                                                                                                                                                       | Tier                                                                                                                                                             | Impact       | Effort | Category          |
| ------ | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------ | ------ | ----------------- |
| ~~1~~  | ~~Decide the four new names: keep, rename or drop `ErrClientRejected` (the one no consumer asked for)~~ done at `6da371a`                                                                                  | ~~Now~~                                                                                                                                                          | ~~Critical~~ | ~~S~~  | ~~Decision~~      |
| 2      | Choose the version: its own minor release, or bundled with the other v0.2.0 candidates **→ routed to ROADMAP Open questions section, the "Release scope" item**                                            | Now                                                                                                                                                              | Critical     | S      | Decision          |
| ~~3~~  | ~~Update `doc.go`: the refused client beside `ErrGrantRevoked`, and `Cause` in the non-goal bullet~~ done — doc.go now names ErrClientRejected and Cause (this pass)                                       | ~~Now~~                                                                                                                                                          | ~~High~~     | ~~S~~  | ~~Documentation~~ |
| ~~4~~  | ~~Fix the `FEATURES.md` header (says v0.1.0, carries unreleased rows)~~ done — FEATURES.md header now covers the unreleased surface (this pass)                                                            | ~~Now~~                                                                                                                                                          | ~~Medium~~   | ~~S~~  | ~~Documentation~~ |
| 5      | Test the failed-bind branch of `ErrLoopback` **→ routed to TODO_LIST Quality gaps section, the "ErrLoopback bind test" row**                                                                               | Now                                                                                                                                                              | High         | M      | Quality           |
| 6      | Test the failed-redirect-server branch of `ErrLoopback` **→ routed to TODO_LIST Quality gaps section, the "ErrLoopback server test" row**                                                                  | Now                                                                                                                                                              | High         | M      | Quality           |
| 7      | Verify that Google answers a refresh with `unauthorized_client`, or map `invalid_client` only **→ routed to TODO_LIST Quality gaps section, the "Verify unauthorized_client" row**                         | Now                                                                                                                                                              | High         | S      | Bug               |
| 8      | Add a test that walks every flow and asserts exactly one package sentinel per failure **→ routed to TODO_LIST Quality gaps section, the "One-sentinel contract test" row**                                 | Now                                                                                                                                                              | High         | M      | Quality           |
| ~~9~~  | ~~Commit the 20 files once items 1 to 4 are settled~~ done at `6da371a`                                                                                                                                    | ~~Now~~                                                                                                                                                          | ~~Critical~~ | ~~S~~  | ~~Process~~       |
| ~~10~~ | ~~Push and watch `ci.yml` on that commit~~ done — CI run 47606620793 passed on 6da371a                                                                                                                     | ~~Now~~                                                                                                                                                          | ~~High~~     | ~~S~~  | ~~Process~~       |
| ~~     | 11                                                                                                                                                                                                         | Test the `Cause` rule in `AGENTS.md`: a second join on top answers the sibling **→ routed to TODO_LIST Quality gaps section, the "Cause sibling rule test" row** | Now          | Medium | S                 |
| 12     | Assert that `ErrNoRefreshToken` leaves an existing grant file byte identical (the message promises it) **→ routed to TODO_LIST Quality gaps section, the "ErrNoRefreshToken file-unchanged test" row**     | Now                                                                                                                                                              | Medium       | S      | Quality           |
| 13     | Test `LoadClient` on a permission denied file (`ErrCredentialsLoad` with `fs.ErrPermission`) **→ routed to TODO_LIST Quality gaps section, the "LoadClient permission-denied test" row**                   | Now                                                                                                                                                              | Medium       | S      | Quality           |
| 14     | Pin the stale-state message text ("begin a new sign-in") in a test **→ routed to TODO_LIST Quality gaps section, the "Stale-state message test" row**                                                      | Now                                                                                                                                                              | Low          | S      | Quality           |
| 15     | Test the zero-`Client` path through `RunLoopbackSignIn` **→ routed to TODO_LIST Quality gaps section, the "Zero-Client loopback test" row**                                                                | Now                                                                                                                                                              | Low          | S      | Quality           |
| ~~16~~ | ~~README Testing section: `server.FailWith("invalid_client")` stages `ErrClientRejected`~~ done — README Testing now documents server.FailWith invalid_client (this pass)                                  | ~~Now~~                                                                                                                                                          | ~~Low~~      | ~~S~~  | ~~Documentation~~ |
| 17     | Record the six behaviour changes in each consumer's private CHANGELOG (a guardrail) **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump" row**                                              | At bump                                                                                                                                                          | Critical     | S      | Documentation     |
| 18     | Delete the three private cause helpers in favour of `googleoauth.Cause` **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump" row**                                                          | At bump                                                                                                                                                          | High         | M      | Cleanup           |
| 19     | In the loopback consumer that files every leftover failure under "loopback redirect server", match `ErrLoopback` **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump" row**                 | At bump                                                                                                                                                          | High         | S      | Bug               |
| 20     | In the consumer whose token source treats every non-revoked refresh failure as transient, handle `ErrClientRejected` **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump" row**             | At bump                                                                                                                                                          | High         | S      | Bug               |
| 21     | Build all three consumers against the new version before tagging **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump" row**                                                                 | At bump                                                                                                                                                          | High         | M      | Quality           |
| 22     | In the consumer that classifies `LoadClient` failures by file error type, match `ErrCredentialsLoad` **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump" row**                             | At bump                                                                                                                                                          | Medium       | S      | Cleanup           |
| 23     | In the paste flow consumer, confirm an unparseable redirect now reads acceptably under its "missing code" message **→ routed to TODO_LIST Release section, the "Consumer v0.2.0 bump" row**                | At bump                                                                                                                                                          | Medium       | S      | Quality           |
| 24     | Decide whether fix clauses belong in SDK messages, and how long they may get **→ routed to ROADMAP Open questions section, the "Fix-clause length budget" item**                                           | Decide                                                                                                                                                           | Medium       | S      | Decision          |
| 25     | Decide whether errors may keep echoing the redirect address, given the README security note **→ routed to ROADMAP Open questions section, the "Redirect-address echo" item**                               | Decide                                                                                                                                                           | Medium       | M      | Security          |
| 26     | Decide whether a failed loopback cleanup (the record clear in shutdown) may stay silent **→ routed to ROADMAP Open questions section, the "Silent cleanup failure" item**                                  | Decide                                                                                                                                                           | Medium       | M      | Design            |
| ~~27~~ | ~~Decide the ROADMAP consumer-name disclosure (question 3)~~ done — ROADMAP no longer names a consumer (this pass)                                                                                         | ~~Decide~~                                                                                                                                                       | ~~Medium~~   | ~~S~~  | ~~Decision~~      |
| 28     | Decide whether `Store` write methods should carry `ErrStoreWrite` themselves **→ routed to ROADMAP Open questions section, the "Store sentinel ownership" item**                                           | Decide                                                                                                                                                           | Low          | M      | Design            |
| 29     | Decide whether a failed persist should be observable without a hook **→ routed to ROADMAP Open questions section, the "Persist observability" item**                                                       | Decide                                                                                                                                                           | Low          | M      | Design            |
| 30     | Decide on a `ClientRejected(err) bool` helper for symmetry with `GrantRevoked` **→ routed to ROADMAP Open questions section, the "ClientRejected helper" item**                                            | Decide                                                                                                                                                           | Low          | S      | Design            |
| 31     | Classify exchange failures by Google's code (`invalid_grant`, `redirect_uri_mismatch`, `invalid_client`) if a consumer asks **→ routed to ROADMAP Ideas section, the "Exchange-code classification" item** | When demanded                                                                                                                                                    | Low          | M      | Feature           |
| 32     | Add a guard test for "files at most 300 lines" **→ routed to TODO_LIST Quality gaps section, the "300-line guard test" row**                                                                               | Tooling                                                                                                                                                          | Medium       | S      | Quality           |
| 33     | Split the four test files that sit at 297 to 300 lines **→ routed to TODO_LIST Quality gaps section, the "Split test files at the ceiling" row**                                                           | Tooling                                                                                                                                                          | Medium       | M      | Cleanup           |
| 34     | Add a lockstep test for the README sentinel table against the exported `Err*` names **→ routed to TODO_LIST Quality gaps section, the "README sentinel lockstep test" row**                                | Tooling                                                                                                                                                          | Medium       | S      | Quality           |
| 35     | Add the strict `erraudit` command to `ci.yml`, or stop calling it a gate **→ routed to TODO_LIST Quality gaps section, the "Strict audit in CI" row**                                                      | Tooling                                                                                                                                                          | Medium       | S      | CI                |
| ~~36~~ | ~~Add the strict audit to the release checklist in `AGENTS.md`~~ done — AGENTS.md release checklist now names the strict audit (this pass)                                                                 | ~~Tooling~~                                                                                                                                                      | ~~Low~~      | ~~S~~  | ~~Documentation~~ |
| ~~37~~ | ~~Record in `AGENTS.md` that the house error library is deliberately not used here~~ done at `6da371a`                                                                                                     | ~~Tooling~~                                                                                                                                                      | ~~Medium~~   | ~~S~~  | ~~Documentation~~ |
| 38     | erraudit upstream: stop asserting "project enforces samber/oops" unless configured **→ routed to TODO_LIST Quality gaps section, the "erraudit upstream opt-in" row**                                      | Tooling                                                                                                                                                          | Medium       | M      | Tooling           |
| 39     | Add a contract test that every exported `Err*` is a plain `errors.New` value with the `googleoauth:` prefix **→ routed to TODO_LIST Quality gaps section, the "Sentinel contract test" row**               | Tooling                                                                                                                                                          | Low          | S      | Quality           |
| 40     | Add a runnable godoc example for `Cause` **→ routed to TODO_LIST Quality gaps section, the "Cause Example" row**                                                                                           | Tooling                                                                                                                                                          | Low          | S      | Documentation     |
| ~~41~~ | ~~Cut the release per the checklist (quiet window, CHANGELOG section, annotated tag, owner pushes)~~ done — v0.2.0 tagged at `1fca796` (2026-12-14)                                                        | ~~Release~~                                                                                                                                                      | ~~Critical~~ | ~~M~~  | ~~Release~~       |
| ~~42~~ | ~~Verify the module proxy serves the new tag and record it in the CHANGELOG~~ done — the proxy serves v0.2.0; clean-directory `go get` + `go mod verify` passed and pkg.go.dev renders it                  | ~~Release~~                                                                                                                                                      | ~~High~~     | ~~S~~  | ~~Release~~       |
| ~~43~~ | ~~Reconcile `TODO_LIST.md` T7 and T8 (adoption marked TODO while three local projects already require the module)~~ done — TODO_LIST adoption rows closed: every consumer pins v0.1.0 (this pass)          | ~~Fuel~~                                                                                                                                                         | ~~Medium~~   | ~~S~~  | ~~Documentation~~ |
| ~~44~~ | ~~Harvest this list into `TODO_LIST.md` and `ROADMAP.md`~~ done — this list harvested into TODO_LIST and ROADMAP (this pass)                                                                               | ~~Fuel~~                                                                                                                                                         | ~~Medium~~   | ~~M~~  | ~~Documentation~~ |
| 45     | Revocation hook on the grant (`ROADMAP.md`)                                                                                                                                                                | Fuel                                                                                                                                                             | Medium       | M      | Feature           |
| 46     | Decide the context-free file helpers before the next minor (`ROADMAP.md`)                                                                                                                                  | Fuel                                                                                                                                                             | Medium       | S      | Decision          |
| 47     | Constructor from parts for env-held credentials (`ROADMAP.md`)                                                                                                                                             | Fuel                                                                                                                                                             | Low          | M      | Feature           |
| 48     | Vault backed Store in the credentials store module (`ROADMAP.md`)                                                                                                                                          | Fuel                                                                                                                                                             | Low          | L      | Feature           |
| 49     | Sign-in pages as an opt-in sub-module (`ROADMAP.md`)                                                                                                                                                       | Fuel                                                                                                                                                             | Low          | L      | Feature           |
| 50     | Documentation website (`ROADMAP.md`)                                                                                                                                                                       | Fuel                                                                                                                                                             | Low          | L      | Documentation     |

The six behaviour changes item 17 refers to:

1. `LoadClient` read and decode failures carry `ErrCredentialsLoad`.
2. An unparseable redirect carries `ErrRedirectNoCode`.
3. `RunLoopbackSignIn` bind, print, server and context failures carry `ErrLoopback`.
4. A refresh answered `invalid_client` or `unauthorized_client` carries `ErrClientRejected`.
5. A zero `Client` is told apart from a bad credentials file.
6. ~~Message texts gained fix clauses.~~ done at `6da371a`

## g) Questions I can not answer myself

1. ~~**Names.** Keep all four (`Cause`, `ErrCredentialsLoad`, `ErrLoopback`,~~
   ~~`ErrClientRejected`), or rename or drop any before a tag freezes them?~~
   ~~What I tried: naming by the package's existing style (`ErrStoreWrite`,~~
   ~~`ErrNoGrant`). Taste is not something I can look up. `ErrClientRejected`~~
   ~~is the one no consumer asked for.~~ done — answered: all four names kept
   and frozen at `6da371a`
2. **Release scope.** Is this its own minor release, or does it wait for the
   other v0.2.0 candidates (revocation hook, context-free file helpers)?
   What I tried: the CHANGELOG and ROADMAP name v0.2.0 as the next minor but
   not its scope. **→ routed to ROADMAP Open questions section, the "Release scope" item**
3. ~~**Disclosure.** May this public repo name its private consumers?~~
   ~~`ROADMAP.md` names one; `AGENTS.md` says the public file names none.~~
   ~~What I tried: a search of the public non-Go files found exactly that one~~
   ~~occurrence. Removing it or relaxing the sentence is the owner's call.~~ done — answered: the public docs now name no consumer (this pass)
