# Pilot — Specification

The first application on Amer: a notes application, some notes being published. It is
step 5 of `ROADMAP.md`, taken up again at step 8 for what Amer has gained since; the column Step says when the engine offers what a screen needs. It is an
application like any other: nothing of it enters the engine.

## §N1 Screens

| Screen           | For           | Shows                                                                     | Step |
| ---------------- | ------------- | ------------------------------------------------------------------------- | ---- |
| Published notes  | anyone        | the published notes, the latest first; one note at its own address        | 2    |
| My notes         | the owner     | every note, drafts included, filtered by tag, live                        | 3    |
| A note           | the owner     | its title, its text, its tags; publish or withdraw it, delete it          | 3    |
| Attachments      | the owner     | the files of a note, visible to all once it is published                  | 4    |
| Search           | the owner     | the notes holding every word typed                                        | 5         |

Every screen of this table exists, in `../notes`. Those of step 8 are in §N3.

## §N2 Tables

| Table    | Fields                                                                                                      |
| -------- | ----------------------------------------------------------------------------------------------------------- |
| `notes`  | `title` (required), `body` (Markdown), `status` (`draft` or `published`), `published_at`, `tags`, `files`, `place` (a point, optional), `tasks` (JSON) |
| `tags`   | `label` (required, unique)                                                                                  |
| `messages` | what a visitor wrote to the author; read by the owner alone                                               |

`tags` in a note is an ordered list of relations. A note is a draft when created. A visitor receives
the title, the text, the date, the tags, the files, the place and the tasks of the published ones, and nothing else.

## §N3 What step 8 adds

| Part | Feature of Amer                        | In the notes                                                                  |
| ---- | -------------------------------------- | ----------------------------------------------------------------------------- |
| 1    | geometries, rectangle, tiles, measures | an optional place on a note, a map of the notes, the notes near one another    |
| 1    | import of geographic files             | a table of places made in the administration, shown on the map                 |
| 2    | data files, a table made of one        | an attached CSV or Parquet read as a table in its note                        |
| 2    | export                                 | the notes taken away, as CSV or GeoJSON                                       |
| 2    | questions to DuckDB from Go            | a page of figures: notes by month and by tag                                  |
| 3    | pages rendered by the server           | a published note shown properly where its address is shared                   |
| 3    | links to files                         | an attachment of a draft given to someone                                     |
| 3    | batches                                | several notes tagged or deleted at once                                       |
| 3    | JSON                                   | the tasks of a note, to be ticked                                             |
| 3    | hooks                                  | the date of publication set by the server                                     |
| 3    | functions, public ones                 | a form to write to the author                                                 |
| 4    | jobs, channel, outgoing calls, component | the web links of the notes checked each night, its progress shown live       |
| 4    | a named API and its versions           | the published notes at a stable address, for another site                     |
| 4    | archives, restoration, settings        | nothing on screen: tried in production                                        |

Left out: OGC API Features, MCP, offline use, writing by several people, sharing with someone, notifications. Offline use may
come later and would then be its first case.

## §N4 Success

The owner uses it daily, in production, and a complete restore on a blank machine has succeeded.
