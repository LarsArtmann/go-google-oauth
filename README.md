# go-google-oauth

Google OAuth for Go CLIs and small services: load a Cloud Console credentials
file, run a sign-in (loopback receiver or pasted redirect), and get a grant
that renews itself and persists every refreshed token back to disk. Package
`googleoauth` is the SDK; package `googletest` is a fake Google token endpoint
for tests. Extracted from InboxClean (ADR-031) so pim-sync and crm share one
grant implementation.

```bash
go get github.com/larsartmann/go-google-oauth
```

Status: pre-release, v0.1.0 in flight; the full README lands with v0.1.0.
