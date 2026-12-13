# Roadmap

Long-term direction and raw ideas. Bounded work lives in `TODO_LIST.md`;
nothing here is a commitment until it is scoped and a consumer demands it.

## Ideas

- **Documentation website.** Built with the website-launch skill once the API
  has shipped and settled at v0.1.0.
- **Constructor from parts for env-held credentials.** `LoadClient` reads a
  credentials file; deployments that hold `client_id` and `client_secret` in
  environment variables would need a parts-based constructor instead. Add it
  only when a consumer actually needs it.
- **Vault-backed Store in go-credentials-store.** A `Store` implementation
  backed by a secret vault instead of files; demand-gated, and it would live
  in `go-credentials-store`, not in this module.
- **Revocation hook on the grant.** `Grant.OnRevoked func(error)`, called when
  a refresh is classified as a dead grant, so a consumer can record the fact
  at its own boundary (an audit row, a domain event, a health signal). A
  candidate for v0.2.0; add it when the first consumer needs more than polling
  `GrantRevoked` on the error.
- **Context-free file helpers.** One consumer kept its own `LoadToken` and
  `SaveToken` because the SDK's file API is a `Store` whose five methods all
  take a context. Before v0.2.0 decide whether a context-free pair belongs
  here or stays in the consumer.
- **Exchange-code classification.** Classify an exchange failure by Google's
  code (`invalid_grant`, `redirect_uri_mismatch`, `invalid_client`) instead of
  one `ErrExchange`; add it only when a consumer asks.
- **Sign-in pages as an opt-in sub-module.** HTML for a sign-in page or a
  dead-grant page never enters the core package; if two consumers want the
  same page, it ships as a separate sub-module that only its users import. Not
  planned until a consumer asks.

## Open questions

Owner decisions, not commitments. Each names a question the code cannot
answer by itself.

- **Release scope.** Is the sentinel rework its own minor release, or does it
  wait for the other v0.2.0 candidates (revocation hook, context-free file
  helpers)?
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
