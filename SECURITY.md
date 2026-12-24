# Security policy

## Reporting a vulnerability

Please **don't** report security issues in public issues or pull requests.
Report them privately through GitHub instead:
[Report a vulnerability](https://github.com/karoloslykos/huesdk/security/advisories/new).

Please include what's affected (library, huectl or huetui), the version or
commit, and steps to reproduce. You'll get a reply within a week, and a fix
or a plan once the report is confirmed.

## Supported versions

huesdk is pre-1.0. Security fixes go into the latest release only.

## Scope notes

- **TLS to the bridge:** by default the client skips certificate verification
  for the bridge's local HTTPS endpoint, because Hue bridges present
  certificates that don't validate against their LAN IP. This is a known,
  documented tradeoff, not a vulnerability. You can supply your own verifying
  `*http.Client` with `huesdk.WithHTTPClient`.
- **Saved credentials:** huectl and huetui store the bridge address and
  application key in a config file under your user config directory. Anyone
  who can read that file can control your lights.
- **`huectl --verbose`** prints the application key in request headers. Redact
  it before sharing output.
