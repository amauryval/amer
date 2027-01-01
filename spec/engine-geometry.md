# Engine: the geometries — Specification

A part of `engine.md`, whose rules hold here. The map that shows and changes them is `admin.md` §A5.

## §14 Geometries — step 6

The forms are those of RFC 7946, but for one thing it leaves to an arrangement between the parties: the projection, which the field declares.

### §14.1 The field

A field of type `geometry` holds a geometry as GeoJSON defines it (RFC 7946), whose names are kept (ADR-0037). Its rules say two things more, both required:

| Key     | Says                                                                                          |
| ------- | --------------------------------------------------------------------------------------------- |
| `shape` | `point`, `linestring` or `polygon`, each taking the simple type and the multiple one (`Point` and `MultiPoint`), or `geometrycollection` |
| `srid`  | the EPSG code of its coordinates, a whole number from 1 to 999 999, such as 4326 or 2154       |

- **The engine converts nothing.** The coordinates are kept, served and searched in the projection of the field, and the code is
  only told to who reads the schema. The engine does not check that it exists, nor that the coordinates fit it.
- A table may have several of them. A geometry may be required; it is neither unique, nor given a default, nor named in an
  index. One added to a table in place is therefore not required at first, as a relation is not.
- **A value** is a GeoJSON geometry, `{"type": "Point", "coordinates": [2.35, 48.85]}`, x before y (longitude before latitude)
  whatever order the authority of the projection gives. The numbers are served as they were received, never rounded.
- **An altitude** may be the third number of a position. It is kept and served; the reading by rectangle does not look at it. The last position of a ring repeats
  the first whole, altitude included.
- **A collection** is `{"type": "GeometryCollection", "geometries": [ … ]}`, of any of the six other types, mixed or not. It may be empty, as the RFC lets it.
  One inside another, which the RFC advises against, is refused.
- **Refused**: a type that is not of the `shape` (`shape`, with the one asked for), and as `type` a collection in a collection, a key other than `type` and `coordinates`, or `geometries` for a collection, a position
  that is not two or three finite numbers, a line under two positions, a ring under four or not closed, a multiple form without any part. Nothing else
  is checked: a polygon crossing itself, or whose rings turn the other way than the RFC asks, is stored as it came.

### §14.2 Changing the field

- **Another `shape`** is a constraint the records in place may break, counted as any other.
- **Another `srid`** corrects a wrong declaration: the coordinates stay as they are.
- A structured value becomes a geometry when it is one of the `shape`, and is lost otherwise; a geometry becomes a structured value whole. No
  other type converts to it or from it.
- A version of the API freezes the `shape` and the `srid` with the type (`engine-versions.md` §13.3).

### §14.3 Reading by rectangle

`filter[area][bbox]=xmin,ymin,xmax,ymax` keeps the records whose geometry has a bounding box touching the rectangle, edges included, in the
projection of the field. It joins the other filters, the sort and the pages.

- An empty field and an empty collection touch nothing; the bounding box of another collection holds all its geometries. Four finite numbers, each minimum at most its maximum, are asked for: a rectangle across the
  antimeridian is asked in two requests.
- One rectangle by field: a second is refused (`duplicate`), each costing a reading of the index. Another text is refused (`type`, `bbox`). OpenAPI describes it as four numbers separated by commas, and the generated client takes them as such.
- The index keeps the boxes in single precision, rounded outwards: no record touching the rectangle is ever missed, and one lying a metre or
  two outside, at the scale of the earth, may be given with them.
- The index calls a function of Amer: another SQLite tool still reads a table with a geometry, but no longer writes it.
- With it, a page holds 2 000 records at most instead of 200, so that a map is filled in one request.
- It goes by an index of the bounding boxes, one by geometry field, kept with the records by the same transaction, whatever writes them: the API, a
  migration, a deletion in cascade. A change of the schema rebuilds only the index whose table or field it rebuilds. On a million
  records, a benchmark measures a rectangle holding 2 000, one holding them all, and what the index costs a write.
- A geometry takes `null` besides, no other operator, and is not sorted on.

### §14.4 The contract

OpenAPI describes the value by the types its `shape` takes and gives the `srid`; the generated client gives it the GeoJSON types of its `shape`, written in the
file, which still depends on nothing.

### §14.5 Reading as WKT

`geometry=wkt`, on the list of a table and on one record, gives every geometry of the answer, those of the included records too, as a text,
`POINT (2.35 48.85)`, instead of GeoJSON, as the OGC writes it (Simple Features): `MULTIPOINT ((1 2), (3 4))`, `GEOMETRYCOLLECTION EMPTY`.

- With altitudes it is `POINT Z (2.35 48.85 35)`; when some positions of one geometry have none, all are left out, WKT having no way to say it.
- Only the writing differs: the same positions, x before y, their numbers as they were received, in the projection of the field, whose code is not
  repeated in the text. An empty field is `null`.
- `geojson`, the default, is the other value taken; another one is refused (`values`). On a table without a geometry it changes nothing.
- A write takes GeoJSON alone, and its answer gives it. OpenAPI describes the parameter and both forms; the generated client reads GeoJSON.

### §14.6 Tiles

A geometry field is also read as vector tiles (MVT), so that a map shows a whole table at every zoom. DuckDB makes them from the records Amer reads (ADR-0039).

`GET /api/table/{table}/tiles/{field}/{z}/{x}/{y}` gives one tile of the Web Mercator grid, zooms 0 to 22, to **who may read the table and the field**, by the same rules as its list (§6 of `engine.md`): what one would not find in the list is not in the tile, nor counted in it. It takes the filters and the search of
the list, and `fields`, nothing else of it. It is also answered under a version of the API and a named API, by the names they serve, when they allow reading. `as` goes with it as with the list. A tile without anything is an empty answer, 204; one outside the grid is `not_found`.

`GET /api/table/{table}/tiles/{field}`, under the same filters and for the same caller, describes them as TileJSON 3.0, which web maps and QGIS open as it is: the whole address of the tiles, `fields` and filters included, `minzoom`, `maxzoom`, `vector_layers` with the fields asked and their types, `bounds` in degrees of WGS 84
whatever the projection of the field, and besides `count`, the number of records having a geometry. Without any, or when nothing of them can be converted, `bounds` is left out.

- **What it holds**: one layer, named after the field, whose objects have the `id` of their record, and the fields named by `fields=a,b`, among those the caller may read: texts, numbers, booleans, dates and single relations, an empty one being left out. Another field is refused. Objects merged into one carry no field but the number merged, `count`, a name no field asked may have. A text is cut at 200 characters, and an integer beyond 2⁵³ is given as a text. A tile that would weigh more than 1 MB with its fields is given without them: they come back closer.
- **The projection** of the field is converted by DuckDB from its EPSG code, x before y. A code DuckDB does not know is refused (`unknown_srid`). An object
  one of whose coordinates cannot be converted is left out, never the tile.
- **Seen from afar, nothing disappears, and everything keeps its kind**: a polygon is given as a polygon, a line as a line, a point as a point, at every zoom. The objects smaller than a pixel falling in the same place are merged into one, which gives the `id` of one of them and
  the number merged: polygons as the rectangle that holds them, lines as its diagonal, points as its centre, a rectangle or a diagonal of a pixel at least. One alone is given so too, without a number. A polygon too thin to be drawn is widened to a pixel. Of objects of several kinds
  merged together, the widest kind wins: polygon, line, then point. Zoomed in, each is alone, with its own shape. A collection is given as its parts, each with the `id` of the record. A tile without fields weighs 2.3 MB at the most measured, 35 000 detailed outlines seen in one, and under 1 MB nearly always.
- **Neighbours stay neighbours**: the further one is, the fewer details an outline keeps, but every vertex is moved to one grid common to all the objects, finer than a pixel, so that a border two polygons share stays the same for both, without a gap nor an overlap to the eye.
- **Whatever the geometries weigh**, a tile is made: they are read, converted and simplified a part at a time, so that a country of detailed outlines is seen whole within the memory of DuckDB.
- **As fresh as the table**: a tile is made from the records at the time it is asked. Those that took long, seen from afar, are kept in memory, 64 MB in all, and forgotten at the stop; after a write,
  such a tile may be given as it was, 5 seconds at most, while it is made again.
- **A tile kept is given only to who has the same rights** and asked the same filters and fields; the browser keeps it for itself alone, and asks again whether it changed.
- **Their description is the TileJSON**: OpenAPI omits the tile routes. The generated client provides `tilesUrl` for a table and `fileTilesUrl` for data files when available. Integer fields are described as `Number or String` because a value outside ±2⁵³ makes the entire field text in that tile.
- **Its own limit**: the tile request setting of §10 bounds tiles and extents per minute for one address, apart from that of the API, the administrator's not counted; beyond, `too_many_requests`. The places of making are shared: alone, a caller has them all; with others, each one freed goes to who holds the fewest, so that the map of one never keeps another from being drawn.
- **It never slows a write**: four tiles at most are made at once, whoever asks for them, the others wait; DuckDB has 1 GB of memory for them, and a tile nobody waits for any more is given up.
- **The spatial extension** of DuckDB is downloaded once, at the first tile, into the work directory. A server without the Internet has it put there by hand. Without it, the tiles
  answer that they are unavailable and the rest of the instance runs.
- A benchmark on a million points and a million polygons measures a tile of a street, a town, a region and a country.

### §14.7 Measures of a geometry

`POST /api/geometry/measure`, for the administrator alone, takes `{"srid": 2154, "geometry": {…}}`, a GeoJSON geometry as a field of that projection takes it, saved or not, and answers what it measures on the ground:
`{"length": null, "area": 5120.4, "perimeter": 310.2, "position": null}`. Nothing is stored, and no list sorts nor filters by it.

- **On the ground**: `length` and `perimeter` in metres, `area` in square metres, on the ellipsoid of WGS 84 whatever the projection, never in the plane of the field. DuckDB computes them (ADR-0039).
- `length` is that of the lines, `area` that of the polygons without their holes, `perimeter` that of all their rings, holes included, `position` the longitude and the latitude of a lone point. Each is `null` when the geometry has nothing of the kind. A
  multiple form and a collection give the totals of their parts, each counted whole when they overlap.
- A geometry the field would refuse is `invalid`, a projection DuckDB does not know `unknown_srid`; one that cannot be converted gives `null` everywhere. Without DuckDB the answer is `unavailable`, as for the tiles.

### §14.8 Reading in another projection — step 7

`srid=4326`, on the list of a table and on one record, gives every geometry of the answer, those of the included records too, in the projection asked, converted by DuckDB as the tiles are, x before y. It goes with `geometry=wkt`.

- Nothing converted is stored. A write stays in the projection of the field, and `filter[area][bbox]` too. Asked in the projection of the field, the answer is unchanged, digits included, and needs no DuckDB.
- The numbers are given with the digits a millimetre needs, 9 decimals in degrees, 3 in metres. An altitude is kept as it is.
- A code DuckDB does not know is refused (`unknown_srid`), one that is no whole number from 1 to 999 999 as `type` or `min`/`max`. A geometry one of whose coordinates cannot be converted is `null`. Without DuckDB the answer is `unavailable`.
- OpenAPI describes the parameter; the real time does not take it.
