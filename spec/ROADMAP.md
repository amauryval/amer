# Roadmap

The order in which Amer is built. The notes application (`pilot.md`) runs in production from step 4,
before the map, MCP and offline use. Where this order and another spec differ, this one wins.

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
| 2    | minimal admin, rules, API         | A                      | under way                |
| 3    | identity, real time               | B, first app online    |                          |
| 4    | files, production                 | B                      |                          |
| 5    | data as a table                   | C, data tools          |                          |
| 6    | geometries, map                   | C                      |                          |
| 7    | geographic services, DuckDB       | C                      |                          |
| 8    | MCP server                        | C                      |                          |
| 9    | synchronisation, server side      | D, offline             | only if an app needs it  |
| 10   | offline SDK                       | D                      | only if an app needs it  |
| 11 + | on demand                         | E                      | nothing scheduled        |

**Every step has a back and a front.** A step delivers what the engine gains and the screen that shows
it, in the admin or in the pilot; neither is put off to a later step. The front named below for the
steps to come is a starting point, like their questions.

| Step | Front                                                                                          |
| ---- | ---------------------------------------------------------------------------------------------- |
| 1    | the admin's shell, the state of the instance                                                   |
| 2    | tables, rules and channels in the admin; the pilot's published notes                           |
| 3    | accounts and scopes in the admin; the pilot's own notes, refreshed live             |
| 4    | files, backups and tasks in the admin; the pilot's attachments                                 |
| 5    | the data table in the admin; the pilot's search                                                |
| 6    | the map in the admin                                                                           |
| 7    | the layers and their services in the admin, with a preview                                     |
| 8    | the MCP channel in the admin: what is open to it, what an assistant did                        |
| 9    | the offline channel in the admin: its clients, their delay, their conflicts                    |
| 10   | the field application: its waiting entries, its conflicts                                      |

Phase C may change order, and phase D pass before it if a field application comes first.

## Step 1 — storage

- **Back:** open SQLite, write, read, migrate; the commands `serve` and `migrate`; the Go package's first
  shape (`engine.md` §2 to §4.3). The code built on the platform's library is replaced.
- **Front:** the toolchain of `web/`, the admin's shell at `/_/` and one page, the state of the instance
  (`admin.md` §A1).

Its questions are answered in the journal below.

**Exit:** the process killed during writes loses no confirmed write; the benchmark is in the repository;
the admin, opened from the binary, shows the version, the state of the storage and the migrations.

## Step 2 — minimal admin, rules, API

Create tables and rules in the admin, choose what is served, find it at once in the REST API, with
generated TypeScript types. The administrator signs in through a provider, simulated in
development.

Its questions are answered in the journal below.

**Exit:** a table created then switched on in the admin answers in the API without a restart, every
forbidden action has its test, and the pilot shows its data from the API.

## Step 3 — identity and real time

The accounts of a project's users, their roles, then a front subscribed to changes. The administrator's sign-in is
that of step 2.

To challenge: delegating identity adds a second service to host and back up, for a pilot that may have
one account; if the provider falls, the administration is out of reach.

| Question                                               | At stake                                               | Proposal                                                       |
| ------------------------------------------------------ | ------------------------------------------------------ | -------------------------------------------------------------- |
| One provider for all your apps, or one per app?        | single sign-on against isolation                       | one for your personal apps, declared in each                   |
| How to get in when the provider is down?               | being locked out                                       | to be asked again: a one-time link was refused at step 2       |
| Does every table have a scope?                         | optional, a migration before syncing; compulsory, heavier | compulsory internally, with an invisible `default`          |
| Is a record public because another one reaches it?     | MyPortfolio's published profile (`portfolio.md` §P3)   | once a real application needs it                               |
| Fixed roles, or defined by each app?                   | free roles complicate the rules and the editor         | three fixed roles: reader, editor, owner                       |
| What becomes of a deleted account's content?           | privacy law, and broken relations                      | account made anonymous, content kept unless asked otherwise    |
| What does a front subscribed to a table receive?       | sending the record means checking each subscriber      | a bare signal, the front reads again through the API           |
| May a project send its own messages on `/ws`?           | progress of a task, a chat; more names to promise in Go | yes, from Go, on a channel it names and whose readers it declares |
| Share links: in the engine, and in this step?          | MyPortfolio's two modules use them                     | in the engine, once a real application needs them              |

**Exit:** sign-in, immediate revocation and emergency access tested.

## Step 4 — files and production

Files, scheduled tasks, backup, restore, deployment. The pilot goes online here.

The backup and restore are those of the owner's `go-pkg/backup` and of its admin page, adapted into Amer
(ADR-0011): archives scheduled and on demand, pinned, renamed, downloaded, checked and restored. They take the
place of the copy made before the migrations of a start.

To challenge: a replication tool for SQLite copies the database alone, the files need their own
backup, consistent with it; "one binary" no longer quite holds with a replication process and an OIDC
provider beside it.

| Question                                                  | At stake                                                    | Proposal                                                                  |
| --------------------------------------------------------- | ----------------------------------------------------------- | ------------------------------------------------------------------------- |
| Files on disk or in S3?                                   | the disk is simple, S3 eases backup and moving servers      | the disk, copied to an S3 storage                                         |
| How much data may be lost, and how long may it be down?   | sets the kind and cost of the backup                        | a few seconds of data, one hour down                                      |
| What is believed of the proxy in front?                   | the visitor's IP for the rate limits, HTTPS for the cookie  | only a proxy declared by its address                                      |
| Is a replication tool added beside the archives?          | the archives lose what was written since the last one      | decided from the answer above                                             |
| Is the front served by Amer or by the proxy?              | one deployment against separate updates                     | by Amer                                                                   |
| Are image sizes and thumbnails needed?                    | weight of the pages, an image processing dependency         | only if the pilot needs them                                              |
| How does a project run regular work?                      | Amer must know nothing of the business                      | a generic scheduler calling a Go function or an external address          |

**Exit:** the pilot is online, and a complete restore on a blank machine has succeeded.

## Step 5 — data as a table

Browse, filter, search in full text (also in the API), change, import and export from `/_/`.

To challenge: what does the pilot in production really lack, editing in place or good forms?

| Question                                            | At stake                                                    | Proposal                                                                     |
| --------------------------------------------------- | ----------------------------------------------------------- | ---------------------------------------------------------------------------- |
| Who uses it: you alone, or non-technical people?    | ergonomics, wording, safeguards                             | you alone at first                                                           |
| Is the owner's existing table enough?               | keyboard, selection and large volumes are long to do well   | start from `web-platform`'s editable table, complete what the pilot lacks    |
| Must a change be undoable?                          | the audit would keep old values, so personal data           | a readable history, kept a limited time, no automatic undo                   |
| Which imports matter?                               | each format brings its errors and encodings                 | CSV first, GeoJSON at step 6                                                 |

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
several servers to maintain; no identified client requires WFS; the write part of OGC API Features was
still a draft when the source was written.

| Question                                                   | At stake                                            | Proposal                                                    |
| ---------------------------------------------------------- | --------------------------------------------------- | ----------------------------------------------------------- |
| Do darow or GeoAPI become a module of Amer?                | one code and the same rights, or a lighter binary   | to be asked with both in front of us; darow is left alone until then |
| Which software will read these services?                   | no client, no service to write                      | QGIS, read-only first                                       |
| Will you really change data from QGIS?                     | writing brings conflicts and rights                 | no, as long as Amer's editor is enough                      |
| How often do the layers change?                            | tiles on demand or computed ahead                   | planned refresh, with a cache                               |

**Exit:** the same layer opens in a web map and in QGIS, with the same rights.

## Step 8 — MCP server

Give an assistant controlled access to the data.

To challenge: generic tools cover everything but an assistant may misuse them, a few tools proper to
the application would be safer; if nobody uses it daily, the step passes after offline use.

| Question                                          | At stake                                             | Proposal                                                  |
| ------------------------------------------------- | ---------------------------------------------------- | --------------------------------------------------------- |
| Which precise task would you give an assistant?   | without an example, the tools cannot be chosen       | three real sentences you would say to it, as tests        |
| Which client: local, or an online service?        | an online one may require OAuth rather than a token  | local first, then HTTP with a token                       |
| Read only, or write?                              | a third party's text may manipulate the assistant    | read only; writing table by table, later                  |

**Exit:** the three sentences succeed, and an instruction planted in the data gets nothing written.

## Step 9 — synchronisation, server side

The hardest part of the project. It begins only if a precise application must work without a network.

To challenge: reading offline and queueing a few entries asks far less than a full synchronisation;
three conflict policies are three behaviours to test; do the scopes of step 2 match what people share?

| Question                                           | At stake                                             | Proposal                                       |
| -------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------- |
| Read offline, or change too?                       | a plain cache against a true protocol                | change only if the field application needs it  |
| Do two people really change the same record?       | the effort to put on conflicts                       | `reject` first, `field_merge` next             |
| How long does a device stay offline?               | how long the journal is kept                         | 90 days                                        |
| What volume per scope?                             | the first synchronisation and the room on the device | a limit, measured and shown                    |

**Exit:** the convergence test of `sync.md` §S10.

## Step 10 — offline SDK

To challenge: IndexedDB is everywhere but poor in queries, SQLite in WebAssembly offers SQL at the
price of weight; a generic SDK, or first what the field application needs?

| Question                                       | At stake                                    | Proposal                                               |
| ---------------------------------------------- | ------------------------------------------- | ------------------------------------------------------ |
| Browser only, or mobile and desktop too?       | storage and background tasks differ         | an installable browser application, then the rest      |
| IndexedDB or SQLite in WebAssembly?            | shapes the whole SDK                        | IndexedDB if the local filters stay simple             |
| What becomes of the local copy at sign-out?    | a lost or shared device keeps the data      | erased, after a warning if something waits to be sent  |
| What does the user see of a conflict?          | an invisible conflict is a lost entry       | both versions, with a choice                           |

**Exit:** a day of entries in flight mode, then a synchronisation without loss.

## Later

- **MyPortfolio's backend replaced by Amer.** Amer must become able to (`portfolio.md`). When and how is
  asked at the review of step 4, never before; until then MyPortfolio is not touched.

Step 11 and after: nothing is scheduled. A module enters the roadmap when an application calls for it
or a limit has been measured.

| Module                          | Triggered by                                            | Question to settle                                 |
| ------------------------------- | ------------------------------------------------------- | -------------------------------------------------- |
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
| One instance and one database per project                             | failures and migrations isolated                    | step 4                    |
| Tables, rules and channels set in the admin, kept in files            | start without code, without losing the history      | —                         |
| Go, without PocketBase (kept at the review of step 1)                 | an engine of one's own; the storage holds           | review of step 4, compared |
| SQLite for the core                                                   | one file, no server                                 | phase E                   |
| Read rights by scope                                                  | simpler synchronisation                             | steps 3 and 9             |
| Reading without an account                                            | no forced registration                              | —                         |
| Identity by OIDC, Pocket ID or Zitadel                                | no password nor passkey to code                     | step 3                    |
| Editing as a table and on a map                                       | manage data without SQL                             | steps 5 and 6             |
| DuckDB before PostGIS                                                 | embedded, existing code to draw from                | step 7                    |
| An MCP server, no embedded model                                      | the assistant stays outside                         | step 8                    |
| Every step delivers a back and a front                                | asked by the user                                   | —                         |
| The Go package: start an instance, function routes, write hooks, components (ADR-0014) | each exported name is a promise    | on a real need            |
| A component brings its own tables and migrations (ADR-0020)           | plugged in, it works                                | —                         |
| SQLite without cgo, one database, `FULL`, grouped commits (ADR-0016)  | measured: cgo gains 6 % at 100 clients              | —                         |
| One process, one port, one binary (ADR-0015)                          | simple to start and to develop                      | —                         |
| A migration is one SQL file, its rules in a JSON block (ADR-0020)     | together, and read without a library                | —                         |
| The write target: 2 000 a second with 16 clients (`engine.md` §10)     | a third of what was measured, for a small server    | on the reference machine  |
| TLS and the proxy belong to each deployment, no `Caddyfile` here      | asked by the user                                   | —                         |
| Existing components copied one by one, never imported (ADR-0013)      | Amer stays standalone                               | —                         |
| The built admin is made at publication, on a tag apart from `main` (ADR-0018) | a repository without generated code         | —                         |
| Tables changed in the running instance, production included (ADR-0021) | asked by the user                                  | —                         |
| No rebuild of a table from the admin: a change of type is written by hand | the simple cases cover the daily use           | on a real need            |
| The administrator signs in by `goauth`, simulated in development (ADR-0019) | asked by the user, as on MyPortfolio          | step 3, for the accounts  |
| A closed list of rules; at step 2, `public` with a filter and its fields | a language is long to secure                     | step 3, members and owner |
| A change of a table never copies the database                         | asked by the user; the transaction covers an error  | —                         |
| Backups: `go-pkg/backup` adapted, not rewritten nor imported          | asked by the user; it exists and is tested          | step 4                    |
| No scope and no reach from one record to another at step 2            | of no use without accounts, or without an application | step 3                  |
| A new table is served once switched on                                | no exposure by oversight                            | —                         |
| No token for programs                                                 | refused by the user: nothing uses one               | —                         |
| Constraints checked by Amer, every problem at once                    | a form shows them together                          | —                         |
| Lists of relations in a link table, deletes done by Amer              | integrity, hooks and versions kept                  | —                         |
| Several writes in one request; relations included one level deep      | a note and its tags, written and read together      | on a real need            |
| The tables' API described from the schema (ADR-0022)                  | a table made at run time has no comment             | —                         |
| `amer gen`: one TypeScript file, types and client                     | no package to publish                               | step 10                   |
| Rate limits left to production                                        | they depend on the proxy                            | step 4                    |
| `web-platform`'s fields, lists, dialogs and pager taken now, not its table | no dependency added                            | step 5                    |
| The pilot's front in `../amer-notes`, a repository of its own         | Amer provides no application                        | —                         |
