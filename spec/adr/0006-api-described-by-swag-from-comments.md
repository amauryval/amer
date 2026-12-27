# ADR-0006 — The API is described by swag from the handlers' comments, and the description never lags

Status: Accepted

## Context

An API description written apart from the code drifts from the first route changed without it.

## Decision

`swag` writes `docs/swagger.json` from the comments of the handlers, one declared function per
operation; a route without a handler of its own has its block in a `routes_doc.go` under the tag
`apidoc`, read and never compiled. The platform describes its own routes the same way. The binary
embeds the file and serves it to the administrator.

## Consequences

- A stale description, a served route without a block or an operation without its access fails
  `mise run test-go`.
- The `app-docs` skill gives the comments' grammar.
