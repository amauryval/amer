# Modules — Specification

The optional parts of Amer. `engine.md` is the main file and its rules hold here. No module is started
before an instance is online (`ROADMAP.md`, step 4).

## §M0 Rules

A module is switched on by the project; the core runs without any. It uses the core through the root
package (ADR-0014), never another module, and brings its data through the same write path.

## §M1 Geography

Not a module: a geometry is a type of field of the core (`engine-geometry.md` §14).

## §M2 Analysis and other sources — step 7

SQLite keeps everything, geometries included, takes every write, and stays the only database of the core and of the synchronisation. A file
brought in (GeoJSON, Shapefile, GeoParquet) becomes records of a table. DuckDB does the heavy work on a copy (ADR-0038).

| Need                                                                             | Module                                 |
| -------------------------------------------------------------------------------- | -------------------------------------- |
| Vector tiles and conversions of projection (§M3); aggregates, joins and statistics over many records | DuckDB, first, on its copy |
| Data changed continuously, several writing applications, an existing base, topology, routing | PostGIS, when an application needs it |

- DuckDB never opens the engine's SQLite file: two SQLite libraries in one process can corrupt it. Amer gives it the records of the tables
  that need it, then, after each write committed, those that changed. A write never waits for the copy, and a copy that fails refuses none.
- The copy is made again when it is missing, damaged or behind, after a restore and after a change of the schema of its tables. No archive holds it.
- Nothing is written from DuckDB: a result to keep goes through the write path of the engine.
- PostGIS is an external source served by REST, without offline sync.
- DuckDB needs cgo: it is compiled in only when asked for, so that the core stays free of it.

## §M3 Geographic services — step 7

A layer is a table with a geometry field, nothing more: there is no layer to declare. The services are switched on by table,
beside its API, and serve its public fields, its filter and its roles.

| Order | Service                                      | For                                      |
| ----- | -------------------------------------------- | ---------------------------------------- |
| 1     | vector tiles (MVT) and TileJSON              | web maps, the editor, QGIS               |
| 2     | OGC API Features, read                       | QGIS and other GIS clients               |
| 3     | OGC API Features, write                      | editing from QGIS, if it is really wanted |
| —     | WMS, WMTS raster                             | not planned: a rendering engine's job    |

- **OGC API Features is the current WFS** (published at first as WFS 3.0), always served by this module; WFS 2.0 is not. Its approved parts
  are: 1, core; 2, coordinate systems; 3, filters, written in CQL2. Part 4, writing, is taken up once approved. The parts
  and their versions are checked again when step 7 opens.
- The tiles are made by DuckDB from its copy (§M2), which converts from the projection of the field. Without that module, the binary has no
  tiles. Zoomed in, the administration reads and edits the records themselves (`admin.md` §A5), never a tile.
- The services apply the same rights as the API; a write goes through the rules and the versions.
- The tile cache is keyed by the table, the tile, the version of the data and the access perimeter:
  otherwise a user would receive another's tiles.
- At low zooms, geometries are simplified and their number bounded.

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
