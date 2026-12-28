# Roadmap

Long-term direction and raw ideas. Bounded work lives in `TODO_LIST.md`;
nothing here is a commitment until it is scoped and a consumer demands it.

## Ideas

- **Documentation website.** Built with the website-launch skill once the API
  settles at v1.0.0.
- **Constructor from parts for env-held credentials.** `LoadClient` reads a
  credentials file; deployments that hold `client_id` and `client_secret` in
  environment variables would need a parts-based constructor instead. Add it
  only when a consumer actually needs it.
- **Vault-backed Store in go-credentials-store.** A `Store` implementation
  backed by a secret vault instead of files; demand-gated, and it would live
  in `go-credentials-store`, not in this module.
- **Revocation hook on the grant.** `Grant.OnRevoked func(error)`, called when
  a refresh is classified as a dead grant, so a consumer can record the fact
  at its own boundary (an audit row, a domain event, a health signal). Add it
  when the first consumer needs more than polling `GrantRevoked` on the error.
- **Exchange-code classification.** Classify an exchange failure by Google's
  code (`invalid_grant`, `redirect_uri_mismatch`, `invalid_client`) instead of
  one `ErrExchange`; add it only when a consumer asks.
- **Sign-in pages as an opt-in sub-module.** HTML for a sign-in page or a
  dead-grant page never enters the core package; if two consumers want the
  same page, it ships as a separate sub-module that only its users import. Not
  planned until a consumer asks.
- **Status report index.** ~~A `docs/status/README.md` convention (the
  pim-sync pattern) once the corpus outgrows a handful of reports; two live
  reports do not need one yet.~~ Shipped 2026-12-28 (eleven live reports
  wanted it): `docs/status/README.md` lists the corpus newest first with
  exactly one "Latest snapshot" row.
- **Loopback UX doctrine note.** An ADR-sized note recording the loopback
  UX decisions if the non-goal prose ever needs hardening into doctrine.
- **`FileErrorKind` String() (demand-gated).** The kind prints as an int
  today; a `String()` method is an API addition — add it when a consumer
  renders the kind.
- **Stray-paste hint constant (demand-gated).** Export the paste flow's
  stray-paste hint wording so a consumer's own retry loop can reuse it; add
  it on the first ask.

## Decided

- **Context-free file helpers (2026-12-26).** Shipped in v0.3.0:
  `LoadGrantFile`/`SaveGrantFile` delegate to a `FileStore` without a
  context, classified by the typed `FileError`; the consumers dropped their
  own `LoadToken`/`SaveToken` copies.
- **Paste flow (2026-12-26).** `RunPasteSignIn` ships beside the loopback
  flow on one `SignIn` shape: the reader seam is `func() (string, error)`, a
  stray paste asks again, a refusal surfaces as `ErrConsentRefused`, and the
  sign-in record survives every non-completing exit.
- **Post-tag version.** The commits after `v0.2.0` shipped as **v0.3.0**
  (2026-12-26): file helpers, `FileError`, paste flow, refused-client cause
  threading. The open question is retired.

- **Release scope (2026-12-14).** v0.2.0 ships the sentinel rework and the
  loopback UX polish alone; the revocation hook and the context-free file
  helpers wait for v0.3.0.

## Open questions

Owner decisions, not commitments. Each names a question the code cannot
answer by itself.

- **Fix-clause length budget.** Operator-facing messages name their fix after
  the cause; one clause is about 110 characters and the budget is undecided.
- **Redirect-address echo.** `ErrRedirectNoCode` and `ErrRedirectNoState`
  echo the address, while the README security note says never to log one. A
  code alone is worthless under PKCE; decide whether the echo stays.
- **Silent cleanup failure.** A failed record clear during loopback shutdown
  stays silent; decide whether it may.
- **Store sentinel ownership.** Decide whether `Store` write methods carry
  `ErrStoreWrite` themselves or leave the wrapping to the flow.
- **Persist observability.** Decide whether a failed persist must be
  observable without the `OnPersistFailure` hook.
- **ClientRejected helper.** Decide whether a `ClientRejected(err) bool`
  belongs beside `GrantRevoked`.
- **Waiting-line order.** The loopback flow prints the URL, then the waiting
  address; on a wrapped terminal the address is easy to miss. Print the address
  first?
- **Success-line ownership.** After a granted loopback sign-in the SDK returns
  silently and the consumer prints the next line; decide whether the SDK owns a
  terminal success line instead.
- **Page language.** The courtesy pages are fixed `en`; decide whether `lang`
  negotiation is wanted or plain English is the doctrine.
- **Fake-server benchmark.** The `googletest` fake server stays unmeasured on
  purpose; decide whether a benchmark belongs there before a consumer asks for
  numbers.
- **Release prerelease flag.** The v0.2.0 GitHub release carries
  `isPrerelease: false` although the v0.x rule and the `--prerelease` flag say
  prerelease; decide whether to flip it (`gh release edit`) or bless the policy
  change.
- **Mismatch status semantics.** The no-sign-in page keeps `403` (honest HTTP
  semantics) with an explanation body; decide whether `200` is the better
  answer for naive monitors.

## Deliberate non-goals

- One consumer CLI keeps its paste-based sign-in flow; it moves to
  `RunLoopbackSignIn` only if the owner asks for loopback there.
- UI beyond the courtesy pages: `googleoauth` stays a library of clients,
  files and errors. The one page surface it owns is the fixed, script-free
  courtesy document the loopback receiver answers the browser with (granted,
  declined, no sign-in waiting); components, templates and any further page
  belong to the applications or to an opt-in sub-module.
- Event-sourcing coupling: this module imports no event-sourcing toolkit and
  emits no domain events. A revoked grant is an error the consumer observes;
  recording it as a fact is the consumer's job.
- Consumer-consolidation extras (checked against the three consumers for the
  2026-12-26 plan, rejected there by design): error-family and advice mapping
  inside the SDK (the SDK names the fix in the message and delegates the
  advice), `ClientSecret` aliases and sentinel re-exports (a cmd never
  imports this SDK), a `classifyingTokenSource` wrapper, scope constants, and
  `LoginHint` wiring. Re-propose one only with a new consumer demand signal.
