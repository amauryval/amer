# ADR-0038 — DuckDB works on a copy of what SQLite keeps

Status: Superseded by ADR-0039

## Context

Tables of millions of geometries are to be shown as vector tiles, which takes a conversion of projection the engine does not make (ADR-0037),
and heavy analyses are to come. SpatiaLite would do part of it inside SQLite, at the price of another driver, of cgo and of its C libraries for every
project (ADR-0016). DuckDB makes tiles, converts and aggregates, and darow, the owner's server, already does so. It needs cgo as well, and
two SQLite libraries in one process can corrupt the file they share.

## Decision

SQLite keeps the data and takes every write; the records, their filters and the reading by rectangle are served from it alone. DuckDB does the heavy
work, tiles, conversions and analyses, on a copy that Amer keeps up to date after the writes. It never opens the file of SQLite and nothing is written
back from it. Amer applies the rights before anything made by DuckDB is served. DuckDB is a module, compiled in only when asked for.

## Consequences

- The ordinary build stays pure Go, without tiles nor analyses.
- The copy may be lost or thrown away: it is made again from SQLite, and no archive holds it.
- A tile may be late by a moment on a write; the records read from SQLite are not, and it is they that are edited.
- The geometries take room twice.
- `modules.md` §M2 and §M3 carry it; step 7 builds it.
