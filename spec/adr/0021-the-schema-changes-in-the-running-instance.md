# ADR-0021 — The tables are changed in the running instance, production included

Status: Superseded by ADR-0023

## Context

Locking the schema in production keeps the server and the project's files alike, but a table already served could then
only be changed by a new deployment, which defeats an administration where one creates tables. The user asked for the
change to be possible.

## Decision

The admin changes any table of a running instance, served or not, in production as elsewhere. Each change is written as
the project's next migration in the directory of the instance, then applied by the single writer in one transaction. The
only lock is a directory that cannot be written. SQLite changes no type in place: the table is
then rebuilt within the same transaction.

## Consequences

- The files made in production must come back into the project: until then a deployment of older files does not start, which
  shows the difference instead of hiding it.
- The directory of the migrations is data to keep, in the image as elsewhere.
- Two migrations made apart under one number must be settled by hand.
- A change holds the writer while it lasts, longer when a large table is rebuilt; the reads go on.
- `engine.md` §4.2 carries the rules.
