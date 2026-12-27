# ADR-0011 — Amer is standalone and takes on as much as it can itself

Status: Accepted

## Context

The owner's other applications share a private platform, `go-pkg` and `web-platform`. It is made for a
single-user application whose tables are declared in Go. Amer creates its tables at run time, serves
several accounts and applications, and accepts any OIDC provider: building it on the platform would
mean changing nearly all of the platform's contracts.

## Decision

Amer imports no library of the platform. Its server, configuration, storage, migrations, backups,
sessions, events and administration are its own code. An outside library is taken only for a
specialised job that would be unreasonable to write: the SQLite driver, OIDC, WebSocket. The
platform's code may be read for reference, never imported nor copied wholesale. Its interface
components may be taken in one by one, as ADR-0013 says.

## Consequences

- Bricks the platform already has are written and maintained again here, each at the step that needs it.
- The repository builds without a private repository nor its token.
- A fix made in the platform does not reach Amer, nor the reverse.
