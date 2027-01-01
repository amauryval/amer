# Engine: the files — Specification

A part of `engine.md`, whose rules hold here.

## §8 Files — step 4

### §8.1 A file and the fields that hold it

A file is a record of the engine's, in the table `_files` (ADR-0028), and its content is on the disk. A field of a table points at it:

| Type    | Holds                                      | Behaves as               |
| ------- | ------------------------------------------ | ------------------------ |
| `file`  | one file, or none                          | a `relation` to a file   |
| `files` | an ordered list of files, each once        | a `relations` to files   |

- Such a field takes one constraint more, `accept`: the kinds of files it takes, as `image/*` or `application/pdf`. Another
  kind is refused with the code `accept`. It has no `on_delete`: a file that a record holds is not deleted (`referenced`).
- One file may be held by several records.
- A record gives the `id` of its files; `include` adds them, under `_files`: `id`, `created_at`, `updated_at`, `_version`,
  `name`, `type`, `size`, `digest`, `private`, and `width` and `height` for an image it can read.
- **The type is found in the content**, never taken from what the sender declares. Office documents (Word, Excel, PowerPoint,
  OpenDocument) and EPUB are told from a plain archive by what they contain. Where the content only tells a family, the extension
  of the name says which one: a text is CSV, Markdown or JSON, an old Office document is Word, Excel or PowerPoint. The extension never
  contradicts the content. A text of no known kind is `text/plain`, anything else `application/octet-stream`.

### §8.2 Who may open a file

- **A file follows its records**: it is opened by who may read a field that holds it, of a record they may read (`engine.md` §5).
  A withdrawn record, or a field no longer public, closes it at once. To anyone else it is absent.
- **A private file is never opened by a visitor**, nor by a user as the public, whatever points at it: only by who reads
  a record holding it through one of their roles. It is not included either.
- A file nothing holds yet is opened by who sent it, and by the administrator, who opens every file.
- A write naming a file its author may not open is refused as `unknown_record`, so that nobody opens a file by pointing at it.
- **To send a file**, one is the administrator, or holds a role that may write a table with such a field. Who sent it may change or
  delete it while nothing holds it; once it is held, the administrator alone does.

### §8.3 The routes

| Request                        | Body                    | Answers                                                       |
| ------------------------------ | ----------------------- | ------------------------------------------------------------- |
| `POST /api/files?name=`        | the content itself      | 201, `{"item": {…}}`; `private=true` marks it so              |
| `GET /api/files`               |                         | the files, by page as records are, with their filters and sorts; for the administrator |
| `GET /api/files/{id}`          |                         | the content                                                   |
| `PUT /api/files/{id}?_version=` | the content itself     | `{"item": {…}}`, the content replaced, the `id` kept          |
| `PATCH /api/files/{id}`        | `_version`, then `name` or `private` | `{"item": {…}}`                                  |
| `DELETE /api/files/{id}?_version=` |                     | 204                                                           |

- A content is 50 MiB at most, a setting of the administration (`engine.md` §10): beyond, 413 `too_large`, and nothing is kept.
  An empty one is refused. The other requests keep the size of `engine.md` §6.1.
- A content replaced has to be taken by every field that holds it (`accept`). The tables holding it are signalled as changed (`engine.md` §6.5).
- **The content** is served by ranges, with `nosniff`, its digest as `ETag`, and a policy that forbids it to run anything. Images but
  SVG, sounds, videos, PDF and plain text are shown by the browser; everything else is a download, and so is any file with `download=true`.
- **Kept by the browser**: at the address with `v=` followed by its digest, a file a visitor may open is kept a year by anyone.
  Without it, or when only some may open it, it is asked again each time and no shared cache keeps it. An answer that renews a session is not kept either. A `v` that is no longer the
  digest is answered as if absent from the address.
- `as=visitor` answers as to a visitor, as for the records.

- **Every file answered gives its `url`**, included or not: that of its content, `/api/files/{id}?v=` followed by its digest, under the prefix of the instance, without the domain. It is computed, never stored nor
  filtered by, and does not say that whoever asks may open it.

### Serving a file through a project share

A project function can serve an uploaded file after checking a share credential and resolving
the exact file ID it authorizes. It checks expiry, revocation and membership in the share on
every request, including requests for ranges, image sizes, TileJSON and individual tiles. The
project owns the address and can put the credential in its route parameters, leaving the query
parameters to Amer.

Amer serves that file through the usual content and tile readers. A file marked private is
absent even through a project share. External links are not served as uploaded content. Shared
responses, including errors and conditional responses, use `Cache-Control: private, no-store`.
TileJSON points back to the project's route so that every tile goes through the same check.
Normal file addresses continue to apply their own access rules.

### §8.4 Reduced images

`width=` with `256`, `512` or `1024` gives an image sent as JPEG, PNG or WebP no wider than that, turned as its camera says, without the
data it carried (place, camera). It is a JPEG when nothing of it is transparent, a PNG otherwise; an image already narrower is given as it is. Another width, or
a file of another type, is refused (`invalid`).

It is made when first asked, two at a time for one visitor and six in all, and kept in a cache. An image over 50 million pixels, or 10,000 on a side, and
one that cannot be read here, as an animated WebP, are given as they are. Its rights and its caching are those of the file.

### §8.5 On the disk

- The contents are in `files/` in the work directory, under an internal identifier, never the name they were sent with; the directory is never
  served as such. The reduced images are in `cache/`, which may be deleted at any time and is in no archive.
- **A content is written whole, and on the disk, before the database names it**; a content replaced is another one. An
  interruption leaves at worst a content nothing names.
- **Every hour**, what nothing holds is removed: a file no record holds since the delay of §10 (one day by default), and a content no file names. The delay leaves the time to
  save the record a file was sent for. Nothing is removed while an archive is made.
- A content that has disappeared from the disk answers `not_found`, and the log says which.

### §8.6 Links

A record of `_files` is a content, or a **link**: the address of a page or of a video elsewhere. The fields, the order of a list, the rights,
the reuse and the removal after the configured delay are the same for both (§8.1, §8.2).

- The `url` of a link is its address; its `size`, `digest`, `width` and `height` are null, and the null `digest` tells it from a content. The address is `http` or
  `https`, 2048 characters at most, without a user nor a password.
- **Its type is told from the address**: `link/video` for that of one video at YouTube, Vimeo or Dailymotion, a channel or a
  playlist being a page, or for one ending as a video or a stream does; `link/image` for one ending as an image does; `link/page` for any other. So `accept` says what a field takes:
  `link/video`, `link/*`, `image/*`, or `*` for anything. Without it, a field takes any content and no link.
- `POST /api/files/links` takes `url`, `name` and `private`, and answers 201 with `item`. `PATCH` takes `url` for a link, and
  a new type has to be taken by every field that holds it. To ask the content of a link, to replace it by one, or to give a `url` to a content is refused (`invalid`, `url` being `read_only`).
- **Amer never calls the address**: it neither checks that it answers nor reads its title. A project that needs it does it in Go (§9).
- The mark `private` hides the address from the visitors; it does not protect what is at the address.
- The generated client does all this for a front (`engine.md` §6.4).

### §8.7 Data files — step 7

A Parquet, a GeoParquet or a CSV that Amer keeps is also read as a table: its columns and its rows, by DuckDB, where the file is. Nothing of it enters SQLite, and no
copy is made but for a CSV that is not in UTF-8 (below). It is opened by who may open the file (§8.2), and is absent to anyone else.

| Request                       | Answers                                                                                          |
| ----------------------------- | ------------------------------------------------------------------------------------------------ |
| `GET /api/files/{id}/columns` | `{"columns": [{"name", "type", "found"}, …], "rows": 1200}`, `type` being the one served and `found` the one read in the file |
| `GET /api/files/{id}/rows`    | `{"items": [{…}, …], "next": "…"}`, each row an object of its columns, `next` null on the last page |

- **The types** are those of a field: `text`, `integer`, `decimal`, `boolean`, `date`, `instant`, `json`, `geometry`. A list or a structure is `json`; what has no
  equivalent is `text`. An integer too large to be exact in JSON is given as the nearest number; filters and sorts stay exact.
- **The rows** take `limit`, `cursor`, `sort` and `filter`, with the words, the operators and the limits of a list (`engine.md` §6.2). What is equal, and everything
  without a sort, goes in the order of the file. A cursor is of one content: once the file is replaced, it is refused.
- **A Parquet says its types.** Those of a CSV are found: a column whose values have a zero ahead stays a text, and a day written `01/02/2026` is the first of February.
  Its separator and its header are found too. A CSV that is not in UTF-8 is Windows-1252, as Excel writes it in French: it is
  written once in UTF-8 in `cache/` (§8.5), read there, and made again when it is gone.
- **The type of a column of a CSV is corrected** by `PATCH /api/files/{id}` with `columns`, `{"code": "text"}`, by who may change the file (§8.2): its sender while nothing holds it, the administrator after.
  It is kept with the file and holds for every reader; null gives back the type found; another content forgets them all. The file itself never changes. The types proposed are
  `text`, `integer`, `decimal`, `boolean`, `date` and `instant`; a number may be written with a decimal comma. The columns of a Parquet are `read_only`.
- **A value that does not fit the type corrected is given empty.** Before it is kept, `GET /api/files/{id}/columns?types[code]=integer` answers as if it were, each column so asked with `refused`, the
  number of its values that would be lost.
- **A geometry of a GeoParquet** is given in GeoJSON, in the projection of the file, which `columns` gives as `srid`, null when it has no EPSG code. It takes `bbox` and `null` as filters.
- **A geometry is read as tiles** too, `GET /api/files/{id}/tiles/{column}/{z}/{x}/{y}` and its TileJSON `GET /api/files/{id}/tiles/{column}`, as those of a table (`engine-geometry.md` §14.6): the same filters as the rows, the same merging, `fields`, weight and
  limit, for who may open the file. An object has the `row` of its record, its rank in the file, and `GET /api/files/{id}/rows/{row}` gives that row whole. A file whose projection is not known answers `unknown_srid`. A tile
  kept is that of a content, which never changes: it is never stale. They are made one at a time for one caller, apart from the rows, and nobody waits for those of another. A column named `row`, `count` or `_geom` cannot be asked in `fields`.
- **A file that cannot be read** so answers 422, `unreadable_data`, `params.reason` saying which: `format` for a file of another kind, `content` for one that is broken. It stays a file like any other. A link is `format`.
- **DuckDB opens the file asked and nothing else**: neither another file of the instance, nor the database, nor an address, whatever the file contains. A name of a column is never part of a question as it is written.
- **It is bounded**: a reading has its memory, apart from that of the tiles, and 20 seconds once begun, beyond which it answers 422, `too_long`. One nobody waits for any more is given up. Each caller has two readings at once of their own, so that a heavy filter makes nobody else wait, up to eight in all.
- A file of 1 GB is the size aimed at: in CSV, its first reading takes several seconds, to find the types and count the rows, then a page or a filter about a second at most and a sort a few; in Parquet, a fraction of a second.
- **The demonstration** (`engine.md` §10) holds four of them in `jeux_de_donnees`, all made at its loading, without a download: a CSV read as it should be at once, one as Excel writes it in French with a
  column to correct, a Parquet of 100 000 rows and a GeoParquet of points and areas.

### §8.8 A table made of a data file — step 7

The administrator, and nobody else, copies the rows of a data file (§8.7) into the records of a new table. The file is left as it is, and the table keeps no tie with it.

| Request                            | Answers                                                                                      |
| ---------------------------------- | -------------------------------------------------------------------------------------------- |
| `POST /api/files/{id}/table/check` | what the copy would do, nothing being written: `{"rows", "refused", "reasons": [{"path", "code", "params", "rows", "examples": [{"row", "value"}, …]}, …], "shapes"}` |
| `POST /api/files/{id}/table`       | 202, the table created and its copy started: `{"version", "table"}`                           |

- Both take `{"version", "name", "fields": [{"column", "name", "type", "required", "unique", "shape", "srid"}, …]}`, `version` being that of the schema. A column left out is not copied; at least one is. The rest of a field, its bounds or its default, is given afterwards, as on any table.
- **The type is that of the column**, those corrected included (§8.7), or `text`. A geometry takes a `shape`, and the projection of the file: `srid` is asked only when the file tells none, and is refused when it tells another.
- **The rows go in the order of the file**, and so do their identifiers. An integer keeps every digit; one SQLite cannot hold is refused, by `type`.
- **A row is refused for what would refuse a record**: a required value that is empty, a geometry of another shape, a value given twice in a unique field, of which the first alone is kept. `refused` counts the rows, once each; `reasons` the rows by field and code, with three examples at most, `row` being its rank in the file, from 1. `shapes` gives, by geometry column, how many values are of each shape.
- **The copy says what it does of them**: with rows refused, `POST` answers 422, `refused_rows`, `params.rows`, unless `leave_out` is true. They are then left out and counted.
- **1 000 000 rows at most** in the file, refused beyond by `max` at `rows`: measured, some fifty seconds and 300 MB of database for eight fields.
- **The table is closed when it is born**: its API is off and nobody reads it but the administrator, who opens it as any other. Its creation is a change of the schema like the others, written in the migrations when they are.
- **The copy is a job of Amer** (`engine.md` §9), `_table`, one at a time: `running` when another is under way. It tells its progress and is canceled there. It writes by batches of 1 000 rows, each one request of the writer, so that the other writes go between two.
- **All or nothing**: a copy that fails, is canceled or lacks room on the disk (`disk_full`, §10) removes its table. One cut by a stop of the instance has its table removed at the next start, before anything is served. Until it ends, nothing of the definition of the table can change (`in_use`).

### §8.9 The other geographic formats — step 7, part 6

A table is also made of a GeoJSON, a GeoPackage, a KML, or a Shapefile sent as a `.zip`, by the administrator, with the two requests of §8.8, their checks, their job and their bounds. These files are not data files: they have neither
columns nor rows to read in place (§8.7), and serve the import alone.

| Request                        | Answers                                                                                    |
| ------------------------------ | ------------------------------------------------------------------------------------------ |
| `GET /api/files/{id}/layers`   | `{"format", "layers": [{"name", "rows", "columns": [{"name", "type"}, …], "srid"}, …]}`, for the administrator alone |

- **A layer is chosen** when there are several: `layer` joins the body of the two requests, required then, refused when unknown. One import makes one table; the same file, kept for the configured delay, serves the next one.
- **The projection** is that of the file. GeoJSON and KML are in WGS 84, longitude first, unless the `crs` of a GeoJSON names another EPSG code. Without an EPSG code, `srid` is asked, as for a GeoParquet.
- **A KML gives the name, the description and the geometry** of its objects and nothing else, which the answer says by its columns and the screen in words.
- **A Shapefile** is one layer by `.shp` of the archive, with its `.dbf`, `.shx`, `.prj` and `.cpg` beside it, whatever the folder and the case. Without `.cpg`, its texts are read as UTF-8 when they are, else as Windows-1252.
- **The archive is opened by Amer**, never by the reader: only the files of those five kinds, written under names of Amer in a directory of its own, removed at the end. Their size once opened is bounded as that of a file sent, and counted against the room of
  the disk before writing; an archive that says less than it holds is stopped there.
- **Amer tells the format from the content itself**, before the reader sees it, and gives the reader that one format as the only one allowed: a file that points to another file, an address or a database is refused, `unreadable_data`, `format`. The directories open to DuckDB do not protect from it alone.
- A reading has the memory, the two places and the wait of the copies of §8.8. A GeoJSON is read whole, in memory: beyond 200 MB it is refused, `max`, the message advising a GeoPackage. A GeoJSON, a GeoPackage and a Shapefile are read by DuckDB, each by its own driver alone, the geometry coming last; a KML by Amer.
- **A GeoJSON is checked before DuckDB sees it**: a `crs`, wherever it is, that is an address and not a name is refused, `format`, DuckDB asking the network for it; an integer of more than 64 bits is refused too, `content`, as it would be changed. An object among the properties is a text, a list of plain values a `json`. Two properties whose names differ by their case alone, or one named `OGC_FID`, are refused, `content`: DuckDB cannot tell them apart.

### §8.10 Exporting a table — step 7, part 6

`GET /api/table/{table}/export?format=csv` gives a whole table in one file, to **who reads the table**, by the rules of its list: the records and the fields they would find there, and no other. It is also answered under a version and a named API, by the names they serve.

- **`format`** is `csv`, `geojson` or `parquet`. The filters, the search and the sort of the list go with it, as `as` and `srid` (`engine-geometry.md` §14.8); no `limit`, `cursor` nor `include`.
- **The fields** are those served, in the order of the table, the system's `id`, `created_at` and `updated_at` included, or those named by `fields=a,b`. A relation is its identifier, a list of them and a `json` their JSON, a file its identifier.
- **CSV**: UTF-8 with its mark, so that Excel reads the accents, comma, a header, an instant in UTC, a geometry in WKT. A text beginning with `=`, `+`, `-`, `@`, a tabulation or a return is preceded by an apostrophe, so that a spreadsheet runs nothing; `raw=true` gives it as it is, for a program. `separator=semicolon` separates by a semicolon and writes the decimals with a comma, as a spreadsheet in French reads them; `comma` is the default.
- **GeoJSON** needs a geometry field, `geometry=area` naming it when there are several, and is in WGS 84 unless `srid` says otherwise, the file then naming its projection in `crs`, as GDAL and QGIS read it. A record without a geometry has `null`.
- **Parquet** keeps the types, a geometry in GeoParquet with its projection. It is made in a temporary file, removed at the end, against the room of the disk.
- **One state of the database**: a write made meanwhile is not in it, and is never held up. The two first are sent as they are read, nothing being kept in memory; a failure on the way cuts the answer, so that no half file passes for whole.
- **It is bounded**: the two export settings of §10 bound the rate and simultaneous exports by address, with twenty received at once in all, the others answered `too_many_requests`, so that a slow connection holds back nobody else; the administrator has one place apart. Two Parquet are made at once, the next one waiting the few seconds it takes; 15 minutes at most, the journal of the database growing meanwhile, and one nobody receives any more is given up. `HEAD` checks the same request, a free place included, and makes nothing. On an administrator’s `HEAD`, `Prefer: count=exact` requests the matching row count in `X-Total-Count` at the time of the check.
- The file is named after the table and the day. It is described in OpenAPI and in the client. What Amer exports in Parquet is imported again with its types, a relation coming back as a text and a list of them as a `json`; a CSV with `raw` too, but its geometries and its `json` come back as texts.
