# Contributing

Thanks for your interest in contributing to `go-google-oauth`!

## Prerequisites

- **Go 1.27** or later (`go.mod` pins the toolchain version)
- **[golangci-lint](https://golangci-lint.run/)** v2.x (config is committed at
  [`.golangci.yml`](.golangci.yml))
- **[dprint](https://dprint.dev)** for Markdown, JSON, and YAML formatting
  (config is committed at [`dprint.json`](dprint.json))
- **erraudit** for the strict error-handling audit (the command is in
  [Development commands](#development-commands); CI does not run it yet)

There is no `justfile` or `Makefile`: `go`, `golangci-lint`, `dprint` and
`erraudit` are the only tools required.

## Development commands

```bash
go test ./... -race        # tests (always with -race; CI also runs govulncheck)
golangci-lint run ./...    # lint (uses the committed .golangci.yml)
go vet ./...               # vet
erraudit lint ./... --max --disable stdlib_constructor --disable generic_return  # strict error audit
nix run nixpkgs#dprint -- check   # format gate for docs and config files
```

Plain `erraudit lint --max` fails on this repo by design: `--max` also enables
two checks (`stdlib_constructor`, which assumes `samber/oops`, and
`generic_return`) that contradict the stdlib-only error contract.

### Coverage

Regenerate coverage locally:

```bash
go test ./... -race -coverprofile=coverage.out \
  && go tool cover -func=coverage.out
```

CI enforces a **90% floor** (`.github/workflows/ci.yml`, `coverage` job);
keep new code at or above the floor, and aim for 100% where practical so the
floor stays headroom for hard-to-test edges such as write-failure paths.

## Formatting

Formatting is enforced by the lint gate, not by discipline: a drifted file
fails `golangci-lint run` / CI.

- **Go**: the `.golangci.yml` `formatters` section enables `gci`, `goimports`,
  `gofumpt`, and `golines` (max line length 120). Run `golangci-lint run
  --fix` (or let the editor's golangci integration) to auto-format.
- **Markdown / JSON / YAML**: dprint with the committed `dprint.json` (the
  markdown plugin maintains existing line wrapping; `CHANGELOG.md` is
  excluded). Tabs for Go files, 2 spaces for YAML/JSON (`.editorconfig`).
  dprint is a Rust binary, so it is pinned where it runs in CI (the
  `dprint/check` step in `.github/workflows/ci.yml`):

  ```bash
  nix run nixpkgs#dprint -- check   # gate: fails on drift
  nix run nixpkgs#dprint -- fmt     # fix drift in place
  ```

  dprint's markdown plugin normalizes emphasis to `_underscores_` (not
  `*asterisks*`) and realigns table columns: when hand-edits introduce
  `*emphasis*` or ragged tables, `dprint fmt` rewrites them. That drift in a
  diff you didn't author is dprint at work, not vandalism.

## Lint policy

The committed [`.golangci.yml`](.golangci.yml) enables the standard default
linters plus ~100 extra ones (`gosec`, `mnd`, `exhaustruct_v5`, `errorlint`,
and many more; see the `enable` list). CI pins the same golangci-lint version
the repo develops against (the version pinned in
`.github/workflows/ci.yml`). The following in-source `//nolint:` markers are
**deliberate**; do not "fix" them by removing the marker or restructuring the
code:

- `client.go` (client file decoding): `//nolint:tagliatelle`, because
  Google's `client_secret.json` spells its keys snake_case.
- `client.go` (the production endpoint): `//nolint:gochecknoglobals` and
  `//#nosec G101`, because it is a static endpoint address that mirrors
  `oauth2/google.Endpoint`, not a credential.

`mnd` and `exhaustruct_v5` are excluded from `*_test.go` (see
`.golangci.yml`), where partial struct literals and bare scalars are
legitimate. Partial `oauth2.Config` and `oauth2.Endpoint` literals are fine
in production code too: those types are on `exhaustruct_v5`'s
`ignore-patterns` because unset fields intentionally mean Google defaults.

A `//nolint` directive must always carry a reason and must never suppress
nothing: if a finding disappears for another reason, remove the directive in
the same change.

## Guard tests

Deliberate decisions are enforced by tests, not just documented: the freeze
test pins the exact exported surface of `package googleoauth`, so a new
exported identifier fails CI until the pin is updated in the same change.
When a disposition must change, re-decide it deliberately and update the
guard in the same change, so a guard failure always means the disposition
moved, never that the test is broken.

## Testing conventions

- The [`googletest`](googletest) package provides a fake Google token server
  for tests of the SDK and of its consumers; it never contacts Google.
- Keep tests hermetic: no network, no real Google endpoints.
- Keep delays and timeouts small so the suite stays fast.

## How to contribute

1. Fork the repository and create a feature branch.
2. Make your change with tests.
3. Ensure `go test ./... -race`, `golangci-lint run ./...`, and `go vet ./...`
   all pass (CI runs all three plus the 90% coverage floor).
4. Keep the dependency boundary: `golang.org/x/oauth2/google`, an error
   taxonomy library, and logging or telemetry dependencies do not belong
   here.
5. Submit a pull request.

## Reporting issues

Please use [GitHub Issues](https://github.com/larsartmann/go-google-oauth/issues)
to report bugs or request features.

## CHANGELOG entries

User-visible changes (API, behavior, error messages, guarantees, CI-visible
tooling) get a `[Unreleased]` entry. Pure docs fixes (typos, reformatting)
and internal status/planning files do not. Doc changes that alter documented
behavior or guarantees (README snippets, godoc examples) **do** get an entry.
