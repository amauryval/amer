# ADR-0002 — One executable serving the embedded front, the API on loopback

Status: Superseded by ADR-0015

## Context

An installation should be one file and one data directory, deployed as one container behind a reverse
proxy that terminates TLS and carries the browsing-context headers.

## Decision

`cmd/amer` serves the frontend built into `web/dist`, embedded with `go:embed`, on its public port and reverse-proxies
`/api/` to the API bound to `127.0.0.1`, never public. `cmd/amer-api` is the API alone, used in
development. All data lives in the work directory.

## Consequences

- Nothing is written outside the work directory; only `-backup-dir` may move the archives.
- The Content-Security-Policy lives in the `Caddyfile`, tuned without rebuilding.
- The container listens on every interface; the binaries default `-host` to `127.0.0.1`.
