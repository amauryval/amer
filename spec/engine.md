# Engine — Specification

The target state of the core of Amer: what it stores, who may read and write it, and what its HTTP
API answers. `sync.md` holds the offline protocol, `admin.md` the administration interface,
`modules.md` the optional parts.

**How settled a section is.** Each section names the step of `ROADMAP.md` that settles it. Until that
step has had its questions answered, the section is that step's starting point, not a contract:
nothing is built from it.

## §0 Rules

1. **A generic backend.** The engine names no table, field, role or label of an application. A need
   only one kind of application has is a module or the application's own code. The demonstration's set (§10) is the only exception.
2. **The server is the authority.** Client clocks decide nothing. SQLite follows writer admission order.
   PostgreSQL follows transaction serialization for conflicting writes (`engine-backends.md` §15.2). Both enforce supplied record versions.
3. **Denied by default.** A missing rule forbids the action; a table is served on no channel until
   it is switched on.
4. **One write path.** Every write, whatever its origin (API, admin, file import, job, MCP, sync),
   goes through the same writer, rules, versions and hooks. Never SQL aside.
5. **The schema lives in the database** (ADR-0023), and nowhere else: no file is written, no history kept.
6. **Performance is measured.** A choice made for speed has its benchmark in the repository.
7. **The server writes no text for the user** (ADR-0003): a refusal is a code with its parameters.
8. **A small core.** Geographic services, MCP and CRDT are modules (`modules.md`); the core runs without them. DuckDB is part of the core (ADR-0039).

## §1 Purpose

Amer is a ready-to-use generic backend in the spirit of PocketBase, sharing none of its code: one Go
binary, one database and one administration interface (SQLite by default; PostgreSQL/PostGIS on
demand, `engine-backends.md` §15). Tables and rules are created in the admin, where one also chooses
what is served; the API follows at once. Each project brings its own front and runs its own instance (ADR-0012).

Out of the first scope: several servers, high availability, heavy analytics (§11).

## §2 Packages — step 1

The target split. A package appears with the step that needs it, never before.

| Package             | Holds                                                                   | Step  |
| ------------------- | ----------------------------------------------------------------------- | ----- |
| `amer` (the root)   | what a project imports: start an instance, add functions and hooks      | 1     |
| `cmd/amer`          | the ready binary, a thin `main` over the root package: `serve`, `gen`, `archives`, `restore` | 1, 2  |
| `internal/store`    | the single writer, the read pool, the changes of the schema             | 1     |
| `internal/schema`   | the tables, fields and rules, and the SQL that changes them            | 2     |
| `internal/rules`    | the access rules, turned into parameterised SQL                         | 2     |
| `internal/api`      | the HTTP routes and the API description                                 | 1, 2  |
| `internal/auth`     | who calls: the sign-in, real or simulated                               | 2     |
| `internal/gen`      | the contract of the tables: its OpenAPI, the TypeScript types and client | 2     |
| `web`               | the administration interface, embedded                                  | 1     |
| `internal/realtime` | the WebSocket hub                                                       | 3     |
| `internal/files`    | the files, on the disk                                                  | 4     |
| `internal/jobs`     | the jobs of a project: their times, their runs                          | 4     |
| `internal/archives` | the archives: made, kept, sent, restored                                 | 4     |
| `internal/outgoing` | the calls of a project to other servers, protected                      | 4     |
| `internal/tiles`    | the vector tiles of the geometries, by DuckDB (`engine-geometry.md` §14.6) | 6    |
| `internal/demo`     | the tables and records of the demonstration (§10)                       | 4 bis |
| `internal/sync`     | push, pull, compaction                                                  | on demand |
| `modules/<name>`    | the geographic services, then `mcp`, `crdt` on demand                   | 7 on  |

A project uses Amer in one of two ways (ADR-0014): the ready binary with its files, or its own binary
importing the package `github.com/amauryval/amer`, to add Go functions, hooks and business components.
Both behave alike. Only the root package and `modules/` can be imported from outside; the rest is
internal and may change freely.

A module uses the core through the root package, as a project's component does; the core never imports a module.

### §2.1 What a project may do in Go

- **Start an instance**, with the same options as the binary, the settings of the sign-in included (§5.4), which it may read from the same variables. It stops cleanly when asked: the writes
  already accepted are answered first.
- **Add a function**: a name, served by `POST /api/rpc/{name}`, or at an address of its own instead (step 3): a method
  and a path, which may hold parameters, `GET /orders/{id}`. Of two addresses that take one request, the more precise
  serves it, `/orders/new` before `/orders/{id}`. Two functions of one name, two addresses neither of which is the more
  precise, or one that is Amer's (§6), stop the start. Who may call it is in the schema, never in Go (§5.5).
- **Know who calls** (step 3), in a function and in a hook: a visitor or a user, then their identifier at the provider,
  their roles, and whether they are the administrator (§5.5).
- **Write**, from a function or on its own: create, update and delete records by table and `id`, several at once applying all or none.
  No SQL writes from Go outside a component's files (§0 rule 4).
- **Read**: any SQL query, on the read-only pool.
- **Hook a write**, on one table. *Before*, inside the transaction: it sees the record before and after,
  may complete it, write others, or refuse with a code; it calls nothing slow. *After*, once committed: it
  can no longer refuse, and its failure is logged without undoing the write.
- **Send a message** (step 3) on a channel the project names before the start, open to anyone or to the roles it lists,
  the administrator always included (§6.5). Two channels of one name, or one without a name, stop the start. A message on a
  channel not named, or while the instance does not run, is an error to its sender; one nobody follows is not.
- **Plug a component**: a name, its tables (§4.3), and the functions and hooks above. Two components
  of one name stop the start.

## §3 Storage — step 1

- **One writer.** A single goroutine writes, on one connection. It takes the requests from a bounded
  channel and groups whatever waits, up to a maximum (100 to start from).
- **One savepoint per request, one commit per group**: a failed request does not undo the others, and
  the group pays one disk synchronisation. The answers and notifications leave after the commit.
- **A failed commit fails the whole group** (a full disk, a transaction SQLite cancelled): none of
  its requests is answered as applied.
- No network call and no slow hook runs in the write path.
- **Reads** go through a separate read-only pool, in short transactions, so that checkpoints proceed.
- Settings: WAL, `synchronous=FULL`, foreign keys on, recursive triggers on (otherwise a replacing
  insert deletes a row without firing its triggers), a busy timeout of 5 seconds.
- **One database per instance**, `amer.db` in the work directory, its driver in pure Go (ADR-0016). A second process
  opening the same work directory to write is refused at its start.
- **SQLite 3.51.3 at least**: earlier versions may corrupt a database in WAL mode.
- **Identifiers are UUIDv7**: a client can make them offline, and they sort by date. The engine makes
  one when the write gives none; another form is refused.
- Every record carries `_version`, from the first table on: 1 when created, one more at each update. An
  update or a delete may name the version it was made from; another one in place is a conflict, and
  nothing is written.
- Instants are kept in UTC, as ISO 8601 text to the millisecond.

## §4 Schema — steps 1 and 2

### §4.1 Tables

A table is created in the admin, or by a component. A record always
has an `id`, its instants of creation and update, and its `_version`. Its fields:

| Type         | Holds                                                               | Column                        |
| ------------ | ------------------------------------------------------------------- | ----------------------------- |
| `text`       | with an optional pattern, length bounds, list of allowed values     | `TEXT`                        |
| `integer`    | with optional bounds or allowed values                              | `INTEGER`                     |
| `decimal`    | with optional bounds                                                | `REAL`                        |
| `boolean`    |                                                                     | `INTEGER`, 0 or 1             |
| `date`       | a day, `2026-01-31`                                                 | `TEXT`                        |
| `instant`    | in UTC, as in §3; a zone given is converted, none given is UTC      | `TEXT`                        |
| `json`       | a structured value, part of the record                              | `TEXT`                        |
| `relation`   | one record of a table                                               | `TEXT`, referencing its `id`  |
| `relations`  | an ordered list of records of a table, each once                    | none: a link table            |
| `file`, `files` | one file, or an ordered list of them (`engine-files.md` §8.1), step 4 | as `relation` and `relations` |
| `geometry`   | a point, a line, a polygon or a collection (`engine-geometry.md` §14), step 6 | `TEXT`                        |

- **Required, unique, default** and the reference of a relation are in the SQL of the table. The rest
  (pattern, bounds, allowed values, what a delete does) is in the rules (§4.2). A pattern matches the whole value.
- **A column the rules do not describe** takes its type from its declaration: `TEXT`, `INTEGER`, `REAL`,
  or a relation when it references an `id`. Of another kind, it is left out of the API.
- **A list of relations** is kept in a table the engine makes, `_rel_<table>_<field>`, holding `record`,
  `position` and `target`; SQL reads of a project may join it. A list is always given whole, and may be empty: it is
  never required. It follows its table when a change rebuilds or renames it; a list that comes from another field, a
  list renamed or a relation, names it in `was`.
- **The order of the fields is not part of a definition.** A change may give them back in another one: an added field
  comes after those in place, the lists of relations after all the others.
- **A write is refused with every problem found**, one per field, each a code with its parameters (§6.1).
  The constraints hold for every write, after the hooks have completed it. What the SQL of a component's table
  refuses beyond them (a check, a unique index on an expression) answers `invalid` alone.
- **A record still pointed at** is not deleted: `on_delete` says `refuse` (the default), `cascade` (delete
  what points at it) or `empty` (withdraw the pointer; refused for a required field). The engine does it
  through the write path, hooks and versions included; a foreign key with an action of its own (`ON DELETE`)
  is refused in a component's files.

### §4.2 The schema in the database

The tables are SQLite's own; the rules, what SQL does not say of them, are JSON in `_meta`: the types and constraints of
the fields, what is served and who may call the functions. For example:

```json
{
  "tables": {
    "notes": {
      "fields": {
        "status": { "type": "text", "values": ["draft", "published"] },
        "tags": { "type": "relations", "table": "tags", "on_delete": "empty" }
      },
      "api": true,
      "public": { "fields": ["title", "body", "tags"], "where": { "status": "published" } },
      "roles": { "editor": "write", "member": "read" },
      "realtime": true
    }
  },
  "functions": { "contact": { "public": true }, "orders": { "users": true }, "export": { "roles": ["editor"] } }
}
```

A table dropped loses its rules. A function named there and absent from the binary is a warning. At start, the tables are
compared with those the last change left: a table changed by another tool stops the start.

**A change made in the running instance** (ADR-0023), in production as elsewhere and on a table already served:

- the writer applies it between two groups of writes, tables and rules in one transaction, the foreign keys checked
  before the commit. The new tables and rules serve the next request, without a restart. On any error, or a stop of the
  machine, the schema stays as it was;
- it never copies the database, even when it loses values: the archives of step 4 are the way back;
- it names the schema version it was made from: another one in place is a conflict;
- everything of a table may be changed: its fields, their type, whether they are required or unique, their default, their
  constraints, its indexes and its rules. What SQLite does in one statement is done so; a type, a requirement or a
  default changed on an existing field rebuilds the table, its records, keys, versions and dates kept. The internal
  integer key is kept too, since the spatial and full-text indexes use it;
- a type changed converts each value that converts without loss, any other becoming empty and counted as lost: a number
  or a boolean to text (`true`, `false`), a text that is exactly one to it, `0` and `1` to a boolean, a day to its first
  instant, an instant to its day at midnight only, a text to a structured value and back, an `id` to a relation when its
  record exists. A relation made a list keeps its record as the only one of the list; a list made a relation keeps its
  first, the others being lost. No other type becomes a list, nor a list another type (`unsupported`);
- a table renamed keeps its records, their keys, versions and dates, its indexes, its lists and what is served of it. The
  foreign keys referencing it, its own included, follow it, their fields keeping their names. Its new name obeys the
  rules of a new table's. It may be changed otherwise in the same request, all or nothing. Its address in the API changes
  at once, and the former one answers as a table that does not exist;
- a table a Go hook names can be neither dropped nor renamed, and one a component's table references cannot be renamed
  (`in_use`);
- the table of a component is changed by the component alone: the admin sets what is served of it (`api`, `public`, `roles`, `realtime`), and
  nothing else (`component_table`).

A mistake is corrected by another change, or by restoring a backup, which changes the epoch (`sync.md` §S8).

### §4.3 The tables of a component

A component holds its tables in the program, as numbered SQL files, `0001_<title>.sql`, applied at the start and never
shown to the user. Its tables are named `<component>_…`: a component creating another name is refused, and so is a table
of the project taking the prefix of a component. The prefix `_` is the engine's, for a table, an index, a trigger or a
view.

- **One file** is SQL, then, when it says more than SQL can, a last SQL comment opening with `/* amer` and holding the
  JSON of §4.2, the only one of the file. Each key of a table (`fields`, `api`, `public`, `roles`, `realtime`) replaces what an earlier file
  said under that key; one left out keeps it, `null` withdraws it. An unknown key, an unknown field or table, a type that
  does not fit its column stops the start, naming it.
- **What the administrator set** of a component's table, all but `fields`, or of a function wins over the component's
  files, the later ones included.
- **A table** declares what every record has: `_rowid` (integer primary key), `id` (text, required, unique),
  `created_at`, `updated_at` and `_version`, all required. A table without them is refused.
- **Applied files** are recorded in `_migrations` with their fingerprint. The start stops, naming the file, when one
  already applied was modified or has disappeared, when two have the same number, or when a missing one comes before
  the last applied. A published file is never changed, only followed by another.

At start, before any connection is accepted, the missing files are applied in the order the components are plugged in, in
one transaction, the foreign keys off then checked. A setting of the connection changed by a file is put back after it.
On any error everything is undone and the server does not start. A database that already exists is first
archived with its files (`engine-archives.md` §10.1), and an archive whose files failed is removed.

What a change of the schema does to offline clients is `sync.md` §S7.

### §4.4 System tables

| Table                         | Holds                                                                                                                                      | Step |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| `_meta`, `_migrations`        | the epoch, the schema version, the rules of the tables; the files applied of each component                                                 | 1    |
| `_rel_<table>_<field>`        | the lists of relations (§4.1)                                                                                                              | 2    |
| `_files`, `_jobs`             | the files; the last runs of the jobs                                                                                                                            | 4    |
| `_settings`                   | the settings changed from their default (§10)                                                                                               | 4    |
| `_diagram`                    | the place of the tables in the diagram of the administration (§6.3)                                                                         | 4    |
| `_changes_applied`            | the migrations of the project applied, with their text (`engine-migrations.md` §12.5)                                                       | 4 bis |
| `_api_versions`, `_api_uses`  | the versions of the API; the last use of each (`engine-versions.md`)                                                                        | 4 ter |
| `_audit`                      | the writes of the administrator                                                                                                            | on demand |
| `_changes`, `_clients`        | the sync journal and its clients (`sync.md` §S2)                                                                                           | on demand |

## §5 Rules — steps 2 and 3

### §5.1 Who may do what

| Caller            | Known by                              | May                                                                        |
| ----------------- | ------------------------------------- | -------------------------------------------------------------------------- |
| the administrator | the administrator's role (§5.4)       | everything, tables not switched on included                                |
| a user            | the sign-in, with other roles or none | what `public` opens, and what `roles` opens to one of their roles (§5.3)   |
| a visitor         | nothing                               | what `public` opens, in reading (§5.2)                                     |

- A table is served to anyone but the administrator once its `api` is true. A table not served answers as if it did
  not exist.
- The rules are a closed list, turned into parameterised SQL: `public` and `roles`. Anything else is written in Go.

### §5.2 Public reads

A visitor reads public data without signing in; a sign-in serves only what a rule reserves.

- `public.where` names the value one or several columns must have, all of them: a draft is never
  served to a visitor. Empty, it opens every record, which the admin says in words.
- A visitor receives the `id` and the fields of `public.fields`, on every channel. They filter, sort and
  include by these fields alone: another one is refused as unknown, so that nothing hidden is guessed.
- A record that is not public answers as absent, whatever public record points at it; its `id` may show in a
  public field pointing at it.
- A page holds 200 records at most, more by rectangle (`engine-geometry.md` §14.3). The rate limit per IP comes with production (step 4).
- An anonymous write (a contact form) goes through a function opened to the public (§5.5), which
  checks what it receives.

### §5.3 The roles — step 3

**The provider alone manages the people and their roles** (ADR-0024): Amer keeps no account, no profile and no member.
Each table says what a role, by its name at the provider, may do:

| Right   | The users holding the role                                                          |
| ------- | ----------------------------------------------------------------------------------- |
| `read`  | read every record of the table, all its fields                                      |
| `write` | the same, and create, change and delete any record                                  |

- A role a table does not name gives nothing on it. Of several roles, the widest right wins. Names are compared whatever
  the case.
- Without a right, a user reads what a visitor does, and writes nothing.
- The administrator's role is not named there: it may everything already, and naming it is refused.
- Everyone holding a role sees the same records. Whose a record is, or a space shared by some, is the project's own
  business, in Go (§5.5).

### §5.4 The sign-in

The administrator signs in through an OIDC provider, with the owner's library `goauth` (ADR-0019): Pocket ID or
Zitadel, named by the settings of `project.md` §5.

- **In production**, the instance does not start without a provider's settings, and names the one that is missing.
- **When the provider does not answer** (ADR-0026), at the start or later, the instance runs and serves the visitors;
  what needs a session answers `unavailable`. It asks again by itself, a minute apart at most, and the sign-in comes
  back without a restart. There is no other way in: a provider lost for good is replaced by another in the settings.
- The server drives the whole flow; the browser holds a sealed `HttpOnly` cookie and no token of the provider, but for
  the one that names the session to end, given back to the provider at the logout. The cookie is the only way in: a
  token sent in a header is ignored.
  The provider is asked whether the session still holds, its answer kept 15 seconds, the roles 30: an account disabled
  there, or that lost the role, loses the administration within that time.
- A sign-in and a sign-out come back to the path of this instance given in `return_to`, the administration by default,
  a cookie keeping it meanwhile; the provider returns from a sign-out to `/api/auth/signed-out`.
- The session tells a front who is signed in, whether they are the administrator (`authorized`) and their `roles` as the
  provider names them.
- A sign-in that fails comes back there with its reason, `sign_in`: `expired` (not started here, or too
  long ago), `refused` by the provider, `failed`.
- The administrator is who holds, at the provider, the role `AUTH_ADMIN_ROLE` names, `admin` by default. Someone
  signed in without it is a user (§5.3), and the administration tells them that it is not theirs.
- **In development**, the sign-in is simulated: signed out, one is a visitor; signing in, without a password,
  offers by their names alone the administrator, a user of each role the tables or the functions name, and a user without any. A front under development is thus seen as its visitors see it. It takes
  both a binary built with the tag `authdemo` and `AUTH_DEMO`, refuses a provider configured beside it and a host that
  is not loopback, and answers only to a loopback name. The release build never has that tag.

### §5.5 The functions — step 3

Every function, with an address of its own or not, is open to the administrator alone until the schema says more, by
its name (ADR-0027):

| Access           | Who may call, beside the administrator                      |
| ---------------- | ----------------------------------------------------------- |
| `public`         | anyone                                                      |
| `users`          | whoever is signed in, with a role or none                   |
| `roles`          | the users holding one of the roles listed, named as in §5.3 |

- The widest wins. It is checked before the function runs: a visitor is refused with `unauthenticated`, a user with
  `forbidden`. The administrator's role is not listed there. The project can describe a declared function with `DescribeFunction`. The description is included in the administrative schema response.
- **A function is told who calls.** One open to anyone asks the provider only when it wants to know, and then fails with
  `unavailable` when the provider does not answer: a public function that does not ask still runs without it.
- **A hook is told who writes**: the caller of the API, or of the function writing during its request. A write made
  outside any request, by a regular work or at the start, has no author, which a hook tells apart from a visitor. When the
  provider cannot say who the caller is, a write of a table that has a hook fails with `unavailable`; the others pass.
- **The rules of the tables do not apply to what Go code reads and writes**: a function returns what its project decides.
  The constraints, the versions and the hooks do apply.
- **Records reserved to their owner** are so served by functions: a hook or a function keeps the author's identifier in a
  field, and a function reads those of its caller. The table stays closed to the users, since `roles` opens all its
  records (§5.3).
- An address answers as the rest of the API does (§6.1): the same failures, the same size of a request, a method it does
  not take refused, a write sent by a browser from another site refused. A `GET` changes nothing, since no such check
  protects it. A webhook, which no browser sends, passes; the function checks its signature.

## §6 HTTP API — steps 1 and 2

One process serves the API and the admin on one port (ADR-0015).

| Route               | Serves                                                                            | Step |
| ------------------- | --------------------------------------------------------------------------------- | ---- |
| `/api/version`      | the version, the commit and its date, to anyone                                   | 1    |
| `/api/status`       | the state of the storage (`admin.md` §A1), for the administrator | 1    |
| `/api/table/{table}`    | the records (§6.2)                                                                | 2    |
| `/api/batch`        | several writes, all or none (§6.2)                                                | 2    |
| `/api/schema`       | the tables, their fields and rules, and their changes, for the administrator (§6.3) | 2  |
| `/api/openapi.json` | the contract of the tables switched on, OpenAPI 3.1, for the administrator (ADR-0022) | 2 |
| `/api/rpc/{name}`   | the functions a project adds in Go without an address of their own, streamed if need be (§5.5) | 1, 2 |
| the project's own   | the functions with an address (§5.5)                                              | 3    |
| `/api/auth/…`       | the sign-in: `config`, `session`, `login`, `callback`, `logout`, `signed-out`, to anyone | 2    |
| `/ws`               | the change signals and the messages of the project (§6.5)                         | 3    |
| `/api/files`        | the files, under the same rules as the data (`engine-files.md` §8.3)              | 4    |
| `/api/archives`     | the archives and the restore (`engine-archives.md` §10.5), administrator          | 4    |
| `/api/jobs`         | the jobs of the project, their runs, start and cancel (§9), administrator         | 4    |
| `/api/settings`     | the settings of the administration (§10), administrator                           | 4    |
| `/api/migrations`   | the migrations of the project (`engine-migrations.md` §12.5), administrator       | 4 bis |
| `/api/v1`, `/api/v2`… | the tables under the names of a version (`engine-versions.md`)                  | 4 ter |
| `/api/apis`         | the APIs and their versions (`engine-versions.md` §13.4), administrator           | 4 ter |
| `/{name}/api`, `/{name}/ws` | the tables chosen for a named API (`engine-versions.md` §13.6)           | 4 quater |
| `/api/diagram`      | the place of the tables in the diagram (§6.3), administrator                      | 4    |
| `/`, the rest       | the front of the project, when it has one (§10)                                    | 4    |

**Under a prefix** (ADR-0035). An instance may be given one at the start, `/amer` or `/tools/amer`: elements of lower case letters, digits and hyphens, each after a `/`; any other stops the start. None by default.

- `/api`, `/ws` and `/_/` then answer under it alone, `/amer/api/table/{table}`, and everything Amer writes follows: the admin, the sign-in and its two addresses at the provider, OpenAPI, the client of `amer gen`.
- What is not under it is the project's: the functions with an address, `/api/orders` included, then the front. Its functions called by name stay under it, `/amer/api/rpc/{name}`.
- All that is under it is Amer's: another address there is `not_found`, and a function asking for one stops the start.

No answer allows another site to read it: a front is served from the same origin, or through its development
server's proxy.

The contract of the tables, for a front, is §6.4.

### §6.1 What every answer obeys — step 1

A failure answers `{"code": "…", "params": {…}}`, `params` left out when empty; its cause goes to the log
alone.

| Status | Code                 | When                                                                       |
| ------ | -------------------- | -------------------------------------------------------------------------- |
| 400    | `invalid`            | the request or the write is wrong: an unknown field, a column the engine sets, a constraint broken; `params.problems` lists them |
| 401    | `unauthenticated`    | the route or the action needs a session, absent or no longer valid         |
| 403    | `forbidden`          | the administrator's role is needed, or a right to write the table          |
| 403    | `host_refused`       | under the simulated sign-in, the request names a host that is not loopback (§5.4) |
| 403    | `origin_refused`     | a browser sends a write from another site                                  |
| 404    | `not_found`          | no such route, function or record                                          |
| 405    | `method_not_allowed` |                                                                            |
| 409    | `conflict`           | the version changed; `params.current` is the record in place, or the schema version |
| 409    | `referenced`         | a record still points at the one deleted; `params` name its `table` and `field` |
| 409    | `running`, `not_running` | a job started while it runs, or stopped while it does not (§9)       |
| 409    | `served`             | a version of the API serves what a change would take from it (`engine-versions.md` §13.3) |
| 409    | `unsupported`, `in_use`, `component_table` | a change of the schema that cannot be made (§4.2); `params` name the `table` and the `field` |
| 422    | `unknown_srid`       | no tile can be made of a projection DuckDB does not know; `params` give its `srid` (`engine-geometry.md` §14.6) |
| 422    | the hook's own code  | a hook, or a function, refused; `params` are its own                       |
| 500    | `internal`           | anything else, a panic included                                            |
| 429    | `too_many_requests`  | more requests or connections from one address than the limit (§10)          |
| 507    | `disk_full`          | the file would leave too little room on the disk (§10)                     |
| 503    | `unavailable`        | the instance is stopping, the sign-in provider does not answer, or DuckDB has not its extension |

A problem is `{"path": "…", "code": "…", "params": {…}}`, its path the field, or `writes[1].title` in a batch, and
empty when the whole body is not what was expected, its `type` then being `object`:

| Code                  | Params                | When                                                      |
| --------------------- | --------------------- | --------------------------------------------------------- |
| `required`            |                       | empty, or left out without a default                      |
| `type`                | `type`                | not a value of the field's type                           |
| `pattern`             | `pattern`             |                                                           |
| `min`, `max`          | `min`, `max`          | the length of a text, the value of a number               |
| `values`              | `values`              | not one of the allowed values                             |
| `accept`              | `accept`              | a file of a kind the field does not take                  |
| `unique`              | `fields`              | another record has it; for a unique index of several fields, the path is the first and `fields` names them all |
| `unknown_record`      | `table`               | a relation points at nothing                              |
| `duplicate`           |                       | a list of relations names a record twice; a parameter given twice |
| `unknown`, `read_only`|                       | no such field, parameter or operator, a `cursor` of another list; a field the engine sets |

A definition of a table (§6.3) is refused with the same codes, its paths being `name`, `fields.<name>`, or one of its
properties as `fields.<name>.default`, `indexes.<n>`, `public.fields.<name>`, `public.where.<name>` and `roles.<name>`. A constraint the
records in place break adds their number in `params.records`.

A request body is 10 MiB at most (413, `too_large`). `GET /api/version` answers `version`, `commit`,
`build_date`. `GET /api/status` answers:

| Object      | Fields                                                                                                                     |
| ----------- | -------------------------------------------------------------------------------------------------------------------------- |
| `version`   | `version`, `commit`, `build_date`, `sqlite`                                                                                |
| `storage`   | `database_bytes`, `wal_bytes`, `writes`, `groups`, `mean_group_size`, `commit_median_ms`, `commit_p99_ms`, `writer_wait_median_ms`, `writer_wait_p99_ms` |
| `schema`    | `version`, `epoch` |
| `files`     | `max_bytes`, the largest file taken |

### §6.2 The records — step 2

A record is an object of its fields: the system ones (`id`, `created_at`, `updated_at`, `_version`), then the
table's, a boolean as `true` or `false`, a structured value as itself, a relation as an `id`, a list as an array of `id`.

| Request                                | Body                                         | Answers                              |
| -------------------------------------- | -------------------------------------------- | ------------------------------------ |
| `GET /api/table/{table}`                   |                                              | `{"items": […], "next": "…"}`, `next` null on the last page |
| `GET /api/table/{table}/{id}`              |                                              | `{"item": {…}}`                      |
| `POST /api/table/{table}`                  | the fields, an `id` if the client made one   | 201, `{"item": {…}}`                 |
| `PATCH /api/table/{table}/{id}`            | the fields to change and the `_version` read | `{"item": {…}}`                      |
| `DELETE /api/table/{table}/{id}?_version=` |                                              | 204                                  |
| `POST /api/batch`                      | `{"writes": [{"op", "table", "id", "_version", "values"}, …]}`, 100 at most, `op` being `create`, `update` or `delete` | `{"items": […]}`, one per write, null for a delete |

- **The administrator writes** on any table, switched on or not, and a user on the tables one of their roles may write.
  On a table they only read, a user is refused (403, `forbidden`), and in a batch too; on one they may not read, as on
  one that does not exist, the answer is 404, and in a batch a problem, `unknown`, at `writes[1].table`. A relation given
  by a user to a record they may not read is an `unknown_record`, unless it was already there, so that nothing hidden is guessed. A write takes no parameter but `as`, as a read does, and the `_version` of a delete.
- **The version is compulsory** on an update and a delete, 1 at least: a record changed since answers a conflict.
- **A batch applies all or none**, in the order given: a composed document is never half written. A write may
  name a record created earlier in the batch, by the `id` the client made. `create` takes `table`, `id` if the
  client made one and `values`; `update` all of them; `delete` no `values`. What is missing or out of place in the
  writes is told for all of them at once; after that, the first write refused stops the batch, and a failure
  without `params.problems` adds its rank to the answer, `{"code": "…", "params": {…}, "write": 1}`.
- A write answers, and a conflict shows, the record as a read gives it to its author.
- **Filters**: `filter[status]=draft`, or with an operator `filter[published_at][gte]=2026-01-01`; several
  apply together, the same one repeated included. Operators: `eq` (the default), `ne`, `lt`, `lte`, `gt`, `gte`, `in`
  (repeated, one of them), `null` (`true` or `false`), `has` for a list of relations: who points at a record is read so,
  and `contains` for a text: a part of it, capitals or not.
  An empty value is `ne` to any other, and neither lower nor greater. A day given for an instant is its first instant. A
  structured value takes `null` alone, a list `has` alone, a boolean or a relation no order. A request holds 500 values
  at most.
- **Search**: `search=pond garden` keeps the records holding every word, each in any of the texts, capitals or not, as `contains` does. The texts are the fields of type text the caller may
  read; `search_in=title,body` keeps those alone. A table showing no text refuses both, a version of an API searches in what it serves alone. Ten words at most (`max`), none being no search. Every record the
  other filters leave is read: it is for thousands of records, not millions.
- **Sort**: `sort=-published_at,title`, `-` for descending, an empty value being the lowest; what is
  equal goes by `id`, descending. When absent, by `id` alone, which follows the creation: the latest first. A
  structured value and a list are not sorted on.
- **Pages**: `limit`, 50 by default and 200 at most, then `cursor` with the `next` received, the same filters and
  sort; another combination is refused. A record created or deleted meanwhile makes no other appear twice or go missing.
- **Include**: `include=tags,author` adds `"included": {"tags": {"<id>": {…}}}`, by table then `id`: the records
  the relations of the answer point at, one level deep, those alone the caller may read. A table with none has no
  entry. One record takes it too.
- Each table read, the included ones too, answers by the rights of the caller. `as=visitor` gives anyone the exact answer
  a visitor receives, without asking the provider. `as=user` is refused to who is signed out (401), so that a front learns
  that its session ended. `as=admin` is refused to anyone else (401, or
  403), instead of the answer of a visitor: the administration reads so, and learns that its session ended.
- Any other parameter is refused, as an unknown field is, so that a filter misspelt never answers everything. Its problem
  has the parameter for path, `filter[status][gt]`. Of `search`, `search_in`, `sort`, `limit`, `cursor`, `include`, `geometry` (`engine-geometry.md` §14.5) and `as`, each is given once.

### §6.3 The schema — step 2

| Request                                   | Does                                                                          |
| ----------------------------------------- | ----------------------------------------------------------------------------- |
| `GET /api/schema`                         | the schema version, the tables with their number of records, fields, indexes and rules, the functions |
| `PUT /api/schema/tables/{table}`          | creates the table, or brings it to the definition given; a field or a table renamed gives its former name in `was` |
| `DELETE /api/schema/tables/{table}`       | drops it; refused while another table points at it                            |
| `PUT /api/schema/functions/{name}`        | sets who may call a function (§5.5)                                           |
| `POST /api/schema/tables/{table}/visitor` | the first page a visitor would receive under the `public` given, not saved    |

Each change carries the schema `version` it was made from, 0 for an instance without any table yet: in the body beside
`fields`, `indexes`, `api`, `public`, `roles` and `realtime`, beside `public`, `users` and `roles` for a function, as the parameter `version` for a drop. It answers
`{"version": …}`, the new one, or the same when nothing changes.

With `dry_run=true` it is only described: `changes`, false when there is nothing to change; `lost`, by field or table, the number of records holding a value that would go; `problems`, the constraints that
records in place break (§6.1). A definition gives all its fields: one left out is dropped, and a body without `fields` is
refused. A change with problems is refused, the same list in `params.problems`.

- **`GET /api/schema`** answers `version`; `tables`, by name, each as it is put, with its `records` and its `component`, empty for the project's;
  `functions`, by name, each with its access (`public`, `users`, `roles`), its method and path, or `missing` in their place when the schema opens one this binary does not have.
- A table that does not exist answers 404 to a drop. So does a function this binary does not have, unless it is open
  and is being closed.
- A refusal names what it is about: `params.table` for `component_table` and `in_use`, and `params.field` too for
  `unsupported`; `params.version`, the one in place, for `conflict`.
- **The preview** takes `{"public": {…}}` and answers as `GET /api/table/{table}?as=visitor` would once these rules are saved
  and the table switched on. It takes no parameter; a `public` that names an unknown field is refused as in a definition.
- **The place of the tables in the diagram**: `GET /api/diagram` answers `cards`, by table, each an `x` and a `y`; `PUT /api/diagram` takes the same
  and replaces them all, an empty one letting the administration place the cards by itself, and answers what it kept. A place is two whole numbers from 0 to 100 000. A table that
  does not exist, dropped meanwhile, is left out on both sides. A renamed table keeps its place, one dropped leaves none; the version of the schema does not change.

### §6.4 The contract of the tables — step 2

Both are made from the schema, never from each other, and are the same text for the same schema.

**`GET /api/openapi.json`** describes, in OpenAPI 3.1, the routes of the tables switched on, `/api/batch` and the
functions open to the public. Of each table: the record the administrator reads, the one a visitor reads when `public`
opens it, what a create and an update take, and each filter its fields accept. Every constraint OpenAPI can say is said:
the type, what is required, the allowed values, the pattern, the bounds. A function open to the public is
described at its address; of two addresses OpenAPI cannot tell apart, the first by name. Who may call an operation is in `x-access`: `admin`, or `rules` when the rules of the table decide.

**`amer gen`** writes one TypeScript file from the project's migrations when some are given (`engine-migrations.md` §12.1), no database being needed nor read, else from the database of the work directory, which
it only reads, whether the instance runs or not; without either it fails and leaves the former file. A project with its own binary calls the same from Go. The file depends on nothing and holds:

- the types of the records a visitor reads, by table: the public fields of the tables switched on, an empty value being
  `null` unless the field is required, the allowed values as a union. A table no visitor reads is not in it;
- a client: the list of a table, with its filters, search, sort, limit, cursor and included relations; one record; the call of a
  public function without an address of its own. A table, a field, an operator or a relation that does not exist does not compile;
- the failure it throws, with the status, the `code` and the `params` of §6.1. A network failure is left as it is.

The client reads as a visitor (`as=visitor`), whoever is signed in: a public page shows its administrator what everyone
sees.

For the users (step 3), the file also holds a second client and its types:

- the records of the tables a role may read, whole, and of those a visitor reads, as a visitor does. The types say what
  the widest role reads: a user whose roles do not name a table receives its public fields alone;
- what a create takes, of the tables a role may write; an update takes the same, all optional, without the `id`;
- the reads as the user (`as=user`), so that a session that ended is told (401); create, update, delete, and a batch, whose
  failure says which write; the call of a function open to the users or to a role, without an address of its own;
- who is signed in, the sign-in and the sign-out, which leave the page and come back to it.

**When a table a user reads has a file field**, both clients give the address of a file: a content at its own with `v=`, as a download when
asked, a link at its `url`. The file also gives the address of the player of a video at YouTube, Vimeo or Dailymotion. The users' client sends a
file or a link, changes it and deletes it. Both read the columns and the rows of a data file, and give the address of its tiles; both give that of the tiles of a geometry field (`engine-geometry.md` §14.6), whole, as a map takes it.

**Both clients subscribe** to `/ws`, the first as a visitor, to the tables whose real time is on for its reader and to the
channels the project's binary declares for them. The front gives what to do when a table changed: it is told so for each
table at every subscription too, the first included, so that reading there misses nothing. A connection lost is opened again
by itself, after one second at first, then twice as long each time up to 30, a part of it at random. A refusal ends the
subscription and is told; the front may stop it too.

What only the administrator may read, write, call or follow is not in the file.

### §6.5 Real time — step 3

One WebSocket, `/ws` (ADR-0025), for the caller of the session, or a visitor with `as=visitor`. A connection says what it
follows, each message replacing the former one, and is told that something changed, never what:

| From   | Message                                                                | Says                                         |
| ------ | ---------------------------------------------------------------------- | -------------------------------------------- |
| client | `{"type": "subscribe", "tables": ["a"], "channels": ["b"]}`            | what it follows                              |
| server | `{"type": "subscribed"}`                                               | from now on, no change is missed             |
| server | `{"type": "refused", "code": "…", "params": {…}}`                      | nothing is followed: a table or channel is absent for this caller, or the message is wrong |
| server | `{"type": "changed", "table": "a"}`                                    | the table is to be read again                |
| server | `{"type": "message", "channel": "b", "data": …}`                       | a message of the project                     |

- **Switched on by table**, `realtime` in the rules, off at first; a table that is off is refused as an absent one, but to
  the administrator.
- **A signal goes to who may read the record** before the write or after it, and to a visitor only when what they see
  changes: a draft, or a hidden field, tells no visitor anything. It leaves after the commit.
- Signals of one table that wait for a connection are one, so that none is lost to a slow client.
- **A project's messages** are sent from Go (§2.1), in order, to those following the channel; they are not kept, and those
  waiting on a channel no longer followed are dropped. A client that lets more than 64 wait is disconnected. It then connects again, subscribes, and reads its tables again.
- **Rights are followed live**: a change of the rules is signalled as a change of the tables it touches, and what is no
  longer allowed is no longer sent. The session is checked again every 15 seconds: a connection whose session ended, whose
  roles changed, that has to be renewed or that the provider no longer vouches for is closed, and connects again.
- The `Origin` is checked at the opening. A message from a client is 64 KiB at most, and names 100 tables and channels
  at most.

## §7 Identity

Amer keeps none: who may sign in, their names, their roles and their removal are the provider's (§5.3, §5.4). An access
withdrawn there is cut within the time of §5.4, the connections of `/ws` included. Another provider than those of `goauth`
is added there, not here.

## §8 Files — step 4

In `engine-files.md`.

## §9 Jobs — step 4

- **A project declares its jobs in Go**: a name, what it does, and when it runs, if it runs by itself: every so long, or
  each day at an hour of the server. Amer knows nothing of what it does. Its own code may start one too, from a function
  or a hook, without waiting for it.
- A job never runs twice at once: a start asked while it runs is refused, and a time that comes while it runs is skipped.
  Two different jobs run beside each other.
- **A time missed** while the instance was stopped is made up for once, at the start. A job that runs every so long, and
  never ran, runs at the first start; a daily one waits for its hour.
- It tells its step and its progress, kept in memory while it runs. It is asked to stop by its context, and is `canceled`
  when it ends after that, whatever it returns. One that fails, or panics, is `failed` with its error, and leaves the
  instance running.
- **Its last twenty runs are kept**, in `_jobs`: when, by whom it was started (its time, the administrator, the project),
  how it ended, its last step and progress, its error, and the optional summary supplied by the job through `JobRun.Summarize`. The error and summary are for the administrator alone. Each is stored up to 2,000 characters.
- **A stop of the instance** asks every job to stop and waits for them, no longer than for the requests. A run it cuts is
  `interrupted`, one cut by a crash too, said at the next start, without the time it ended; it is not started again by itself: its time counts as passed.
- `GET /api/jobs` lists them by name: when each runs, its next time, its run under way and the last ones.
  `POST /api/jobs/{name}/start` and `/cancel` start and stop one, for the administrator alone: `running` when it already
  runs, `not_running` when there is nothing to stop, `not_found` for a name the project does not declare.
- **A project calls another server** through the public package, by an ordinary HTTP client that has one deadline for the
  whole call, answer read included, and a maximum size of the answer once decompressed. It refuses an address that is not
  a public one of the Internet: this machine, the private networks, the local links and the reserved ranges, in IPv4, in
  IPv6 and one written in the other. The address is checked when the connection opens, after the name is resolved, and
  again at each redirection; no proxy of the environment is used.

## §10 Running it

- Structured logs, and metrics: group size, commit latency, WAL size, connections.
- **An archive each day**, or every so many days, and the restore, from the administration or on a blank machine: in `engine-archives.md` (step 4).

**The settings of the administration** (ADR-0031), step 4, are kept in the database, each with a default, and apply at once, without a restart. Each exists there alone: no variable,
flag nor option of the package says it too. An archive holds them.

| Setting       | Default | Takes                                                                     |
| ------------- | ------- | ------------------------------------------------------------------------- |
| `max_file_mb` | 50      | the largest file sent, in MiB, 1 to 10 240                                |
| `archive_every` | 1     | the days from one archive to the next, 1 to 30 (`engine-archives.md` §10.2) |
| `archive_at`  | 03:00   | the hour of the archive, `HH:MM`, in the server's time                    |
| `map_style`   | OpenFreeMap | the background of the maps, an `https` address of 2 000 characters at most, its host a plain name (no user, no IPv6), or empty for none (`admin.md` §A5) |
| `rate_limit`  | 300     | the requests a minute for one address: 0 for no limit, or 60 to 100 000, less locking the administrator out |

`GET /api/settings` gives them all, and `PATCH /api/settings` changes those it names and gives them all back, for the administrator alone; a value refused is `invalid`, by the
name of the setting, and changes none.

**The visitor's address** is that of the connection. When it comes from a proxy the settings declare (addresses or ranges),
it is the last address of `X-Forwarded-For` that is not one of them; what any other sender says of it is ignored. A request
that passed by a proxy not declared, from this machine or a private network, is said once in the log: every visitor would share one limit.

**The limits**, step 4:

- **300 requests a minute for one address** by default (the setting), given back as time passes; an IPv6 address counts by its /64. Beyond, `too_many_requests`, with
  `Retry-After`. What counts is what may cost: the API, the functions of the project, the pages whose head it gives, the opening of `/ws`. The files of the front and of the admin, and
  the contents of the files and the tiles, do not.
- 100 connections of `/ws` for one address, refused beyond in the same way.
- A file is refused (`disk_full`) when it would leave less than 1 GiB free on the disk of the work directory: a sender cannot stop the
  instance by filling it. An archive is refused in the same way, its run failing.

**The front of a project** is served at the root, step 4: from a directory for the ready binary, or from the files a project in Go gives.

- A front without `index.html` stops the start, which says to build it. With the simulated sign-in, for development, it is only a warning, and the instance runs without a front.
- An address of a function comes first, then the file of that name, then `index.html` for a path without an extension, which the front's router
  reads; a path with one that no file has is `not_found`. The addresses of Amer (§6) stay its own. No directory is listed, and a name beginning with a dot is never served.
- What is under `assets/`, named by its content, is kept a year by the browser; the rest is asked again each time, and answered as unchanged by its digest.
- **The head of a page**: a project in Go gives, for an address, a title, a description, an image and whether the page exists. They are put in `index.html`
  as text, never as markup, for the search engines and the previews of a shared link; a page that does not exist answers 404 with the front, which shows it.
  When the function fails, the page is served as it is and the log says so. The address of the image is made whole from the public address of the
  instance (the sign-in's), or else from that of the request.

**The demonstration**, step 4 bis: a library, eight tables with their records, one of them of data files, to try Amer without creating anything. `auteurs` (40), `genres` (12), `bibliotheques` (8),
`livres` (150), `lecteurs` (60), `emprunts` (300) and `jeux_de_donnees` (4), in French as the administration is, with invented names, the same at each loading but for the dates, which follow the day.

- Together they show a required relation and an optional one, a list of relations, a list of choices, a unique field, bounds, a decimal, dates, an image drawn by Amer, several files on one record, a public table
  with a filter and fields left out, tables kept private, a role that writes (`bibliothecaire`), real time, and a diagram already arranged.
- `bibliotheques`, public, shows the geometries, all in 4326: `emplacement` (a point, required), `secteur` (the area served: a polygon, one with a hole, one in two parts), `tournee` (the route of its
  bookmobile: a line, one in two parts, absent for some) and `plan` (a collection, for two). A book names the library that keeps it, `bibliotheque`, optional. `jeux_de_donnees`, public, holds one data file by record: `engine-files.md` §8.7. The APIs show every case of their tree (`admin.md` §A10): two former versions of the main one, one deprecated, `catalogue`, never used, and `comptoir`, a version of it switched off; `suggestions` is served and read by nobody, `inventaires` is served nowhere.
- It is loaded at the start, by the option `-demo` (`DEMO`) of `serve` or `Options.Demo` of the package, and in no other way. The development tasks give it by default.
- **Only on an instance without any table**: otherwise the start says it in its log and goes on. Never beside the migrations of a project, whose
  structure it would change: the option with migrations is an error at the start.
- It goes through the same writer and the same checks as the administrator. A failure removes the tables it had created. Nothing marks them afterwards: they are changed and deleted as any other.

The targets, to be confirmed on a reference machine still to be fixed (2 vCPU, 4 GB, SSD for
instance). The first is measured by the benchmark kept in the repository:

| Measure                               | Target         |
| ------------------------------------- | -------------- |
| Durable writes per second, 16 clients | 2 000          |
| Read by id, p99                       | 10 ms          |
| From a write to its signal, p99       | 100 ms         |
| Idle WebSocket connections            | 10 000         |
| Start                                 | less than 1 s  |

The same scenario, at the same durability, was run against PocketBase 0.40.6 at the end of step 4 (4 cores, ARM, one disk; records of 500 bytes, through each
one's Go code, without HTTP): 1 000 writes a second for both with one client; 7 000 against 1 100 with 16, and 24 000 against 1 100 with 100, since Amer
commits them by groups; a read by id in 2.7 µs against 3.5. PocketBase's own setting, which may lose the last writes when the machine stops, gives it 8 400.

## §11 Beyond the core

Handled by a module or a service beside Amer, only when an application asks for it:

| Case                                     | Answer                                                                                                                                  |
| ---------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| Continuous writes (sensors, GPS)         | batches to a separate SQLite database, outside the sync journal, purged and archived; beyond, a dedicated service                       |
| Heavy analysis, large geographic volumes | DuckDB, computed in background tasks; PostgreSQL/PostGIS when a project needs its database and spatial functions (`engine-backends.md` §15) |
| Several servers, high availability       | first replication and automated restore, then applications spread over instances; PostgreSQL/PostGIS alone is not high availability       |
| Fine-grained sharing                     | the project's own code (§5.3)                                                                                                           |
| Payments, notifications, live video      | an external service, its webhooks handled by the task queue                                                                             |
