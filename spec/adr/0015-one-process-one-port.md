# ADR-0015 — One process serves the API and the admin on one port

Status: Accepted

## Context

The skeleton had two binaries and an API on loopback behind a relay of its own. An instance is one
project's: a second address and a relay add a failure and a setting, and protect nothing, the API being
public through the relay anyway.

## Decision

`cmd/amer` is the only binary. It serves the API and the embedded admin on one port. All data lives in the
work directory. In development, the front's server sends `/api/` to the same binary.

## Consequences

- Nothing is written outside the work directory.
- The host is `127.0.0.1` by default; the container listens on every interface. TLS and the
  proxy in front belong to each deployment: the repository holds no configuration of them.
- Access is decided by the routes alone, never by the port a request came through.
