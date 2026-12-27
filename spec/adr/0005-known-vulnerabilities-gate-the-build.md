# ADR-0005 — A known vulnerability in what ships gates the build; a new version waits 14 days

Status: Accepted

## Context

An audit mixes what the application ships with the tooling that never leaves
the developer's machine, and the days after a release are the window in which a hijacked package is
published and pulled.

## Decision

- **What ships gates.** `mise run audit-deps` fails on a vulnerability the binary reaches
  (`govulncheck`). A frontend, once chosen, joins the gate with what it ships. It runs in `build-prod` and
  in CI.
- **The tooling is cleared, not gated**, by an upgrade.
- **Never downgrade** a package to clear an advisory.
- **A version is at least 14 days old** when it is adopted, unless the vulnerability it fixes is
  exploited in the wild.
- **The Go toolchain is pinned to its patch**, in `mise.toml` and the `Dockerfile`.

## Consequences

- A shipped vulnerability cannot reach a release unnoticed; a tooling one cannot block one.
- The `dependencies` skill gives the procedure.
