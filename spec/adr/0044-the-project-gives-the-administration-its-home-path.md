# ADR-0044 — The project gives the administration its home path

Status: Accepted

## Context

The project owns its home address. The prefix used to mount Amer describes where its own routes are served.

## Decision

The project may declare its home at startup as a path from the shared origin, such as `/` or `/app/`.
The account menu links to this path as given. Amer rejects an invalid path at startup.

## Consequences

- The project links to the administration as described in ADR-0043.
- An instance without a declared project home omits the account menu link.
