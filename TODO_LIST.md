# Todo List

The build plan for `go-google-oauth`. Milestone numbers (M3 to M8) refer to
the implementation brief's milestones. Open items are TODO; completed items
are DONE and move to `CHANGELOG.md` at release time.

## Open work

| ID | Task                                                                                                                                              | Status |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------- | ------ |
| T1 | Client identity and redirect rules (M3): `LoadClient`, `CallbackFor`, `IsLoopbackHost`, endpoint resolution                                       | DONE   |
| T2 | Store and sign-in plus googletest (M4): `Store`, `FileStore`, `BeginSignIn`, `MatchesSignIn`, `ParseRedirect`, `CompleteSignIn*`, the fake server | DONE   |
| T3 | Grant (M5): `LoadGrant`, the persisting token source, `TokenSource`, `HTTPClient`, `GrantRevoked`                                                 | DONE   |
| T4 | Loopback receiver (M6): `RunLoopbackSignIn`                                                                                                       | DONE   |
| T5 | Freeze test and README (M7)                                                                                                                       | DONE   |
| T6 | Gates and release v0.1.0 (M8)                                                                                                                     | TODO   |
| T7 | Adoption in the first in-house service                                                                                                            | TODO   |
| T8 | Adoption in the other two in-house services                                                                                                       | TODO   |
