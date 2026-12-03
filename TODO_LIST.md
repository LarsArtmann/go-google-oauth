# Todo List

The build plan for `go-google-oauth`. Milestone numbers (M3 to M8) refer to
the implementation brief's milestones. Everything below is open; completed
items move to `CHANGELOG.md` at release time.

## Open work

| ID | Task                                                                                                                                              | Status |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| T1 | Client identity and redirect rules (M3): `LoadClient`, `CallbackFor`, `IsLoopbackHost`, endpoint resolution                                       | TODO   |
| T2 | Store and sign-in plus googletest (M4): `Store`, `FileStore`, `BeginSignIn`, `MatchesSignIn`, `ParseRedirect`, `CompleteSignIn*`, the fake server | TODO   |
| T3 | Grant (M5): `LoadGrant`, the persisting token source, `TokenSource`, `HTTPClient`, `GrantRevoked`                                                 | TODO   |
| T4 | Loopback receiver (M6): `RunLoopbackSignIn`                                                                                                       | TODO   |
| T5 | Freeze test and README (M7)                                                                                                                       | TODO   |
| T6 | Gates and release v0.1.0 (M8)                                                                                                                     | TODO   |
| T7 | Adoption in InboxClean                                                                                                                            | TODO   |
| T8 | Adoption in pim-sync and crm                                                                                                                      | TODO   |
