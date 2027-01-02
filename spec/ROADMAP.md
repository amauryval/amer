# Roadmap

The order in which Amer is built. A first real application comes right after step 4, the migrations and the
versions of the API, before anything else is added to the engine. Where this order and another spec differ, this one wins.

## A step

One step is one branch, and it opens with questions: no code is written before the answers. `CLAUDE.md`
(Workflow) gives how it runs. In short:

1. **Challenge**: read the specs and the code of the step again; each choice is kept, simplified, cut
   or moved.
2. **Questions**: put to the user, each with what is at stake and a proposal. The tables below are the
   starting point, completed by what the previous steps taught and by `portfolio.md`.
3. **Decision**: the answer goes to the journal below, or to a record when it is hard to undo, and the
   spec is corrected before the code.
4. **Build**: the least that serves the need, back and front.
5. **Review**: the exit criterion is tested, no finding is left open (`findings.md`), then what follows is
   revised. A step may disappear.

| Step | Subject                           | Phase                  | State                    |
| ---- | --------------------------------- | ---------------------- | ------------------------ |
| 0    | framing                           | A, foundation          | done                     |
| 1    | storage, the admin's shell        | A                      | done                     |
| 2    | minimal admin, rules, API         | A                      | done                     |
| 3    | identity, real time               | B, first app online    | done, but for the user's trial   |
| 4    | files, production                 | B                      | built, the restore by the built binary and the user's trial left |
| 4 bis | migrations                       | B                      | built, the user's trial left |
| 4 ter | versions of the API              | B                      | built, the user's trial left |
| 4 quater | a prefix, several APIs        | B                      | built, the user's trial left |
| 5    | a first application in use        | B                      | done                     |
| 6    | geometries, map                   | C                      | done, accepted by the user; its exit on a real table left |
| 7    | data files, geographic services   | C                      | in progress              |
| 8    | the notes on every feature of Amer | C                     | in progress              |
| —    | on demand (Later, below)          | D                      | nothing scheduled        |

**Every step has a back and a front.** A step delivers what the engine gains and the screen that shows
it, in the admin; neither is put off to a later step. The front named below for the
steps to come is a starting point, like their questions.

| Step | Front                                                                                          |
| ---- | ---------------------------------------------------------------------------------------------- |
| 1    | the admin's shell, the state of the instance                                                   |
| 2    | tables, rules and channels in the admin; the pilot's published notes                           |
| 3    | roles and real time in the admin                                                                   |
| 4    | files, backups, tasks and the filters of the records in the admin                                                          |
| 4 bis | the changes kept as migrations, a transformation of the data tried before it is kept, what waits at an update |
| 4 ter | the versions, what each serves and under which names, in the admin                             |
| 5    | the front of the application itself                                                            |
| 6    | the map in the admin                                                                           |
| 7    | the content of a data file, and the geographic services of a table, in the admin               |
| 8    | the notes themselves, in their own repository                                                  |

## Step 1 — storage

- **Back:** open SQLite, write, read; the command `serve`; the Go package's first
  shape (`engine.md` §2 to §4.3). The code built on the platform's library is replaced.
- **Front:** the toolchain of `web/`, the admin's shell at `/admin/` and one page, the state of the instance
  (`admin.md` §A1).

Its questions are answered in the journal below.

**Exit:** the process killed during writes loses no confirmed write; the benchmark is in the repository;
the admin, opened from the binary, shows the version and the state of the storage.

## Step 2 — minimal admin, rules, API

Create tables and rules in the admin, choose what is served, find it at once in the REST API, with
generated TypeScript types. The administrator signs in through a provider, simulated in
development.

Its questions are answered in the journal below.

**Exit:** a table created then switched on in the admin answers in the API without a restart, every
forbidden action has its test, and the pilot shows its data from the API.

## Step 3 — identity and real time

- **Back:** the rights of the provider's roles on each table, an instance that runs without its provider, `/ws` with the
  signals and the messages of a project (`engine.md` §5.3, §5.4, §6.5);
  for a project in Go, addresses of its own, the
  access of each function and who calls (§2.1, §5.5), proved by a neutral example project (`project.md` §2).
- **Front:** in the admin, the roles and the real time of each table, and who may call each function (`admin.md` §A3); for a project's front, the
  generated client (`engine.md` §6.4).

Its questions are answered in the journal below.

**Exit:** sign-in, revocation at the provider and a provider out of reach tested; a user whose role writes a table is told
of another's change, and one without a role neither reads nor hears of what is not public; the example project, built from outside as any other, serves at an address of
its own the records of its caller alone.

**Where it stands**, on the branch `feat/step-3-identity-realtime`, not merged:

| Part                                                                                       | State   |
| ------------------------------------------------------------------------------------------ | ------- |
| The rights of the roles, reads and writes, by table (§5.3); the roles in the admin          | done    |
| The sign-in: the provider's roles, its outage, the return paths, the simulated users (§5.4) | done    |
| The base for a Go project: addresses, access of the functions, who calls (§2.1, §5.5), the example | done    |
| `/ws`: the signals, the session checked again, the messages sent from Go (§6.5)              | done    |
| The generated client for the users: types, writes, session, subscription (§6.4)             | done    |
| The review: the exit criterion, the screens at 360 px, a real provider, the user's trial    | to do   |

Merged by the user's decision before their trial: the screens at 360 px, a real provider and the use in the browser remain
to be tried, and what they show is fixed on a branch of its own.

## Step 4 — files and production

Files, scheduled tasks, backup, restore, deployment; in the admin, the records filtered and sorted (`admin.md` §A4).

The backup and restore are those of the owner's `go-pkg/backup` and of its admin page, adapted into Amer
(ADR-0011): archives scheduled and on demand, pinned, renamed, downloaded, checked and restored. They take the
place of the copy made before a component's files are applied at a start.

Its questions are answered in the journal below. Its parts, in order, each with its screens and its audit:

| Part                                                                                           | State   |
| ---------------------------------------------------------------------------------------------- | ------- |
| The files, the links and the reduced images (`engine-files.md` §8); a picker with a preview in the admin   | done    |
| The records filtered and sorted in the admin (`admin.md` §A4)                                   | done    |
| The jobs of a project and its calls to other servers (`engine.md` §9); their screen             | done    |
| The archives and the restore, on the disk and on a storage (`engine-archives.md`); their screen | done    |
| The settings, the limits, the proxy, the project's front (`engine.md` §10) | done |

**What is left**, on the branch `feat/step-4-files-production`: the exit criterion below, the user running the built binary. The code is reviewed, back and front, and PocketBase compared (`engine.md` §10).

**Left to the user's trial**, in a browser and at 360 px: the files and the links, the sort and the filters, the jobs, the archives, the
settings.

**Going online is not part of it**: the user does it alone, later. `README.md` (Going online) gives the files, never run yet.

**Exit:** a complete restore into an empty directory, by the built binary alone, has succeeded.

## Step 4 bis — migrations

The structure of an application is given to Amer by the application, as its code is: the program that imports Amer (ADR-0014) hands it its
migrations, files kept in its own repository, and the ready binary reads them from a directory. At the start, those the database
has not seen are applied in order, each whole or not at all. In development one goes on clicking: each change made in the administration
writes its migration by itself. A migration may also transform the data, in SQL. This takes back ADR-0023 (no file, no history), for a
new record at the questions of the step; the files of the components (`engine.md` §4.3) are the mechanism to extend, not a second one to write.

| Question                                             | At stake                                                             | Proposal                                                        |
| ---------------------------------------------------- | -------------------------------------------------------------------- | --------------------------------------------------------------- |
| May the tables still be changed online?               | the user finds it handy; a change made there alone is unknown to the application, and its next update meets it | yes: it is written as a migration too, already applied there, to bring back into the repository; an update that lacks it says so and stops before touching anything. The records are edited online in any case |
| How is a file named?                                 | two numbers `0003` made on two instances collide                      | by Amer, never typed: the time in UTC then what it does, `20261229-161205_items_rename_nom_to_titre.sql`; what was applied is known by the whole name and a digest of the file |
| Do the rules travel too (public, roles, filter)?      | a table opened in test would open online                              | yes, and what opens is said in the log and the administration   |
| What of ten attempts at a same field?                 | ten files for one change                                              | those not deployed yet are gathered into one, on demand         |
| What if a migration would lose values online?         | nobody is there to confirm at a start                                 | an archive first; the start is refused unless the migration says that it accepts the loss |
| What of a database that already has tables?           | the first migration must not create them again                        | the structure in place becomes the first one, taken as applied  |
| How long do millions of records take?                 | a type changed rewrites the table, and the writes wait                 | measured first; the time is said, and large transformations go by batches if it is needed |
| Is there a way back?                                  | writing each migration twice                                          | no: the archive made before                                     |

**Exit:** a program that imports Amer is updated online with a new version whose migrations rename a field and transform its values over a
million records, without anything done by hand and without a value lost. Tested: 18 seconds, no value lost (`engine-migrations.md` §12.5).

## Step 4 ter — versions of the API

Several versions of the API over the same tables, `/api/v1`, `/api/v2`: the data exist once, and each version is a contract of its own, its
tables, the names it gives them and their fields, and its description. A table or a field renamed or added in one changes nothing in another.
Who may read or write stays on the table, the same in every version, so that an old one leaves no door open.

| Question                                    | At stake                                                        | Proposal                                              |
| ------------------------------------------- | --------------------------------------------------------------- | ----------------------------------------------------- |
| What is `/api` once versions exist?          | the front in use, and the admin, read it                        | it stays, following the tables as today; versions are added beside |
| Where does a new version start from?         | filling one by hand is long                                     | a copy of another one, or of the tables as they are   |
| What of a field deleted that a version serves? | the contract breaks                                           | refused until the version lets it go, saying which    |
| What may a version change besides names?     | a converted value costs at each read, and must be written back  | the names and the fields left out, nothing else       |
| Do real time, files and functions follow?    | each has its own addresses                                      | real time yes; a function already chooses its address |
| How is a version retired?                    | nobody knows who still reads it                                 | its last use is shown, then it is switched off        |

**Exit:** a table is renamed in the newest version, and a front written for the former one works unchanged.

## Step 4 quater — a prefix, several APIs

First the prefix (`engine.md` §6, ADR-0035), with the records at `/api/table/{table}`. Then several APIs over the same tables, each a choice of
tables and fields with versions of its own, at `/api` for the main one and `/shop/api` for one named `shop`, under the prefix when there is one.

**Exit:** an application with an `/api` of its own runs with Amer under `/amer`, and two fronts each read an API that serves only their tables. Tested: `Test_App_twoFronts`.

## Step 5 — a first application

A real application runs on Amer, online and used. The engine gains only what this application is
found to lack; nothing else is added to it meanwhile.

| Question             | At stake                                                      | Proposal                                    |
| -------------------- | ------------------------------------------------------------- | ------------------------------------------- |
| Which application?   | the notes are small, MyPortfolio is demanding and already in use | the notes (`pilot.md`), agreed by the user |

**Exit:** the application is online and its owner uses it daily.

## Step 6 — geometries and map

- **Back:** the type of field `geometry`, kept and served as it came, and the reading by rectangle (`engine-geometry.md` §14).
- **Back, also:** DuckDB, part of Amer, which makes the vector tiles (§14.6). Brought forward from step 7: two thousand records on a map were not enough.
- **Front:** the records on a map, and a geometry drawn in the form of its record (`admin.md` §A5).

Amer stays a generic backend: the map helps to see and change data, it is not an application. Its questions are answered in the journal below.

**Where it stands**, merged:

| Part                                                                        | State |
| --------------------------------------------------------------------------- | ----- |
| The specs and the decisions (ADR-0037, ADR-0039)                             | done |
| 1. The field: schema, values, changes, contract; its form without a map; tests and audit | done |
| 1 bis. The collections, the altitude, and the names of GeoJSON for the shapes | done |
| 1 ter. The geometries of the demonstration, loaded by default in development | done |
| 2. The reading by rectangle, its index and its benchmark on a million records; the reading as WKT | done |
| 3. The tiles: DuckDB in the build, the conversion, the merging, the cache, the benchmark | done |
| 4. The map: MapLibre, the background, the records shown by the tiles         | done |
| 5. The drawing in the form, the snapping, the topological editing; GeoJSON and WKT copied, WKT pasted; the measures of a geometry; the map enlarged | done |
| 6. The documentation of the administration, beside the pages and in one page (`admin.md` §A11) | done |

**Left to the user:** name the real table of the exit criterion.

**Exit:** a real table shown on the map, changed and read again without alteration.

## Step 7 — data files and geographic services

Six parts, each with its back and its front. Part 3, the tree of the APIs and what the trial of part 2 asks for are built side by side with it; part 4 starts once they are merged, part 6 after it, and part 5 after step 8, which does not need it.

| Part                                                                                                     | State |
| -------------------------------------------------------------------------------------------------------- | ----- |
| 1. The data files: Parquet, GeoParquet and CSV read as tables, in the API and the admin (`engine-files.md` §8.7) | done |
| 2. « Convertir en table »: the rows of a data file copied into a new table (`engine-files.md` §8.8)              | done |
| 3. DuckDB open to the functions a project writes in Go (`modules.md` §M2)                                 | done |
| 4. The tiles open to who reads the table, with the fields asked; a geometry given in the projection asked by `srid=` (`engine-geometry.md` §14.6, §14.8); a whole data file on the map | done |
| 5. OGC API Features, read (`modules.md` §M3); its writing judged then                                     | to do, after step 8 |
| 6. Import and export: a table made of a GeoJSON, a GeoPackage, a KML or a zipped Shapefile too; a table, as filtered, exported as CSV, GeoJSON or Parquet (`engine-files.md` §8.9, §8.10) | done |

Amer stands alone: darow and GeoAPI live their own lives, and nothing of them is taken in.

What the preparation of part 6 found, tried on DuckDB 1.5.5 with 200 000 points:

- The spatial extension already loaded reads GeoJSON, GeoPackage and FlatGeobuf whole, in less than a second, their projection included, whatever the name of the file. No library is added. It writes GeoJSON and Parquet too.
- **A KML keeps the name, the description and the geometry of its objects alone**: its other fields are lost by the reader. The screen must say so before the copy.
- **A file may point to another one.** A virtual source of GDAL (VRT) sent under any name was read, and so was a file outside the directories allowed: that bound of DuckDB does not hold inside GDAL.
  `ST_Read` closes it by `allowed_drivers`, set to the one format expected. `ST_Read_Meta`, which lists the layers, has no such parameter: Amer first tells the format from the content itself, and refuses the rest. Tests try both.

Questions left to the opening of their part:

| Question                                                   | At stake                                            | Proposal                                                    |
| ---------------------------------------------------------- | --------------------------------------------------- | ----------------------------------------------------------- |
| Part 5: is writing from QGIS feasible?                     | it needs the access keys, put off; the part of the standard is a draft at the end of 2026, though QGIS already uses it; a change made there may not say which version it read | tried in a real QGIS after the read part; opened with the keys if QGIS tells the version it read, else the user chooses, by table, that the last write wins, or stays read only |

**Exit:** a Parquet file dropped in a field is read, filtered and shown on a map; the same table opens in a web map with the rights of its reader, and, by part 5, in a real QGIS with those of a visitor.

## Step 8 — the notes on every feature of Amer

Asked by the user. The notes (`pilot.md`) were made at step 5, over what Amer offered then. They take up what it has gained
since, so that each feature is proven in a real application before MyPortfolio needs it. It starts after parts 4 and 6 of step 7. OGC API Features is left out: the notes have no use for it,
and QGIS proves it.

- **Back:** only what the notes show to be missing or wrong in Amer, kept generic.
- **Front:** the screens of the notes, in their own repository, `../notes`.
- **The list** of what the notes take up, and in which screen: `../notes/FEATURES.md`, in four parts.

Its questions are answered, in the journal below; where the notes run in production is asked at the fourth part.

**Exit:** every feature of Amer works in the notes, in production, tried by the user one by one from the list.

## Later

- **MyPortfolio's backend replaced by Amer.** Amer must become able to (`portfolio.md`). When and how is
  asked at the review of step 4, never before; until then MyPortfolio is not touched.
- **What a change of the rules opens, shown before it is saved**, once step 3 is merged: how many records and which
  fields a visitor or a role gains or loses. To settle: is it only shown, or confirmed when something opens?
- **SQL views in the primary database** (`engine-views.md` §16), on demand. MyPortfolio's former SQLite backend used
  a view to gather references. Its Amer integration composes a similar set of references in application SQL.
  1. Try a native view in a project migration to factor the reusable part of that read. Compare results with the
     existing query, including the caller-specific checks for published and shared data. Keep this at the project
     level if migrations and project SQL already meet the need.
  2. If administrators need to inspect those projections, add a view catalog and bounded preview, with tests
     for migration replay, restore and a source change that would break a view.
  3. Consider an editor and explicit API publication separately, when there is a concrete need for each.
     Settle the workflow for recording edits and the access contract for publication before building either.
- **Queries saved and served by the API**, wanted by the user, once step 7 is done: in the administration, the administrator writes a
  `SELECT` over tables and data files, answered by DuckDB, sees its rows in a table or on a map, then publishes it at an address, read only.
  To settle: who may read it, and how is what it opens shown, private fields included? does it take parameters? what bounds
  its time and its memory? what becomes of it when a table it reads changes? does it travel with the migrations?
- **A table updated from a new data file**, wanted by the user, no date set: a newer CSV or Parquet is compared with the table by a key, the
  rows added, changed and missing are shown, then applied. To settle: which field is the key? are the missing rows deleted or
  left? what of a row changed by hand since the last file? is the matching of the columns kept for the next time?
- **The history of the records**, put off by the user, perhaps later: who changed what and when, a table seen as
  it was, a record or a whole import put back. The changes of the tables stay out (ADR-0023). To settle: switched on by
  table? kept how long? what erases a value for good? what does it cost the writes, measured?
- **The answer of a function kept until its data change**, once step 6 is done: the function names the tables it reads, and
  its answer serves again until one of them is written. To settle: are the answers that depend on the caller kept too? how
  much memory? what of a function that forgets a table?
- **The memory and the places of the tiles made adjustable**, wanted by the user, no date set: 1 GB and four at once are fixed
  (`engine-geometry.md` §14.6), whatever the server. To settle: in the administration, or at the start of the instance? is the
  memory alone set, the places following from it, since more places without more memory make tiles fail?

After step 7, nothing else is scheduled. A subject below enters the roadmap when an application calls for it
or a limit has been measured.

| Module                          | Triggered by                                            | Question to settle                                 |
| ------------------------------- | ------------------------------------------------------- | -------------------------------------------------- |
| A search index                  | a table too large for `search` (`engine.md` §6.2), or accents to ignore | which fields, and how its size weighs on the writes? |
| A cell changed in place         | many small corrections in the admin                     | must a change be undoable?                         |
| The administration in English   | someone who does not read French uses it                | the screens and the documentation (`admin.md` §A11) together, asked by the user: is the language that of the browser, or a choice kept on the device? |
| Offline use (`sync.md`)         | an application that must work without a network         | the questions of `sync.md` §S11                    |
| MCP server (`modules.md` §M4)   | three real sentences one would say to an assistant      | how is an assistant let in, without a token?       |
| Live presence                   | several people on one screen                            | is seeing who is there enough?                     |
| Share links (`portfolio.md` §P3) | MyPortfolio's backend replaced, or another application that shares a record | does a link open the record alone, or what it points at too? |
| CRDT                            | a text written by several people at once                | would a lock per record not do?                    |
| External PostgreSQL/PostGIS source | a project must expose data held outside Amer's primary database | read-only, or editable through Amer's write path? |
| Separate ingestion database     | the single writer saturated, measured                   | how long is it kept?                               |
| PostgreSQL/PostGIS as an alternative backend | a representative workload exceeds SQLite's target, or a project requires PostgreSQL as its primary database | does the workload justify the operational cost; how are conflicting writes ordered; must future offline sync support PostgreSQL? |
| Payments, notifications, video  | the application lives from it                           | which external service, and what if it falls?      |

## Journal of decisions

One line per decision, completed at each step. A choice holds until the step that reopens it. Those
hard to undo have a record.

| Decision                                                              | Reason                                              | Reopened at               |
| --------------------------------------------------------------------- | --------------------------------------------------- | ------------------------- |
| Amer is standalone, without the platform's libraries (ADR-0011)       | Amer takes on as much as it can itself              | —                         |
| A generic backend, no application provided (ADR-0012)                 | any front can plug in                               | —                         |
| A ready binary and an importable Go package (ADR-0014)                | applications built from business components in Go   | —                         |
| Able one day to replace MyPortfolio's backend (ADR-0012)              | a real and demanding case to measure against        | review of step 4          |
| The pilot is a notes application, some notes published                | small, real, tests drafts, rights and public access | review of step 4          |
| The admin in Vue 3 and DaisyUI, existing components reused (ADR-0013) | the table, forms and map already exist              | —                         |
| One roadmap step, one branch, opened by its questions                 | asked by the user                                   | —                         |
| No module before an instance is online (kept by the user)               | the engine must not eat the applications' time      | review of step 4          |
| A first application, step 5, comes right after step 4; the map and the geographic services wait for it | chosen by the user: the engine is proved by a real use first | review of step 5 |
| A layer is a table with a geometry field, nothing more                | asked by the user: one notion, the same rights      | —                         |
| The front handles the editing of geometries, the engine only stores them | asked by the user: the difficulties of drawing stay out of the core | — |
| SQLite keeps everything; DuckDB, always there, reads what Amer gives it, in real time and without a copy (ADR-0039) | asked by the user: one place for the data, which must not take room twice; measured | — |
| For the owner first, not other developers (default, not contested)    | no public documentation nor support to carry        | later                     |
| One instance and one database per project                             | failures isolated                                   | step 4                    |
| Tables, rules and channels set in the admin, kept in files            | start without code, without losing the history      | —                         |
| Go, without PocketBase (kept at the review of step 1)                 | an engine of one's own; the storage holds           | review of step 4, compared |
| SQLite for the core                                                   | one file, no server                                 | phase E                   |
| SQLite remains the default; PostgreSQL with PostGIS is an optional primary backend (ADR-0041) | a project may need a PostgreSQL store and spatial indexing | on demand |
| PostgreSQL/PostGIS stays on demand; the current SQLite benchmark does not establish a write-throughput need (ADR-0041) | on Linux ARM64, distinct creates with a 500-character body measured 1,031 writes/s at 1 client, 6,068 at 16 and 20,747 at 100; mean commit groups were 1, 8 and 50 | a representative workload exceeds SQLite's target |
| Use the existing direct-store write benchmark as a synthetic SQLite baseline, not as evidence to schedule PostgreSQL | `mise run bench` runs `Benchmark_Store_Write` in `internal/store/bench_test.go`: direct `Store.Write` calls, distinct record creates, no HTTP, same-record updates or PostgreSQL comparison | a representative project workload is measured |
| Reading without an account                                            | no forced registration                              | —                         |
| Identity by OIDC, Pocket ID or Zitadel                                | no password nor passkey to code                     | —                         |
| Editing on a map                                                      | manage data without SQL                             | step 6                    |
| DuckDB remains responsible for files, analyses and tiles; PostGIS is part of the optional PostgreSQL backend (ADR-0041) | PostgreSQL/PostGIS is an alternative store, not a separate core module | — |
| Offline use on demand; steps 9 and 10 are withdrawn                   | no field application in view; it is the hardest part | a real need              |
| An MCP server on demand, no embedded model; step 8 is withdrawn       | no use for it today; nothing depends on it          | a real need               |
| Every step delivers a back and a front                                | asked by the user                                   | —                         |
| The Go package: start an instance, function routes, write hooks, components (ADR-0014) | each exported name is a promise    | on a real need            |
| A component brings its own tables, in SQL files of the program (ADR-0023) | plugged in, it works                                | —                         |
| The driver of SQLite without cgo, one database, `FULL`, grouped commits (ADR-0016)  | measured: cgo gains 6 % at 100 clients              | —                         |
| One process, one port, one binary (ADR-0015)                          | simple to start and to develop                      | —                         |
| The write target: 2 000 a second with 16 clients (`engine.md` §10)     | a third of what was measured, for a small server    | on the reference machine  |
| TLS and the proxy belong to each deployment, no `Caddyfile` here      | asked by the user                                   | —                         |
| Existing components copied one by one, never imported (ADR-0013)      | Amer stays standalone                               | —                         |
| The built admin is made at publication, on a tag apart from `main` (ADR-0018) | a repository without generated code         | —                         |
| Tables changed in the running instance, production included, kept in the database alone: no file, no history (ADR-0023) | asked by the user; the way back is a backup | — |
| The type of an existing field is changed in the admin too             | asked by the user: a common need                   | —                         |
| The administrator signs in by `goauth`, simulated in development (ADR-0019) | asked by the user, as on MyPortfolio          | —                         |
| A closed list of rules: `public` with a filter and its fields, `roles` | a language is long to secure                    | —                         |
| A change of a table never copies the database                         | asked by the user; the transaction covers an error  | —                         |
| Backups: `go-pkg/backup` adapted, not rewritten nor imported          | asked by the user; it exists and is tested          | step 4                    |
| No visibility by reach, no share link                                | no application needs them yet                       | on a real need            |
| A new table is served once switched on                                | no exposure by oversight                            | —                         |
| No token for programs                                                 | refused by the user: nothing uses one               | —                         |
| Constraints checked by Amer, every problem at once                    | a form shows them together                          | —                         |
| Lists of relations in a link table, deletes done by Amer              | integrity, hooks and versions kept                  | —                         |
| Several writes in one request; relations included one level deep      | a note and its tags, written and read together      | on a real need            |
| The tables' API described from the schema (ADR-0022)                  | a table made at run time has no comment             | —                         |
| `amer gen`: one TypeScript file, types and client                     | no package to publish                               | —                         |
| Rate limits left to production                                        | they depend on the proxy                            | step 4                    |
| `web-platform`'s fields, lists, dialogs and pager taken now, not its table | no dependency added                            | step 4                    |
| The pilot's front in `../amer-notes`, a repository of its own         | Amer provides no application                        | —                         |
| The step of the search and the import is withdrawn: filter and sort in the admin join step 4; full-text search, CSV and a cell changed in place wait | asked by the user: optional, nothing depends on them | on a real need |
| Files on the disk, beside the database, not in it                     | the base stays small, a large file is streamed      | —                         |
| The admin confirms a change only when it takes something away          | asked by the user                                   | —                         |
| The foreign keys are drawn between the cards of the tables, without a graph library | asked by the user; the cards place themselves | on a real need: places kept |
| A table is renamed with its address in the API, the former one not kept | one name per table; the admin says it before | on a real need |
| Every screen is responsive, and the colour of a button says what it does | asked by the user | — |
| The current WFS, OGC API Features, is part of step 7; WFS 2.0 is not  | asked by the user                                   | —                         |
| Rights by the provider's roles, table by table, `read` or `write` (ADR-0024) | asked by the user: people and roles are managed at the provider | on a real need |
| No account, scope, member nor invitation in Amer                      | asked by the user, after a first plan with them     | on a real need            |
| One provider per application                                          | asked by the user: applications isolated            | —                         |
| No other way in when the provider is down; the instance still runs (ADR-0026) | asked by the user                           | —                         |
| A WebSocket, with `coder/websocket` (ADR-0025), telling only that a table changed | asked by the user; the API alone applies the rights | offline use |
| A project sends its own messages from Go, on channels it declares     | asked by the user                                   | —                         |
| Access withdrawn at the provider cut within 15 seconds, 30 for a role  | the provider is not asked at every request          | —                         |
| The repository of the notes application is not touched before step 5 | asked by the user: Amer comes first | review of step 4 |
| A project in Go has its own addresses, outside `/api/`, and is told who calls (ADR-0027) | asked by the user: Amer is the base of other Go backends | — |
| Who may call a function is set in the admin: the administrator, roles, users, anyone | one place for every access; the roles are those of the provider | on a real need |
| Of two addresses of a project, the more precise serves; without one, the start stops | asked by the user: the rule of Go | — |
| A write that has a hook fails when the provider cannot say who writes | asked by the user: a hook is never misled on the author | — |
| A project reads the sign-in's settings by `amer.AuthFromEnv` | asked by the user: the variables are named in one place | — |
| A neutral example project, tested with the rest                       | the Go package is proved from outside               | —                         |
| What a change of the rules opens, shown before it is saved           | asked by the user: no exposure by oversight         | once step 3 is merged     |
| A history of the records, to see and undo; not of the tables          | asked by the user: a backup takes the whole base back for one mistake | put off, when the user asks |
| Long works followed and protected calls to other servers join the questions of step 4 | asked by the user: MyPortfolio and GTFS Viewer both need them | step 4 |
| The answer of a function kept until its data change                   | asked by the user: heavy readings asked again and again | end of step 6         |
| A file is a record the fields point at, reusable, opened by who reads one of them; a private one never by a visitor (ADR-0028) | chosen by the user | — |
| A field holds one file, or an ordered list of them                   | chosen by the user, as the relations                | —                         |
| A link to a page or a video is a file record without a content (ADR-0028) | chosen by the user: a gallery mixes photos and videos | —                    |
| Images reduced to three widths, with `golang.org/x/image`             | chosen by the user: the weight of the pages         | —                         |
| A file is 50 MiB at most, a setting                                   | chosen by the user                                  | —                         |
| A day of data may be lost: an archive a night, no replication (ADR-0029) | chosen by the user: nothing more to install      | a real need               |
| The archives on the disk, and copied encrypted to an S3 storage when one is set (ADR-0029) | chosen by the user: both | — |
| The S3 storage spoken to and the archives encrypted without a library (ADR-0030) | four operations do not justify tens of dependencies | — |
| Seven nights kept and four weeks, the pinned ones apart               | chosen by the user                                  | —                         |
| A restore from the admin or a command, after an archive of what is in place | chosen by the user                            | —                         |
| Jobs declared in Go, followed in the admin; no address called on a schedule | chosen by the user                            | on a real need            |
| Choosing a file already sent is offered only when one could go in the field | asked by the user: a window with nothing to choose has no reason to exist | — |
| Protected calls to other servers in the public package               | chosen by the user                                  | —                         |
| The front of a project served by Amer, the head of a page completed in Go | chosen by the user: one deployment              | —                         |
| Rate limits by Amer, the visitor's address believed from a declared proxy alone | chosen by the user                        | —                         |
| Going online leaves step 4: the user does it alone, when they choose | asked by the user | — |
| The first instance goes on the user's server, behind their Caddy | chosen by the user                       | —                         |
| The size of a file, the hour of the archive and the limit of requests are set in the administration, no longer in the environment (ADR-0031) | asked by the user | — |
| Step 4 opens with the files, the instance online comes last           | chosen by the user                                  | —                         |
| The administration redrawn with an identity of its own, the seamark; its main actions named in words (ADR-0032) | asked by the user, even at the cost of redoing everything | — |
| The archives are made every so many days, always at an hour chosen, two settings; none is made more often than each day, so what is kept does not change | asked by the user | an archive each day no longer enough |
| A list of choices is a type of the administration, a text with allowed values for the engine; it belongs to its field | asked by the user | a list shared by several tables, or with labels: a table of its own does it today |
| What the engine can change, a screen changes: a foreign key is made of a field in place, and the reverse | asked by the user: all is done from the administration | — |
| The versions of the API are several contracts over the same tables, not copies of them, and come after the migrations, before the first application (step 4 ter) | chosen by the user: an API is versioned, and data are not kept twice | — |
| Amer supports migrations, given to it by the application that imports it and written by the administration in development (step 4 bis); ADR-0023 is taken back then | asked by the user: Amer lives inside another application, whose updates must carry the structure and the data | — |
| The diagram is arranged by hand, its places kept in the instance, and a table is changed in a panel beside it, before the end of step 4; no notes, colours, groups nor several diagrams | asked by the user | — |
| The proposals of steps 4 bis and 4 ter are accepted as written in their tables | answered by the user | what the build shows |
| A demonstration, a library of five related tables, is loaded on an empty instance by an option at the start, without a button, before step 4 ter; the engine's rule of naming no application takes this one exception | asked by the user, who accepted the exception | — |
| The type of a field, or the table it points at, cannot change while a version of the API serves it, as it cannot be deleted; a new field enters no version by itself; the versions travel with the migrations (ADR-0034) | answered by the user | — |
| There is always a current version, `v1` from the first day, following the tables; going to `v2` freezes `v1` at the same address. `/api` is the current one | asked by the user: a front already installed keeps its address | — |
| The former versions of the API are retired several at once, deprecated then deleted, never by themselves | asked by the user | a date after which a version stops |
| All the addresses of Amer, `/api`, `/ws` and `/admin/`, may be put under one prefix, `/amer` for instance, chosen at the start; the rest stays with the application, a function under the prefix being refused at the start. Built right after step 4 ter | asked by the user: an application that imports Amer has an `/api` of its own | none by default |
| Several APIs in one instance, each with its tables and its own versions, `/amer/shop/api/v1` beside `/amer/api/v1`, right after the prefix (step 4 quater). The rights stay on the table, the same in each; a new table enters the main one alone | asked by the user, the last two proposed and kept | — |
| A named API can be renamed: its former addresses stop at once, which the confirmation says with the last use | asked by the user | — |
| The main API says too what it allows on each table, everything at first; the administration is not bound by it | asked by the user | — |
| A named API says what it allows on each table, read, create, change or delete, besides the rights, which stay read or write by role; the page gives every address of an API, to copy | asked by the user | rights split by operation, for the roles, if one is needed |
| The records are at `/api/table/{table}`, no longer `/api/t/{table}` | asked by the user: `t` does not say what it is | — |
| The first application, step 5, is the notes (`pilot.md`) | they are small, MyPortfolio is demanding and already in use | MyPortfolio, later |
| What the notes met is fixed in Amer: a front not built yet only warns in development, the client is made from the migrations alone, `amer.OptionsFromEnv` reads what the ready binary does | asked by the user | — |
| A list is searched by words in all its texts, `search`, reading the records as `contains` does, and folding the capitals alone | asked by the user; the need is met without an index to keep, to migrate and to restore | an index, once a table is too large; the accents |
| Step 5 is done: every screen of the notes exists, over a published version of Amer; what their use shows is fixed on a branch of its own | decided by the user | — |
| Amer builds no container image (ADR-0036) | asked by the user: it is imported as a Go package | — |
| A geometry is a type of field of the core, kept and served in the projection of its data, never converted by the engine (ADR-0037) | asked by the user: the projection of the data decides, and Amer is not a map application | — |
| Points, lines and polygons drawn from the start, holes and multiples included | chosen by the user: the owner's editor does them all | — |
| Shared borders follow each other when the user switches it on, in the admin alone | asked by the user, as in darow | — |
| Tables of millions of geometries: the map shows them all at every zoom, by vector tiles, made in step 6 | asked by the user: 2 000 records are not enough | — |
| MapLibre and `proj4` added to the admin, loaded with a map alone | agreed by the user: the first does the map, the second the projections it does not know | — |
| The background of the maps is a setting, among free providers, the one outside address the admin reaches | asked by the user | — |
| Reading by rectangle alone; no `near`, `within` nor import of a file | chosen by the user | on a real need |
| The icons take a hue by family, the yellow and the red kept for what they mean | asked by the user: all grey, they were not told apart | — |
| The administration has its documentation, beside each page in a panel at the right and gathered in a page; written once, without a guided tour | asked by the user: it is read where the question arises | — |
| The length, the area and the perimeter of one geometry are shown in the admin, in a small panel opened on request, computed by DuckDB and never stored | asked by the user | lists sorted by them, on a real need |
| No SpatiaLite: the index of SQLite, R*Tree, is enough to read by rectangle | the driver of SQLite stays in pure Go; DuckDB does the rest | a need for exact geometry in SQL |
| WKT is a way in and out, never what is kept: pasted and copied in the admin, read from the API by `geometry=wkt`; a write to the API takes GeoJSON alone | asked by the user; one format kept | a program that writes WKT |
| A geometry field may hold a collection too, a fourth `shape`, drawn on the map with the tools of the three others; the names and the forms are those of GeoJSON (RFC 7946) and of the OGC | asked by the user: the conventions are followed | — |
| An altitude is taken, kept and served, as GeoJSON lets it; neither the reading by rectangle nor the map uses it | asked by the user | — |
| A Parquet or a CSV held by a file field is read by DuckDB where it is, as a table in read only, first thing of step 7; making a table of it comes right after | asked by the user: nothing is copied, the rights are those of the file | — |
| Step 7 goes in five parts, each merged before the next: data files, a table made of one, DuckDB for the functions in Go, tiles and projection, OGC API Features | asked by the user, after the size step 6 took | — |
| Data files: Parquet, GeoParquet and CSV, up to about 1 GB, read by the API and the admin by who may open the file | asked by the user | JSON, when a file asks for it |
| The types of a CSV are found, then corrected by who may change the file; a value that does not fit is given empty, and counted before | asked by the user | — |
| « Convertir en table » tells the rows refused, why and with examples, before copying; the user then leaves them out or gives up | asked by the user | — |
| A table is also made from the page of the tables, by « Importer un fichier », within part 2; the file sent serves the import alone and is removed after a day | asked by the user: a record was needed first | — |
| The APIs are also seen as a tree, read only, built with step 7 (`admin.md` §A10) | asked by the user: to see at a glance where one stands | — |
| It copies 1 000 000 rows at most, by batches, the other writes going between two | asked by the user; measured: 50 seconds and 300 MB for 8 fields, the other writes waiting 50 ms, 200 at worst | a real file larger |
| The demonstration has no test of its data, only of what protects an instance: it loads on an empty one alone, and a failure leaves nothing | asked by the user: it is throwaway data | — |
| The tiles have a limit of requests by address of their own, wider than that of the API (1 200 a minute to start from, to be measured), and a caller takes one place of making at a time when others wait | asked by the user: the tiles of a public table are public | — |
| OGC API Features serves what is public, and nothing else: no key, the cookie stays the only way in | asked by the user: no private data to open in QGIS for now | private data to open in QGIS or in another program, or writing from there: an access key made in the admin, read only at first, bound to a role, with an end date, shown once, removed at any time |
| No Parquet copy of a large CSV is kept | measured over 1 GB: seven seconds the first time, then about a second for a page or a filter, a few for a sort | a CSV really too slow |
| A CSV that is not in UTF-8 has a UTF-8 version in the cache, which may be deleted at any time | what Excel writes in French holds `€` and `’`, and the extension of DuckDB that reads it weighs 336 MB | — |
| A function in Go gives DuckDB records, data files, or both; no ready-made `near` in the API | asked by the user; a function published is a promise | an application on the ready binary that needs the nearest |
| The tiles open to who reads the table, without a setting, and carry the fields asked among those one may read | asked by the user | — |
| A geometry is read in the projection asked by `srid=`, converted on the fly and never stored; a write stays in that of the field | asked by the user | — |
| Import and export of the common geographic formats are part of step 7, before the notes | the user finds them essential; with OGC API Features, they are what their former server of geographic tables does and Amer does not | — |
| Who reads a table exports it, without a setting, under a limit of its own | chosen by the user: they already read it page by page | — |
| FlatGeobuf is not imported | decided by the user: a damaged one crashes DuckDB, hence the instance | DuckDB reads damaged ones without crashing |
| A Shapefile is imported from a `.zip`; one layer is chosen by import; the geographic formats are imported only, never read in place | chosen by the user | a GeoPackage of many layers to import often |
| Step 8 comes before part 5 of step 7, OGC API Features | decided by the user: the notes do not use it, and show sooner what Amer lacks | — |
| OGC API Features is read only first; writing is wanted if it can be done | asked by the user | once the read part is in place |
| darow and GeoAPI stay apart: Amer is a tool of its own | asked by the user | — |
| Queries written in the administration and served by the API come after step 7; the history of the records waits | chosen by the user | the opening of the step |
| The notes take up every feature of Amer but OGC API Features, each by a screen or an option (`../notes/FEATURES.md`), those of little daily use kept apart | asked by the user: it proves that Amer works in a real application | — |
| The application of step 8 is `../notes`, a Go program with its front; `../amer-notes` was a first sketch | it imports Amer as any project does | — |
| It is written from the session of Amer, on a branch of its own repository, neither merged nor pushed without being asked; the other repositories of the owner stay read only | allowed by the user, for this step | the end of the step |
| The tiles have 1 GB of memory and four places of making, shared between all | asked by the user; measured on 35 000 detailed outlines: with 512 MB, two callers at once made tiles fail, and 2 GB is no faster | they become adjustable (Later) |
