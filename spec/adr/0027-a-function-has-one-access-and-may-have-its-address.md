# ADR-0027 — A function has one access, set in the admin, and may have its own address

Status: Superseded by ADR-0042

## Context

A project building its backend over Amer needs more than functions at `POST /api/rpc/{name}` open to anyone or to the
administrator alone: addresses of its own (a record of its business, a webhook), functions for some of its users, and to
know who calls. Whose a record is belongs to the project, in Go (ADR-0024), which cannot be written without the caller.

The routes could have been a second mechanism beside the functions, their access written in Go; or the project could have
received the HTTP server whole, its own guards included.

## Decision

A route of a project is a function with an address: a method and a path. Every function, with an address or not, has a
name, and its access goes by that name in the schema, beside the rules of the tables: the administrator alone when
nothing is said, then anyone, whoever is signed in, or the roles listed. Amer applies it before the function runs.

An address is outside `/api/`, `/_/` and `/ws`, which are Amer's.

The function, and the hooks around the writes, are told who calls. Amer does not apply the rules of the tables to what Go
code does: the project answers for it.

## Consequences

- One mechanism, one screen and one place where an access is read; nothing is open by oversight, a new route included.
- A role is named where it is given, in the running instance: the binary of a project does not depend on the names chosen
  at the provider. A component may bring a first access in its files.
- A route Amer adds later never collides with one of a project; the price is that a project has none under `/api/`.
- Records reserved to their owner are read by a function, the table staying closed to the users: `roles` opens every
  record of a table.
- `engine.md` §2.1 and §5.5 carry it.
