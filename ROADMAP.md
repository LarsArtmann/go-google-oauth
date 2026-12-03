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

## Deliberate non-goals

- The InboxClean CLI keeps its paste-based sign-in flow; it moves to
  `RunLoopbackSignIn` only if the owner asks for loopback there.
