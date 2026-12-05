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
- **`Cause` accessor on the dead-grant error.** The dead-grant error keeps its
  `*oauth2.RetrieveError` cause behind a two-`%w` wrap: `errors.As` reaches
  it, but plain `errors.Unwrap` answers nil. Consumers that classify refresh
  failures want an exported `Cause()`; add it when one demands it.
- **Context-free file helpers.** pim-sync kept its own `LoadToken` and
  `SaveToken` because the SDK's file API is a `Store` whose five methods all
  take a context. Before v0.2.0 decide whether a context-free pair belongs
  here or stays in the consumer.
- **Sign-in pages as an opt-in sub-module.** HTML for a sign-in page or a
  dead-grant page never enters the core package; if two consumers want the
  same page, it ships as a separate sub-module that only its users import. Not
  planned until a consumer asks.

## Deliberate non-goals

- One consumer CLI keeps its paste-based sign-in flow; it moves to
  `RunLoopbackSignIn` only if the owner asks for loopback there.
- UI in the core: `googleoauth` stays a library of clients, files and errors.
  Pages, components and templates belong to the applications or to an opt-in
  sub-module.
- Event-sourcing coupling: this module imports no event-sourcing toolkit and
  emits no domain events. A revoked grant is an error the consumer observes;
  recording it as a fact is the consumer's job.
