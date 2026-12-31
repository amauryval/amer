# ADR-0040 — PostgreSQL/PostGIS is an alternative backend; DuckDB remains

Status: Superseded by ADR-0041

## Context

SQLite and DuckDB are a compact default: SQLite stores Amer's records, while DuckDB reads data files
and performs analyses and tile generation. Some deployments need a PostgreSQL store with concurrent
transactions and native spatial indexing. PostgreSQL service operation belongs to the deployment
owner, but Amer must preserve its logical API and keep DuckDB's existing work.

## Decision

SQLite with DuckDB remains the default. PostgreSQL with PostGIS is an optional primary database
backend. DuckDB remains responsible for files, analyses and tiles. PostgreSQL writes may run
concurrently; they preserve transaction atomicity and supplied `_version` preconditions, not a
global request-arrival order.

Changing the configured backend does not convert an existing database. Read SQL exposed to projects
uses a validated portable subset; migrations provide backend-specific variants. Amer's PostgreSQL
archives use `pg_dump` and `pg_restore` and restore only to the same backend.

## Consequences

- `engine-backends.md` §15 defines the shared behavior and backend-specific contracts.
- The PostgreSQL service, PostGIS installation and PostgreSQL utilities are provided by the owner.
- Projects that use migrations must provide a variant for every backend they support. No automatic
  conversion between SQLite and PostgreSQL is promised.
