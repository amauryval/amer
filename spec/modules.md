# Modules — Specification

The optional parts of Amer. `engine.md` is the main file and its rules hold here. No module is started
before an instance is online (`ROADMAP.md`, step 4).

## §M0 Rules

A module is switched on by the project; the core runs without any. It uses the core through the root
package (ADR-0014), never another module, and brings its data through the same write path.

## §M1 Geography

Not a module: a geometry is a type of field of the core (`engine-geometry.md` §14).

## §M2 Analysis and other sources — step 7

SQLite with DuckDB remains the default. An instance may instead select PostgreSQL with PostGIS as
its primary database (`engine-backends.md` §15). The selected database stores the core records and
takes every write. This backend choice does not add offline synchronisation support; that remains a
separate on-demand feature (`sync.md`). DuckDB is no module: it is part of the core from step 6,
where it makes the tiles, reads what Amer gives it and keeps nothing (ADR-0039).

**A data file is read where it is**, by DuckDB, without being copied into the selected database:
Parquet, GeoParquet and CSV (`engine-files.md` §8.7).

- Its rows are given page by page, with filters and a sort, to who may open the file, and to nobody else. They are read only: the file is changed by sending another.
- The administration shows its columns with their types, its rows in a table, and on a map when it holds geometries.
- A file DuckDB cannot read stays an ordinary file, and the administration says why. A file never makes DuckDB open another file nor an address.
- **"Convertir en table"**, right after the reading: `engine-files.md` §8.8.

**DuckDB is open to what a project writes in Go**, its functions and its jobs: the code gives it named sources, the records it chose by a question to the selected database, a data file by its identifier, or several of both, and a question in SQL over these names, with its values apart. It gets rows.

- DuckDB answers and forgets: nothing of it is kept, a write stays in the selected database. It opens the files named and nothing else, no other file nor address, whatever the question says, but for the grids of a projection (LIM-3, `findings.md`).
- The records are read as the project's own code reads them, without the rights of a caller: the function decides what it answers, and to whom.
- An integer keeps every digit, a date and a time their text, a geometry its GeoJSON. Asked for, the functions over geometries of the spatial extension are there (`engine-geometry.md` §14.6), else a question needs no extension.
- It is bounded: a memory of its own, apart from the tiles and the readings of files, two questions at a time, the others waiting; the context of the caller ends it. It never holds a write.
- A question that is wrong, a file that cannot be read or DuckDB missing is an error of Go, told apart, and never stops the instance.
- The API offers no ready-made function over geometries, `near` included, until an application asks for one. The help of the functions says what this is for, `README.md` gives a worked example.

| Need                                                                             | Answer                                 |
| -------------------------------------------------------------------------------- | -------------------------------------- |
| Aggregates, joins and statistics over many records                               | DuckDB, when an application asks for them |
| Data changed continuously, several writing applications, an existing base, topology, routing | PostgreSQL with PostGIS as the selected backend (`engine-backends.md` §15); a separate external PostgreSQL/PostGIS source remains on demand |

## §M3 Geographic services — step 7

A layer is a table with a geometry field, nothing more: there is no layer to declare. The services are switched on by table,
beside its API, and serve its public fields and its filter; the tiles serve its roles too, OGC API Features only what is public.

| Order | Service                                      | For                                      |
| ----- | -------------------------------------------- | ---------------------------------------- |
| 1     | the tiles of step 6 (`engine-geometry.md` §14.6) opened to the readers of the table, and TileJSON | web maps, the editor, QGIS               |
| 2     | OGC API Features, read                       | QGIS and other GIS clients               |
| 3     | OGC API Features, write                      | editing from QGIS: wanted by the user if it can be done, judged once the read part is in place |
| —     | WMS, WMTS raster                             | not planned: a rendering engine's job    |

- **OGC API Features is the current WFS** (published at first as WFS 3.0), always served by this module; WFS 2.0 is not. Its approved parts
  are: 1, core; 2, coordinate systems; 3, filters, written in CQL2. Part 4, writing, is taken up once approved. The parts
  and their versions are checked again when step 7 opens.
- The services apply the same rights as the API; a write goes through the rules and the versions.
- A tile kept is given only to who has the same rights and asked the same filters: otherwise a user would receive another's tiles.

## §M4 MCP server — on demand

An MCP client reads an application's data and, if allowed, changes them. The engine embeds no model.

| Tool                                              | Does                                                 |
| ------------------------------------------------- | ---------------------------------------------------- |
| `list_tables`, `describe_table`                   | the tables exposed, their columns and types          |
| `query_records`, `get_record`                     | reads with structured filters, sort and pagination   |
| `search_near`, `search_within`                    | spatial search, when the geography module is on      |
| `create_record`, `update_record`, `delete_record` | writes, only on the tables listed for writing        |
| `call_function`                                   | the functions listed                                 |

- Over HTTP on `/mcp`, and over standard input and output locally.
- The rules apply as in REST.
- Never exposed: free SQL and system tables.
- Writes are recorded in `_audit`.
- **Stored text is not trusted**: what a third party typed may hold instructions aimed at the
  assistant. Hence read-only by default, narrow rights and bounded answers.

## §M5 CRDT — on demand

A relay of text updates written by several people at once, stored append-only. Built only when an
application asks for it.
