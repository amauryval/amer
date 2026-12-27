# Roadmap

The order in which Amer is built. The notes application (`pilot.md`) runs in production from step 4,
before the map and offline use. Where this order and another spec differ, this one wins.

## A step

One step is one branch, and it opens with questions: no code is written before the answers. `CLAUDE.md`
(Workflow) gives how it runs. In short:

1. **Challenge**: read the specs and the code of the step again; each choice is kept, simplified, cut
   or moved.
2. **Questions**: put to the user, each with what is at stake and a proposal. The tables below are the
   starting point, completed by what the previous steps taught and by `portfolio.md`.
3. **Decision**: the answer goes to the journal below, or to a record when it is hard to undo, and the
   spec is corrected before the code.
4. **Build**: the least that serves the pilot, back and front.
5. **Review**: the exit criterion is tested, no finding is left open (`findings.md`), then what follows is
   revised. A step may disappear.

| Step | Subject                           | Phase                  | State                    |
| ---- | --------------------------------- | ---------------------- | ------------------------ |
| 0    | framing                           | A, foundation          | done                     |
| 1    | storage, the admin's shell        | A                      | done                     |
| 2    | minimal admin, rules, API         | A                      | done                     |
| 3    | identity, real time               | B, first app online    | questions answered       |
| 4    | files, production                 | B                      |                          |
| 5    | find and correct the data         | C, data tools          |                          |
| 6    | geometries, map                   | C                      |                          |
| 7    | geographic services, DuckDB       | C                      |                          |
| —    | on demand (Later, below)          | D                      | nothing scheduled        |

**Every step has a back and a front.** A step delivers what the engine gains and the screen that shows
it, in the admin or in the pilot; neither is put off to a later step. The front named below for the
steps to come is a starting point, like their questions.

| Step | Front                                                                                          |
| ---- | ---------------------------------------------------------------------------------------------- |
| 1    | the admin's shell, the state of the instance                                                   |
| 2    | tables, rules and channels in the admin; the pilot's published notes                           |
| 3    | accounts and scopes in the admin; the pilot's own and shared notes, refreshed live             |
| 4    | files, backups and tasks in the admin; the pilot's attachments                                 |
| 5    | search, filters, import and export in the admin; the pilot's search                            |
| 6    | the map in the admin                                                                           |
| 7    | the layers and their services in the admin, with a preview                                     |

Phase C may change order.

## Step 1 — storage

- **Back:** open SQLite, write, read; the command `serve`; the Go package's first
  shape (`engine.md` §2 to §4.3). The code built on the platform's library is replaced.
- **Front:** the toolchain of `web/`, the admin's shell at `/_/` and one page, the state of the instance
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

- **Back:** the accounts, the scopes with their members, roles and invitations, the rules of the accounts, `/ws` with the
  signals and the messages of a project (`engine.md` §5.3, §6.5, §6.6, §7).
- **Front:** in the admin, the accounts, the scopes, the rules and the real time of each table (`admin.md` §A3); in the
  pilot, one's own notes and those of a shared space, refreshed live (`pilot.md` §N1).

Its questions are answered in the journal below.

**Exit:** sign-in, immediate revocation and a provider out of reach tested; in the pilot, two accounts share a space,
each sees the other's change without reloading, and neither reads the other's own notes.

## Step 4 — files and production

Files, scheduled tasks, backup, restore, deployment. The pilot goes online here.

The backup and restore are those of the owner's `go-pkg/backup` and of its admin page, adapted into Amer
(ADR-0011): archives scheduled and on demand, pinned, renamed, downloaded, checked and restored. They take the
place of the copy made before a component's files are applied at a start.

To challenge: a replication tool for SQLite copies the database alone, the files need their own
backup, consistent with it; "one binary" no longer quite holds with a replication process and an OIDC
provider beside it.

| Question                                                  | At stake                                                    | Proposal                                                                  |
| --------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------- |
| Are the files on disk also copied to an S3 storage?       | a lost server loses them with it                            | yes, with the archives                                                    |
| How much data may be lost, and how long may it be down?   | sets the kind and cost of the backup                        | a few seconds of data, one hour down                                      |
| What is believed of the proxy in front?                   | the visitor's IP for the rate limits, HTTPS for the cookie  | only a proxy declared by its address                                      |
| Is a replication tool added beside the archives?          | the archives lose what was written since the last one      | decided from the answer above                                             |
| Is the front served by Amer or by the proxy?              | one deployment against separate updates                     | by Amer                                                                   |
| Are image sizes and thumbnails needed?                    | weight of the pages, an image processing dependency         | yes, in the engine, for the uploaded images; the library agreed first     |
| How is a file chosen in a form of the admin?              | one file used by several records, or sent again each time   | a picker with a preview: an existing file, or a new one sent there        |
| How does a project run regular work?                      | Amer must know nothing of the business                      | a generic scheduler calling a Go function or an external address          |

**Exit:** the pilot is online, and a complete restore on a blank machine has succeeded.

## Step 5 — find and correct the data

In the admin: search in full text (also in the API), filter, and import or export CSV, first. A cell of the list is then
changed in place for the simple fields only (text, number, boolean, date, choice); the rest stays in the form of step 2.

| Question                                            | At stake                                                    | Proposal                                                                     |
| --------------------------------------------------- | ----------------------------------------------------------- | ---------------------------------------------------------------------------- |
| Who uses it: you alone, or non-technical people?    | ergonomics, wording, safeguards                             | you alone at first                                                           |
| Must a change be undoable?                          | the audit would keep old values, so personal data           | a readable history, kept a limited time, no automatic undo                   |
| What does an import do of a record already there?   | duplicates, or values overwritten                           | matched by `id`, updated; without one, created; a trial run counts both      |

**Exit:** a week of running the pilot without touching SQL.

## Step 6 — geometries and map

Store and search geometries, produce tiles, draw with the owner's existing map components.

To challenge: two tile engines are planned, one may be enough. The owner's existing servers already
serve geographic data: darow (tables of DuckDB, tiles, OGC API Features) and GeoAPI.

| Question                                    | At stake                                                | Proposal                                                                     |
| ------------------------------------------- | ------------------------------------------------------- | ---------------------------------------------------------------------------- |
| How many objects per layer, and how large?  | whether SQLite is enough                                | measure on a real layer of yours                                             |
| Are exact areas and distances needed?       | in France this often means Lambert-93                   | WGS 84 stored; Lambert-93 on import, export and for measures                 |
| Which geometries to edit first?             | polygons bring holes, multiples and self-intersections  | points, then lines, then simple polygons                                     |
| Must shared borders stay joined?            | that is topology, a work of its own                     | snapping only, topology out of scope                                         |

**Exit:** a real layer shown, changed and read again without alteration.

## Step 7 — geographic services and DuckDB

Publish the layers as vector tiles and OGC API Features, then plug DuckDB.

To challenge: darow and GeoAPI exist, absorbing them makes Amer heavier, keeping them apart makes
several servers to maintain; the write part of OGC API
Features is still a draft at the end of 2026.

| Question                                                   | At stake                                            | Proposal                                                    |
| ---------------------------------------------------------- | --------------------------------------------------- | ----------------------------------------------------------- |
| Do darow or GeoAPI become a module of Amer?                | one code and the same rights, or a lighter binary   | to be asked with both in front of us; darow is left alone until then |
| Which software will read these services?                   | no client, no service to write                      | QGIS, read-only first                                       |
| Will you really change data from QGIS?                     | writing brings conflicts and rights                 | no, as long as Amer's editor is enough                      |
| How often do the layers change?                            | tiles on demand or computed ahead                   | planned refresh, with a cache                               |

**Exit:** the same layer opens in a web map and in QGIS, with the same rights.

## Later

- **MyPortfolio's backend replaced by Amer.** Amer must become able to (`portfolio.md`). When and how is
  asked at the review of step 4, never before; until then MyPortfolio is not touched.

After step 7, nothing is scheduled. A subject below enters the roadmap when an application calls for it
or a limit has been measured.

| Module                          | Triggered by                                            | Question to settle                                 |
| ------------------------------- | ------------------------------------------------------- | -------------------------------------------------- |
| Offline use (`sync.md`)         | an application that must work without a network         | the questions of `sync.md` §S11                    |
| MCP server (`modules.md` §M4)   | three real sentences one would say to an assistant      | how is an assistant let in, without a token?       |
| Live presence                   | several people on one screen                            | is seeing who is there enough?                     |
| CRDT                            | a text written by several people at once                | would a lock per record not do?                    |
| PostGIS                         | topology, routing or an existing base                   | a read-only source, or editable data?              |
| Separate ingestion database     | the single writer saturated, measured                   | how long is it kept?                               |
| PostgreSQL as a second engine   | a server outage has become unacceptable                 | would restoring faster not do?                     |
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
| No module before the pilot is online (default, not contested)          | the engine must not eat the applications' time      | review of step 4          |
| For the owner first, not other developers (default, not contested)    | no public documentation nor support to carry        | later                     |
| One instance and one database per project                             | failures isolated                                   | step 4                    |
| Tables, rules and channels set in the admin, kept in files            | start without code, without losing the history      | —                         |
| Go, without PocketBase (kept at the review of step 1)                 | an engine of one's own; the storage holds           | review of step 4, compared |
| SQLite for the core                                                   | one file, no server                                 | phase E                   |
| Read rights by scope                                                  | simpler synchronisation                             | —                         |
| Reading without an account                                            | no forced registration                              | —                         |
| Identity by OIDC, Pocket ID or Zitadel                                | no password nor passkey to code                     | —                         |
| Editing as a table and on a map                                       | manage data without SQL                             | steps 5 and 6             |
| DuckDB before PostGIS                                                 | embedded, existing code to draw from                | step 7                    |
| Offline use on demand; steps 9 and 10 are withdrawn                   | no field application in view; it is the hardest part | a real need              |
| An MCP server on demand, no embedded model; step 8 is withdrawn       | no use for it today; nothing depends on it          | a real need               |
| Every step delivers a back and a front                                | asked by the user                                   | —                         |
| The Go package: start an instance, function routes, write hooks, components (ADR-0014) | each exported name is a promise    | on a real need            |
| A component brings its own tables, in SQL files of the program (ADR-0023) | plugged in, it works                                | —                         |
| SQLite without cgo, one database, `FULL`, grouped commits (ADR-0016)  | measured: cgo gains 6 % at 100 clients              | —                         |
| One process, one port, one binary (ADR-0015)                          | simple to start and to develop                      | —                         |
| The write target: 2 000 a second with 16 clients (`engine.md` §10)     | a third of what was measured, for a small server    | on the reference machine  |
| TLS and the proxy belong to each deployment, no `Caddyfile` here      | asked by the user                                   | —                         |
| Existing components copied one by one, never imported (ADR-0013)      | Amer stays standalone                               | —                         |
| The built admin is made at publication, on a tag apart from `main` (ADR-0018) | a repository without generated code         | —                         |
| Tables changed in the running instance, production included, kept in the database alone: no file, no history (ADR-0023) | asked by the user; the way back is a backup | — |
| The type of an existing field is changed in the admin too             | asked by the user: a common need                   | —                         |
| The administrator signs in by `goauth`, simulated in development (ADR-0019) | asked by the user, as on MyPortfolio          | —                         |
| A closed list of rules: `public` with a filter and its fields, `accounts` | a language is long to secure                    | —                         |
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
| `web-platform`'s fields, lists, dialogs and pager taken now, not its table | no dependency added                            | step 5                    |
| The pilot's front in `../amer-notes`, a repository of its own         | Amer provides no application                        | —                         |
| Step 5 is finding and correcting, not a spreadsheet: search, filters and CSV first | relations and long texts do not edit in a cell      | step 5                    |
| Files on the disk, beside the database, not in it                     | the base stays small, a large file is streamed      | —                         |
| The admin confirms a change only when it takes something away          | asked by the user                                   | —                         |
| The foreign keys are drawn between the cards of the tables, without a graph library | asked by the user; the cards place themselves | on a real need: places kept |
| A table is renamed with its address in the API, the former one not kept | one name per table; the admin says it before | on a real need |
| Every screen is responsive, and the colour of a button says what it does | asked by the user | — |
| The current WFS, OGC API Features, is part of step 7; WFS 2.0 is not  | asked by the user                                   | —                         |
| Scopes, members, three fixed roles and invitations at step 3; one mechanism for one's own and the shared records (ADR-0024) | asked by the user | — |
| An account may nothing, read all, or manage the records of its scopes, table by table | asked by the user | on a real need |
| The administrator alone creates a shared scope; its owner invites by a link used once | asked by the user; no e-mail is sent | — |
| A relation stays inside a scope; a record moves when one writes in both | nothing leaks from a scope to another | — |
| Whoever the provider lets in has an account; its name and e-mail are kept | asked by the user | — |
| The records of a deleted account are read by the administrator alone, the published ones included; those of a shared scope stay | asked by the user | — |
| Records already there have no scope until the administrator gives them one | nothing is opened by oversight | — |
| One provider per application                                          | asked by the user: applications isolated            | —                         |
| No other way in when the provider is down; the instance still runs (ADR-0026) | asked by the user                           | —                         |
| A read is a visitor's and a write the account's unless it says otherwise, the administrator's included | a front never shows everything by oversight | — |
| A WebSocket, with `coder/websocket` (ADR-0025), telling only that a table changed | asked by the user; the API alone applies the rights | offline use |
| A project sends its own messages from Go, on channels it declares     | asked by the user                                   | —                         |
| Access cut at once in Amer, within 15 seconds from the provider, 30 for a role | the provider is not asked at every request | — |
| Step 3 may change `../amer-notes`, on a branch of its own              | asked by the user                                   | end of step 3             |
