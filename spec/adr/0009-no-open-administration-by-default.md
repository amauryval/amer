# ADR-0009 — Without sign-in, the application starts on a loopback host only

Status: Accepted

## Context

The sign-in is optional and off by default: without it every route is open. The image listens on
every interface, so a deployment that lost its `AUTH_*` variables would run open to anyone.

## Decision

Without sign-in, both binaries refuse to start on a host that is not loopback. The flag `-open-admin`
(`OPEN_ADMIN`) accepts the open administration by its name, and is logged as a warning. The rule
lives in `cmd/internal/boot`.

## Consequences

- A deployment whose sign-in variables are missing stops at the start instead of running open.
- Trying the image on one's own machine takes `OPEN_ADMIN=true`, the port published on `127.0.0.1`.
