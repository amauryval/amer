# Engine — Specification

The target state of the core of Amer: what it stores, who may read and write it, and what its HTTP
API answers. `sync.md` holds the offline protocol, `admin.md` the administration interface,
`modules.md` the optional parts.

**How settled a section is.** Each section names the step of `ROADMAP.md` that settles it. Until that
step has had its questions answered, the section is that step's starting point, not a contract:
nothing is built from it.

## §0 Rules

1. **A generic backend.** The engine names no table, field, role or label of an application. A need
   only one kind of application has is a module or the application's own code.
2. **The server is the authority.** The order of arrival at the server decides. No decision depends
   on a client's clock.
3. **Denied by default.** A missing rule forbids the action; a table is served on no channel until
   it is switched on.
4. **One write path.** Every write, whatever its origin (API, admin, file import, job, MCP, sync),
   goes through the same writer, rules, versions and hooks. Never SQL aside.
5. **The schema lives in files.** Each change of a table, a rule or a channel writes a migration kept
   with the project.
6. **Performance is measured.** A choice made for speed has its benchmark in the repository.
7. **The server writes no text for the user** (ADR-0003): a refusal is a code with its parameters.
8. **A small core.** Geography, DuckDB, MCP and CRDT are modules (`modules.md`); the core runs
   without them.

## §1 Purpose

Amer is a ready-to-use generic backend in the spirit of PocketBase, sharing none of its code: one Go
binary, one SQLite database, one administration interface. Tables and rules are created in the
admin, where one also chooses what is served; the API follows at once. Each project brings its own
front and runs its own instance (ADR-0012).

Out of the first scope: several servers, high availability, heavy analytics (§11).

## §2 Packages — step 1

The target split. A package appears with the step that needs it, never before.

| Package             | Holds                                                                   | Step  |
| ------------------- | ----------------------------------------------------------------------- | ----- |
| `amer` (the root)   | what a project imports: start an instance, add functions and hooks      | 1     |
| `cmd/amer`          | the ready binary, a thin `main` over the root package: `serve`, `migrate`, `gen`, then `backup verify` | 1, 2  |
| `internal/store`    | the single writer, the read pool, the migrations                        | 1     |
| `internal/schema`   | the tables, fields and rules, read from the migrations and written to them | 2     |
| `internal/rules`    | the access rules, turned into parameterised SQL                         | 2     |
| `internal/api`      | the HTTP routes and the API description                                 | 1, 2  |
| `internal/auth`     | who calls: the sign-in, real or simulated                               | 2     |
| `internal/gen`      | the contract of the tables: its OpenAPI, the TypeScript types and client | 2     |
| `web`               | the administration interface, embedded                                  | 1     |
| `internal/realtime` | the WebSocket hub                                                       | 3     |
| `internal/files`    | the files, on the disk                                                  | 4     |
| `internal/jobs`     | the persisted queue, the scheduled tasks                                | 4     |
| `internal/sync`     | push, pull, compaction                                                  | on demand |
| `modules/<name>`    | `geo`, `duckdb`, then `mcp`, `crdt` on demand                           | 6 on  |

A project uses Amer in one of two ways (ADR-0014): the ready binary with its files, or its own binary
importing the package `github.com/amauryval/amer`, to add Go functions, hooks and business components.
Both behave alike. Only the root package and `modules/` can be imported from outside; the rest is
internal and may change freely.

A module uses the core through the root package, as a project's component does; the core never imports a
module.

### §2.1 What a project may do in Go

- **Start an instance**, with the same options as the binary, the settings of the sign-in included (§5.4). It stops cleanly when asked: the writes
  already accepted are answered first.
- **Add a function**: a name, served by `POST /api/rpc/{name}`. Two functions of one name stop the start.
  It is open to the public only when the block of a migration says so (§5.2).
- **Write**: create, update and delete records by table and `id`, several at once applying all or none.
  No SQL writes from Go outside a migration (§0 rule 4).
- **Read**: any SQL query, on the read-only pool.
- **Hook a write**, on one table. *Before*, inside the transaction: it sees the record before and after,
  may complete it, write others, or refuse with a code; it calls nothing slow. *After*, once committed: it
  can no longer refuse, and its failure is logged without undoing the write.
- **Plug a component**: a name, its migrations (§4.2), and the functions and hooks above. Two components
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
- **One database per instance**, `amer.db` in the work directory, in pure Go (ADR-0016). A second process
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

A table is created in the admin or written by hand in a migration, never both required. A record
always has an `id`, its instants of creation and update, and its `_version`. Its fields:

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
| file         | step 4                                                              |                               |
| geometry     | step 6                                                              |                               |

- **Required, unique, default** and the reference of a relation are in the SQL of the table. The rest
  (pattern, bounds, allowed values, what a delete does) is in the block of the migration (§4.2). A pattern
  matches the whole value.
- **A column the block does not describe** takes its type from its declaration: `TEXT`, `INTEGER`, `REAL`,
  or a relation when it references an `id`. Of another kind, it is left out of the API.
- **A list of relations** is kept in a table the engine makes, `_rel_<table>_<field>`, holding `record`,
  `position` and `target`; SQL reads of a project may join it. A list is always given whole, and may be empty: it is
  never required. It follows its table when a migration rebuilds or renames it, the block naming it again; a list
  that comes from another field, a list renamed or a relation, names it in `was`, in the block.
- **A write is refused with every problem found**, one per field, each a code with its parameters (§6.1).
  The constraints hold for every write, after the hooks have completed it. What the SQL of a table written by hand
  refuses beyond them (a check, a unique index on an expression) answers `invalid` alone.
- **A record still pointed at** is not deleted: `on_delete` says `refuse` (the default), `cascade` (delete
  what points at it) or `empty` (withdraw the pointer; refused for a required field). The engine does it
  through the write path, hooks and versions included; a foreign key with an action of its own (`ON DELETE`)
  is refused in a migration.

### §4.2 Migrations

A change made in the admin writes a numbered migration, which may also be written by hand. The
project keeps these files beside its front, in the directory it names, `migrations` by default. At start
the engine applies the missing ones and records them in `_migrations` with their fingerprint. The start
stops, naming the file, when one already applied was modified or has disappeared, when two have the same
number, or when a missing one comes before the last applied.

**One file per migration** (ADR-0020), `0001_<title>.sql`: SQL, then, when it says more than SQL can, a last
SQL comment opening with `/* amer` and holding JSON. The whole file stays valid for any SQLite tool. The
comment is the last thing of the file, and only one is accepted. For example:

```json
{
  "tables": {
    "notes": {
      "fields": {
        "status": { "type": "text", "values": ["draft", "published"] },
        "tags": { "type": "relations", "table": "tags", "on_delete": "empty" }
      },
      "api": true,
      "public": { "fields": ["title", "body", "tags"], "where": { "status": "published" } }
    }
  },
  "functions": { "contact": { "public": true } }
}
```

- Each key of a table (`fields`, `api`, `public`) replaces what an earlier migration said under that key; one
  left out keeps it, `null` withdraws it. A table dropped loses all of it. The project's blocks apply after those
  of the components, and may name their tables.
- An unknown key, an unknown field or table, a type that does not fit its column stops the migration, naming
  it. A function named there and absent from the binary is a warning.

**Each component has its own series**, numbered from 1 and recorded under its name, applied before the
project's, in the order the components are plugged in. Its tables are named `<component>_…`; a component
creating another name is refused, and so is a project's table taking a component's prefix. The prefix `_` is
the engine's, for a table, an index, a trigger or a view. A setting of the connection changed by a migration
is put back after it.

A table written by hand declares what every record has: `_rowid` (integer primary key), `id` (text,
required, unique), `created_at`, `updated_at` and `_version`, all required. A table without them is
refused.

At start, before any connection is accepted:

1. when a migration is missing and the database already exists, it is copied to `backups/` in the work
   directory; the last five of these copies are kept, and a copy whose migrations failed is removed;
2. in one transaction, the generated triggers are dropped, the migrations applied, the triggers
   generated again;
3. the foreign keys are checked, and the tables compared with those the last migration left: a table
   changed by another tool stops the start;
4. the schema version is recorded. On any error everything is undone and the server does not start.

`amer migrate` does the same and exits, without serving.

A change of type or constraint rebuilds the table, foreign keys switched off before the transaction.
The internal integer key is kept, since the spatial and full-text indexes use it.

**A change made in the running instance** (ADR-0021), in production as elsewhere and on a table already served:

- it is written as the project's next migration, in the directory of the migrations, then applied by the
  writer between two groups of writes, in one transaction. The new tables and rules serve the next request, without
  a restart. On any error the table stays as it was, no file is left, and the error is answered; a stop of the
  machine between the file and the table leaves the file, which the next start applies;
- it never copies the database, even when it loses values: the archives of step 4 are the way back;
- it names the schema version it was made from: another one in place is a conflict;
- without a directory, or in one that cannot be written, the schema is read only: the change is refused
  (`schema_read_only`). A project that embeds its migrations is in that case;
- everything of a table may be changed: its fields, their type, whether they are required or unique, their default, their
  constraints, its indexes and its rules. What SQLite does in one statement is done so; a type, a requirement or a
  default changed on an existing field rebuilds the table, its records, keys, versions and dates kept;
- a type changed converts each value that converts without loss, any other becoming empty and counted as lost: a number
  or a boolean to text (`true`, `false`), a text that is exactly one to it, `0` and `1` to a boolean, a day to its first
  instant, an instant to its day at midnight only, a text to a structured value and back, an `id` to a relation when its
  record exists. A relation made a list keeps its record as the only one of the list; a list made a relation keeps its
  first, the others being lost. No other type becomes a list, nor a list another type (`by_hand`);
- a table whose SQL holds what the engine would not write back (a check, a trigger, a generated column) is not rebuilt and
  loses no field: such a change takes a migration written by hand (`by_hand`). A table a Go hook names cannot be dropped
  (`in_use`);
- the table of a component changes by the component's migrations alone: the admin sets what is served of it (`api`,
  `public`), and nothing else (`component_table`);
- a directory that no longer holds the migrations applied, or holds one never applied, refuses every change, naming the
  file (`migrations_changed`);
- a deployment that brings back older files stops at the start, naming the missing one: the files made in
  production are brought back into the project, from the admin (`admin.md` §A2) or the server's directory.

There is no backward migration: a mistake is corrected by a new one. Restoring the backup is the last
resort, and changes the epoch (`sync.md` §S8).

What a migration does to offline clients is `sync.md` §S7.

### §4.3 System tables

| Table                         | Holds                                                                                                                                      | Step |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| `_meta`, `_migrations`        | the epoch, the schema version, the migrations applied and the tables each dropped                                                          | 1    |
| `_rel_<table>_<field>`        | the lists of relations (§4.1)                                                                                                              | 2    |
| `_scopes`, `_members`         | the scopes, their public visibility, the roles                                                                                             | 3    |
| `_users`, `_identities`       | local profiles, bound to a provider by `issuer` and `sub`                                                                                  | 3    |
| `_files`, `_jobs`             | files and tasks                                                                                                                            | 4    |
| `_audit`                      | the writes of the administrator                                                                                                            | 5    |
| `_changes`, `_clients`        | the sync journal and its clients (`sync.md` §S2)                                                                                           | on demand |

## §5 Rules — step 2

### §5.1 Who may do what

| Caller            | Known by                              | May                                                                        |
| ----------------- | ------------------------------------- | -------------------------------------------------------------------------- |
| the administrator | the sign-in (§5.4)                    | everything, tables not switched on included                                |
| a visitor         | nothing                               | what `public` opens, in reading (§5.2)                                     |

- A table is served to the visitors once its `api` is true. A table not served answers as if it did
  not exist.
- The rules are a closed list, turned into parameterised SQL; anything else is written in Go. Step 2
  knows `public`. Step 3 adds the members of a scope and the owner, with the accounts.

### §5.2 Public reads

A visitor reads public data without an account; an account serves only what a rule reserves.

- `public.where` names the value one or several columns must have, all of them: a draft is never
  served to a visitor. Empty, it opens every record, which the admin says in words.
- A visitor receives the `id` and the fields of `public.fields`, on every channel. They filter, sort and
  include by these fields alone: another one is refused as unknown, so that nothing hidden is guessed.
- A record that is not public answers as absent, whatever public record points at it; its `id` may show in a
  public field pointing at it.
- A page holds 200 records at most. The rate limit per IP comes with production (step 4).
- An anonymous write (a contact form) goes through a function opened to the public in the block, which
  checks what it receives.

### §5.3 The scope — step 3

A synchronised table puts each record in a scope: a personal space, a project, a team. The right to
read is decided for the whole scope, so the server does not evaluate a rule per record and per
subscriber, and a change of rights is one clear event.

What this costs: the synchronised tables of a scope all have the same readers, a different right
calls for another scope, and a relation between synchronised tables stays inside one scope. Tables
served by REST alone keep a rule per record.

### §5.4 The sign-in

The administrator signs in through an OIDC provider, with the owner's library `goauth` (ADR-0019): Pocket ID or
Zitadel, named by the settings of `project.md` §5.

- **In production**, the instance does not start without a provider, and names the setting that is missing. It does
  not start either when the provider cannot be reached.
- The server drives the whole flow; the browser holds a sealed `HttpOnly` cookie and no token of the provider, but for
  the one that names the session to end, given back to the provider at the logout. The cookie is the only way in: a
  token sent in a header is ignored.
  The provider is asked whether the session still holds, its answer kept 15 seconds, the roles 30: an account disabled
  there, or that lost the role, loses the administration within that time.
- A sign-in that fails comes back to the administration with its reason, `sign_in`: `expired` (not started here, or too
  long ago), `refused` by the provider, `failed`.
- The administrator is who holds, at the provider, the role `AUTH_ADMIN_ROLE` names, `admin` by default. Someone
  signed in without it is a visitor, and the administration tells them so.
- **In development**, the sign-in is simulated: signed out, one is a visitor; signing in, without any page nor
  password, makes one the administrator. A front under development is thus seen as its visitors see it. It takes
  both a binary built with the tag `authdemo` and `AUTH_DEMO`, refuses a provider configured beside it and a host that
  is not loopback, and answers only to a loopback name. The image is never built with that tag.

## §6 HTTP API — steps 1 and 2

One process serves the API and the admin on one port (ADR-0015).

| Route               | Serves                                                                            | Step |
| ------------------- | --------------------------------------------------------------------------------- | ---- |
| `/api/version`      | the version, the commit and its date, to anyone                                   | 1    |
| `/api/status`       | the state of the storage and the migrations (`admin.md` §A1), for the administrator | 1    |
| `/api/t/{table}`    | the records (§6.2)                                                                | 2    |
| `/api/batch`        | several writes, all or none (§6.2)                                                | 2    |
| `/api/schema`       | the tables, their fields and rules, and their changes, for the administrator (§6.3) | 2  |
| `/api/openapi.json` | the contract of the tables switched on, OpenAPI 3.1, for the administrator (ADR-0022) | 2 |
| `/api/rpc/{name}`   | the functions a project adds in Go, streamed if need be: for the administrator, and anyone when it is public | 1, 2 |
| `/api/auth/…`       | the sign-in: `config`, `session`, `login`, `callback`, `logout`, to anyone        | 2    |
| `/api/scopes`       | creation, members, invitations, visibility                                        | 3    |
| `/ws`               | change signals, then sync and presence                                            | 3    |
| `/api/files`        | upload and download, under the same rules as the data                             | 4    |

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
| 403    | `forbidden`          | the account is not the administrator's                                     |
| 403    | `host_refused`       | under the simulated sign-in, the request names a host that is not loopback (§5.4) |
| 403    | `origin_refused`     | a browser sends a write from another site                                  |
| 404    | `not_found`          | no such route, function or record                                          |
| 405    | `method_not_allowed` |                                                                            |
| 409    | `conflict`           | the version changed; `params.current` is the record in place, or the schema version |
| 409    | `referenced`         | a record still points at the one deleted; `params` name its `table` and `field` |
| 409    | `schema_read_only`, `by_hand`, `in_use`, `component_table`, `migrations_changed` | a change of the schema that cannot be made there (§4.2); `params` name the `table`, the `field` or the `file` |
| 422    | the hook's own code  | a hook, or a function, refused; `params` are its own                       |
| 500    | `internal`           | anything else, a panic included                                            |
| 503    | `unavailable`        | the instance is stopping, or the sign-in provider does not answer          |

A problem is `{"path": "…", "code": "…", "params": {…}}`, its path the field, or `writes[1].title` in a batch, and
empty when the whole body is not what was expected, its `type` then being `object`:

| Code                  | Params                | When                                                      |
| --------------------- | --------------------- | --------------------------------------------------------- |
| `required`            |                       | empty, or left out without a default                      |
| `type`                | `type`                | not a value of the field's type                           |
| `pattern`             | `pattern`             |                                                           |
| `min`, `max`          | `min`, `max`          | the length of a text, the value of a number               |
| `values`              | `values`              | not one of the allowed values                             |
| `unique`              | `fields`              | another record has it; for a unique index of several fields, the path is the first and `fields` names them all |
| `unknown_record`      | `table`               | a relation points at nothing                              |
| `duplicate`           |                       | a list of relations names a record twice; a parameter given twice |
| `unknown`, `read_only`|                       | no such field, parameter or operator, a `cursor` of another list; a field the engine sets |

A definition of a table (§6.3) is refused with the same codes, its paths being `name`, `fields.<name>`, or one of its
properties as `fields.<name>.default`, `indexes.<n>`, `public.fields.<name>` and `public.where.<name>`. A constraint the
records in place break adds their number in `params.records`.

A request body is 10 MiB at most (413, `too_large`). `GET /api/version` answers `version`, `commit`,
`build_date`. `GET /api/status` answers:

| Object      | Fields                                                                                                                     |
| ----------- | -------------------------------------------------------------------------------------------------------------------------- |
| `version`   | `version`, `commit`, `build_date`, `sqlite`                                                                                |
| `storage`   | `database_bytes`, `wal_bytes`, `writes`, `groups`, `mean_group_size`, `commit_median_ms`, `commit_p99_ms`                  |
| `schema`    | `version`, `epoch`, `migrations`: a list, the latest first, of `component` (empty for the project), `number`, `title`, `applied_at` |

### §6.2 The records — step 2

A record is an object of its fields: the system ones (`id`, `created_at`, `updated_at`, `_version`), then the
table's, a boolean as `true` or `false`, a structured value as itself, a relation as an `id`, a list as an array of `id`.

| Request                                | Body                                         | Answers                              |
| -------------------------------------- | -------------------------------------------- | ------------------------------------ |
| `GET /api/t/{table}`                   |                                              | `{"items": […], "next": "…"}`, `next` null on the last page |
| `GET /api/t/{table}/{id}`              |                                              | `{"item": {…}}`                      |
| `POST /api/t/{table}`                  | the fields, an `id` if the client made one   | 201, `{"item": {…}}`                 |
| `PATCH /api/t/{table}/{id}`            | the fields to change and the `_version` read | `{"item": {…}}`                      |
| `DELETE /api/t/{table}/{id}?_version=` |                                              | 204                                  |
| `POST /api/batch`                      | `{"writes": [{"op", "table", "id", "_version", "values"}, …]}`, 100 at most, `op` being `create`, `update` or `delete` | `{"items": […]}`, one per write, null for a delete |

- **Only the administrator writes**, on any table, switched on or not; a table that does not exist answers 404, and in
  a batch is a problem, `unknown`, at `writes[1].table`. A write takes no parameter but the `_version` of a delete.
- **The version is compulsory** on an update and a delete, 1 at least: a record changed since answers a conflict.
- **A batch applies all or none**, in the order given: a composed document is never half written. A write may
  name a record created earlier in the batch, by the `id` the client made. `create` takes `table`, `id` if the
  client made one and `values`; `update` all of them; `delete` no `values`. What is missing or out of place in the
  writes is told for all of them at once; after that, the first write refused stops the batch, and a failure
  without `params.problems` adds its rank to the answer, `{"code": "…", "params": {…}, "write": 1}`.
- A write answers, and a conflict shows, the record as a read gives it to the administrator.
- **Filters**: `filter[status]=draft`, or with an operator `filter[published_at][gte]=2026-01-01`; several
  apply together, the same one repeated included. Operators: `eq` (the default), `ne`, `lt`, `lte`, `gt`, `gte`, `in`
  (repeated, one of them), `null` (`true` or `false`), `has` for a list of relations: who points at a record is read so.
  An empty value is `ne` to any other, and neither lower nor greater. A day given for an instant is its first instant. A
  structured value takes `null` alone, a list `has` alone, a boolean or a relation no order. A request holds 500 values
  at most.
- **Sort**: `sort=-published_at,title`, `-` for descending, an empty value being the lowest; what is
  equal goes by `id`, descending. When absent, by `id` alone, which follows the creation: the latest first. A
  structured value and a list are not sorted on.
- **Pages**: `limit`, 50 by default and 200 at most, then `cursor` with the `next` received, the same filters and
  sort; another combination is refused. A record created or deleted meanwhile makes no other appear twice or go missing.
- **Include**: `include=tags,author` adds `"included": {"tags": {"<id>": {…}}}`, by table then `id`: the records
  the relations of the answer point at, one level deep, those alone the caller may read. A table with none has no
  entry. One record takes it too.
- `as=visitor` gives the administrator the exact answer a visitor receives. `as=admin` is refused to anyone else (401, or
  403), instead of the answer of a visitor: the administration reads so, and learns that its session ended.
- Any other parameter is refused, as an unknown field is, so that a filter misspelt never answers everything. Its problem
  has the parameter for path, `filter[status][gt]`. Of `sort`, `limit`, `cursor`, `include` and `as`, each is given once.

### §6.3 The schema — step 2

| Request                                   | Does                                                                          |
| ----------------------------------------- | ----------------------------------------------------------------------------- |
| `GET /api/schema`                         | the schema version, whether it can be changed here, the tables with their number of records, fields, indexes and rules, the functions |
| `PUT /api/schema/tables/{table}`          | creates the table, or brings it to the definition given; a field renamed names its former name in `was` |
| `DELETE /api/schema/tables/{table}`       | drops it; refused while another table points at it                            |
| `PUT /api/schema/functions/{name}`        | opens a function to the public, or closes it                                  |
| `GET /api/schema/migrations/{number}`     | the file of a migration of the project, to download                           |
| `POST /api/schema/tables/{table}/visitor` | the first page a visitor would receive under the `public` given, not saved    |

Each change carries the schema `version` it was made from, 0 for an instance without migration: in the body beside
`fields`, `indexes`, `api` and `public`, beside `public` for a function, as the parameter `version` for a drop. It answers
`{"version": …}`, the new one, or the same when nothing changes.

With `dry_run=true` it is only described, where the schema is read only too: `sql`, the migration that would be
written; `lost`, by field or table, the number of records holding a value that would go; `problems`, the constraints that
records in place break (§6.1). A definition gives all its fields: one left out is dropped, and a body without `fields` is
refused. A change with problems is refused, the same list in `params.problems`.

- **`GET /api/schema`** answers `version`; `read_only`, empty when the schema can be changed, else why, `no_directory` or
  `not_writable`; `tables`, by name, each as it is put, with its `records` and its `component`, empty for the project's;
  `functions`, by name, each with `public`, and `missing` when the schema opens one this binary does not have.
- A table that does not exist answers 404 to a drop. So does a function this binary does not have, unless it is public
  and is being closed.
- A refusal names what it is about: `params.table` for `component_table` and `in_use`, and `params.field` too for
  `by_hand`; `params.file` for `migrations_changed`; `params.version`, the one in place, for `conflict`.
- **The preview** takes `{"public": {…}}` and answers as `GET /api/t/{table}?as=visitor` would once these rules are saved
  and the table switched on. It takes no parameter; a `public` that names an unknown field is refused as in a definition.

### §6.4 The contract of the tables — step 2

Both are made from the schema, never from each other, and are the same text for the same schema.

**`GET /api/openapi.json`** describes, in OpenAPI 3.1, the routes of the tables switched on, `/api/batch` and the
functions open to the public. Of each table: the record the administrator reads, the one a visitor reads when `public`
opens it, what a create and an update take, and each filter its fields accept. Every constraint OpenAPI can say is said:
the type, what is required, the allowed values, the pattern, the bounds. Who may call an operation is in `x-access`:
`admin`, or `rules` when the rules of the table decide.

**`amer gen`** writes one TypeScript file from the project's migrations, without a running instance nor touching its
database; a project with its own binary calls the same from Go. The file depends on nothing and holds:

- the types of the records a visitor reads, by table: the public fields of the tables switched on, an empty value being
  `null` unless the field is required, the allowed values as a union. A table no visitor reads is not in it;
- a client: the list of a table, with its filters, sort, limit, cursor and included relations; one record; the call of a
  public function. A table, a field, an operator or a relation that does not exist does not compile;
- the failure it throws, with the status, the `code` and the `params` of §6.1. A network failure is left as it is.

The client reads as a visitor (`as=visitor`), whoever is signed in: a public page shows its administrator what everyone
sees. What an account reads and writes joins it with the accounts (step 3).

## §7 Identity — step 3

The sign-in of §5.4 knows the administrator alone. This step adds the accounts of the project's own users.

- An account is bound to the provider (`issuer`) and to who it names there (`sub`). Two identities are never merged on
  the word of an e-mail: a second one is attached from an open session.
- The `Origin` is checked on every write and on the WebSocket.
- Roles and scope members stay in the engine; the provider only says who is the administrator.
- Another provider than those of `goauth` is added there, not here.

## §8 Files — step 4

A file follows the rules of the record holding it. Files are served with `nosniff`, and those a
browser would run (HTML, SVG) as a download. A task removes the files nothing points at any more.
Files are backed up with the database, consistently with it.

The content is on the disk, in `files/` beside `amer.db`, under an internal identifier, never the name it
was sent with; `_files` holds that name, the type, the size, the digest and the date. The directory is never
served as such: every read goes through `/api/files` and its rules. Replacing a file writes a new one, then
moves the pointer in the database: an interruption leaves at worst a file nothing points at. Reduced images
are kept in a cache apart, made again when missing and left out of the backup. A backup copies the
database first, then the files, and no file is removed meanwhile.

## §9 Jobs — step 4

- A scheduler calls a Go function or an external address: a project's regular work, of which Amer
  knows nothing.
- Tasks and webhooks are delivered at least once: what they do can be repeated without harm. A task
  is recorded in the transaction of the write that causes it. Webhook signatures are checked.

## §10 Running it

- Rate limits per IP and per account; a maximum size of messages and files.
- A bounded send queue per connection: a client too slow is disconnected, then catches up.
- Open sessions are checked periodically and cut at once on revocation.
- Structured logs, and metrics: group size, commit latency, WAL size, connections.
- Backup and restore, files included, the restore tested automatically (step 4).

The targets, to be confirmed on a reference machine still to be fixed (2 vCPU, 4 GB, SSD for
instance). The first is measured by the benchmark kept in the repository:

| Measure                               | Target         |
| ------------------------------------- | -------------- |
| Durable writes per second, 16 clients | 2 000          |
| Read by id, p99                       | 10 ms          |
| From a write to its signal, p99       | 100 ms         |
| Idle WebSocket connections            | 10 000         |
| Start                                 | less than 1 s  |

The same scenario, at the same durability, is run against PocketBase for comparison, at the
review of step 4.

## §11 Beyond the core

Handled by a module or a service beside Amer, only when an application asks for it:

| Case                                     | Answer                                                                                                                                  |
| ---------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------- |
| Continuous writes (sensors, GPS)         | batches to a separate SQLite database, outside the sync journal, purged and archived; beyond, a dedicated service                       |
| Heavy analysis, large geographic volumes | DuckDB then PostGIS (`modules.md` §M2), computed in background tasks                                                                    |
| Several servers, high availability       | first replication and automated restore, then applications spread over instances, then PostgreSQL as a second engine                     |
| Fine-grained sharing                     | one scope per shared object                                                                                                             |
| Payments, notifications, live video      | an external service, its webhooks handled by the task queue                                                                             |
