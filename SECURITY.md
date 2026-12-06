# Security Policy

## Security Practices

- **Dependency minimality**: `golang.org/x/oauth2` and
  `github.com/larsartmann/go-atomic-write` are the only runtime dependencies;
  consumers download nothing else.
- **Automated vulnerability scanning**: CI runs `govulncheck` on every push
  and pull request via the official GitHub action.
- **Pinned supply chain**: GitHub Actions are pinned by commit SHA;
  Dependabot owns dependency updates.
- **Restrictive token handling**: token and sign-in files are written 0600
  into 0700 directories, atomically, and the repository itself contains no
  secrets; CI requires none.

## Supported versions

Security fixes are applied to the latest release on the `master` branch. Older
versions may not receive security updates.

## Reporting a vulnerability

Please report suspected vulnerabilities privately through
[GitHub Security Advisories](https://github.com/LarsArtmann/go-google-oauth/security/advisories/new).
Include the affected version, a concise description, reproduction steps, and
any relevant logs or stack traces. Do not include secrets, tokens, or
sensitive user data.

If a private advisory cannot be created, open a GitHub issue requesting a
security contact without disclosing vulnerability details.

Reports are acknowledged within two business days and triaged within five.
Please allow reasonable time for investigation and coordinated disclosure.

## The sign-in record file

During a sign-in, `FileStore` keeps the record beside the token file at
`<token file>.state`: plaintext JSON with the `state`, PKCE `verifier`, and
redirect URI, written atomically with mode 0600 into a directory created
with mode 0700. The verifier is a secret for the sign-in's lifetime: a
reader can complete the callback with an intercepted code. The record is
single use, deleted once the state matches at completion; no expiry
applies. Callers must keep the token directory private to the service
user, mode 0700, on a filesystem that honours permissions.
