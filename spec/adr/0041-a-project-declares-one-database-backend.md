# ADR-0041 — A project declares one database backend

Status: Accepted

## Context

PostgreSQL with PostGIS is an optional primary database alongside the SQLite default. A project
uses one backend, so it does not need portable project SQL or paired migration variants. PostGIS
is PostgreSQL's spatial extension and belongs to that backend; an external PostgreSQL/PostGIS data
source is a separate on-demand integration.

## Decision

SQLite remains the default. A project declares exactly one supported backend; an instance refuses
to start if its configured backend does not match. PostgreSQL support includes PostGIS. Project
queries and migrations use the selected backend's native SQL dialect. SQLite and PostgreSQL
databases are not converted into one another. DuckDB remains responsible for files, analyses and
tiles.

## Consequences

- `engine-backends.md` §15 defines PostgreSQL/PostGIS behavior.
- Projects do not promise that their SQL or migration files work on another backend.
- The optional backend does not by itself add offline synchronisation support.
