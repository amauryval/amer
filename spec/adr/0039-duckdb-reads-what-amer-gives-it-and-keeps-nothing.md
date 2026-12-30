# ADR-0039 — DuckDB is part of Amer, reads what Amer gives it and keeps nothing

Status: Accepted. Supersedes ADR-0038.

## Context

The map must show whole tables, at every zoom, which takes vector tiles and a conversion of projection the engine does not make (ADR-0037). ADR-0038 had
DuckDB work on a copy of the records, kept up to date after the writes, in a module compiled in only when asked for. The user wants DuckDB there by default, the
tiles in step 6, data that does not take room twice, and nothing to keep in a second place.

Both ways were measured once, on a million invented objects (arm64, 4 cores, files in memory), a tile being thinned to one object per pixel:

| Tile of                 | Read from SQLite, given to DuckDB in memory | Copy kept by DuckDB |
| ----------------------- | ------------------------------------------- | ------------------- |
| 7 objects               | 4 ms                                        | 12 to 30 ms         |
| about 500 objects       | 6 to 10 ms                                  | 13 to 34 ms         |
| about 33 000 objects    | 0.1 to 0.3 s                                | 0.03 to 0.13 s      |
| about 845 000 objects   | 2.1 to 2.8 s                                | 0.2 to 0.25 s       |
| Room taken besides      | none                                        | 23 to 243 MB        |

DuckDB can also open the file of SQLite itself: it then reads the whole table for each tile, and two SQLite libraries in one process can corrupt the file they share.

## Decision

SQLite keeps the data and takes every write. DuckDB is a component of the core, in every build. For each question Amer reads the records in SQLite, by their index
and under the rights of who asks, and gives them to DuckDB in memory, which answers and forgets them. DuckDB never opens the file of SQLite, keeps no data, and nothing
is written back from it. Only finished tiles are kept, in a cache of bounded size that can be thrown away.

## Consequences

- An answer is made from the records as they are, with the same filters and rights as a list; there is no copy to follow, repair or archive.
- A tile of a whole country over a million objects takes seconds the first time: hence the cache, and tiles late by a moment on a write.
- Every build needs cgo and a C compiler, that of the projects importing Amer included. SQLite stays in pure Go (ADR-0016).
- The binary grows, and the spatial extension of DuckDB is a file downloaded once, or put in place by hand on a server without the Internet.
- `engine-geometry.md` §14.6 and `modules.md` §M2 carry it.
