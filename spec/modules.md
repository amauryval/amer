# Modules — Specification

The optional parts of Amer. `engine.md` is the main file and its rules hold here. No module is started
before an instance is online (`ROADMAP.md`, step 4).

## §M0 Rules

A module is switched on by the project; the core runs without any. It uses the core through the root
package (ADR-0014), never another module, and brings its data through the same write path.

## §M1 Geography — step 6

- A geometry field is a point, a line or a polygon, simple or multiple, stored in WGS 84 with its
  bounding box indexed. The server checks the type, the bounds of the coordinates and the closing of
  the rings, and nothing more.
- Editing is the front's work: snapping, borders shared by two records, a polygon crossing itself. The engine stores what
  it is sent, as any write: rights, version, several records at once applying all or none.
- A search by extent uses the index; `near` and `within` are then computed exactly.
- The antimeridian is tested.

## §M2 Analysis and other sources — step 7

SQLite stores everything, geometries included, and stays the only database of the core and of the synchronisation. A file
brought in (GeoJSON, Shapefile, GeoParquet) becomes records of a table. DuckDB only analyses.

| Need                                                                             | Module                                 |
| -------------------------------------------------------------------------------- | -------------------------------------- |
| Heavy analysis: aggregates, joins and statistics over many records               | DuckDB, first, read-only               |
| Data changed continuously, several writing applications, an existing base, topology, routing | PostGIS, when an application needs it |

- DuckDB never opens the engine's SQLite file: two SQLite libraries in one process can corrupt it. A
  task exports the data and DuckDB reads the export.
- The same data is never written in both.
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
