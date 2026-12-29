# Engine: the geometries — Specification

A part of `engine.md`, whose rules hold here. The map that shows and changes them is `admin.md` §A5.

## §14 Geometries — step 6

### §14.1 The field

A field of type `geometry` holds a point, a line or a polygon (ADR-0037). Its rules say two things more, both required:

| Key     | Says                                                                                          |
| ------- | --------------------------------------------------------------------------------------------- |
| `shape` | `point`, `line` or `polygon`; each takes the simple form and the multiple one                 |
| `srid`  | the EPSG code of its coordinates, a whole number from 1 to 999 999, such as 4326 or 2154       |

- **The engine converts nothing.** The coordinates are kept, served and searched in the projection of the field, and the code is
  only told to who reads the schema. The engine does not check that it exists, nor that the coordinates fit it.
- A table may have several of them. A geometry may be required; it is neither unique nor given a default. One added to a table in place is
  therefore not required at first, as a relation is not.
- **A value** is a GeoJSON geometry, `{"type": "Point", "coordinates": [2.35, 48.85]}`, x before y (longitude before latitude)
  whatever order the authority of the projection gives. The numbers are served as they were received, never rounded.
- **Refused**: a type that is not of the `shape` (`shape`, with the one asked for), and as `type` a collection, a key other than `type` and `coordinates`, a position
  that is not two finite numbers, an altitude included, a line under two positions, a ring under four or not closed, a multiple form without any
  part. Nothing else is checked: a polygon crossing itself is stored.

### §14.2 Changing the field

- **Another `shape`** is a constraint the records in place may break, counted as any other.
- **Another `srid`** corrects a wrong declaration: the coordinates stay as they are.
- A structured value becomes a geometry when it is one of the `shape`, and is lost otherwise; a geometry becomes a structured value whole. No
  other type converts to it or from it.
- A version of the API freezes the `shape` and the `srid` with the type (`engine-versions.md` §13.3).

### §14.3 Reading by rectangle

`filter[area][bbox]=xmin,ymin,xmax,ymax` keeps the records whose geometry has a bounding box touching the rectangle, edges included, in the
projection of the field. It joins the other filters, the sort and the pages.

- An empty geometry touches nothing. Four finite numbers, each minimum at most its maximum, are asked for: a rectangle across the
  antimeridian is asked in two requests.
- With it, a page holds 2 000 records at most instead of 200, so that a map is filled in one request.
- It goes by an index of the bounding boxes, kept with the records by the same transaction and rebuilt with the table. On a million
  records, a rectangle holding 2 000 is measured by a benchmark, and so is what the index costs a write.
- A geometry takes `null` besides, no other operator, and is not sorted on.

### §14.4 The contract

OpenAPI describes the value by its two forms and gives the `srid`; the generated client gives it the GeoJSON types of its `shape`, written in the
file, which still depends on nothing.
