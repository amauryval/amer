# ADR-0037 — The engine keeps geometries and projects none

Status: Accepted, amended by ADR-0039 on the build and the tiles

## Context

Applications hold points, lines and polygons in the projection of their data, such as Lambert-93, which decides their precision. Converting
coordinates in the server takes PROJ or DuckDB, both in C, or formulas to maintain. Amer is a generic backend, not a map application:
the user set that limit. A module cannot add a type of field, which concerns the schema, the API and the generated client.

## Decision

A geometry is one more type of field, in the core, without a Go library. It declares its shape and its EPSG code; its coordinates are kept,
served and searched as they came. Only the administration converts, in the browser, to show them with MapLibre: `proj4` does it, and
the editor is the owner's, written over MapLibre.

## Consequences

- The build stays pure Go, and a value read is the value written.
- A web map of a project converts by itself when its data are not in WGS 84: the API does not answer standard GeoJSON then.
- A projection the administration does not know is stored and served, without a map.
- Exact measures, `near` and `within` are not offered.
- The tiles of step 7 need a conversion in the server: DuckDB makes it, outside the core (ADR-0038).
- `engine-geometry.md` §14 and `admin.md` §A5 carry it.
