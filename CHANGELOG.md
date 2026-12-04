# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Release verification of v0.1.0 (2026-12-04): the module proxy serves the
  annotated tag (commit `54c2645`), a clean-directory
  `go get github.com/larsartmann/go-google-oauth@v0.1.0` builds a program that
  imports both packages and passes `go mod verify`, CI is green on the tagged
  commit, pkg.go.dev renders both packages, and the GitHub release is published.

### Changed

- `github.com/larsartmann/go-atomic-write` moves from v0.6.2 to v0.7.0
  (Dependabot pull request #1; the file store writes through it, and the
  suite, lint and coverage are green on the bump).

### Fixed

- Nothing yet.

## [0.1.0] - 2026-12-04

### Added

- Client identity and Google's redirect rules: `LoadClient` reads a Cloud
  Console credentials file (an `installed` entry wins over `web`),
  `CallbackFor` resolves the redirect Google may return to (a bare loopback
  origin for Desktop, the exact registered URI for Web), and `IsLoopbackHost`
  classifies loopback hosts.
- Sign-in with PKCE S256 and the on-disk record: `BeginSignIn` persists a
  32-byte state and the verifier, `MatchesSignIn` compares in constant time,
  `ParseRedirect` reads a pasted redirect, `CompleteSignIn` and
  `CompleteSignInWithCode` consume the record and save the grant, and
  `RunLoopbackSignIn` adds the one-shot loopback receiver.
- The grant as a refreshing, persisting token source: `LoadGrant`,
  `Grant.TokenSource` and `Grant.HTTPClient` refresh expired access tokens
  and persist every changed token back through the store, and `GrantRevoked`
  classifies a dead grant (`invalid_grant`).
- The twelve stdlib sentinel errors (`ErrNoCredentials` through
  `ErrRedirectNoState`), matched with `errors.Is`, causes kept.
- `googletest`, the fake Google token endpoint for tests: bound PKCE codes,
  revocation, withheld refresh tokens, exchange and refresh recording.
- The exported-surface freeze test (`api_freeze_test.go`) that pins the
  public API of both packages as a compatibility contract.
- The guide `docs/add-a-google-grant.md`: add a Google grant to a
  repository, step by step, with every code block verified to compile.

[Unreleased]: https://github.com/LarsArtmann/go-google-oauth/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/LarsArtmann/go-google-oauth/releases/tag/v0.1.0
