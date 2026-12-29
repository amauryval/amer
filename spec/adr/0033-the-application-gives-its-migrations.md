# ADR-0033 — The application gives its migrations

Status: Accepted. Supersedes ADR-0023 for a project that gives migrations.

## Context

Amer lives inside another application (ADR-0014). When that application is updated, its tables must change with it, with
their values, on an instance nobody clicks in. ADR-0023 kept the tables in the database alone: each change had to be made
again by hand on every instance, or carried by a backup, which loses the data written since. Editing the tables online
is nevertheless handy, and the user keeps it.

## Decision

The application hands its migrations to Amer, SQL files kept in its repository, applied at the start by the mechanism of the
components' files. Nobody writes them for an ordinary change: a change made in the administration is written as the
file that makes it again. One made online is kept in the database with its text, to be brought back into the repository;
an update that lacks it stops before touching anything. A project that gives no migration works as before.

There is no way back written in a file: an archive is made before.

## Consequences

- The structure is reviewed and deployed with the code, and two instances of an application have the same.
- A change made online and never brought back blocks the next update, on purpose.
- A name holds the time and not a number, so that two instances do not take the same one.
- `engine-migrations.md` carries the rules.
