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
5. **The schema lives in the database** (ADR-0023), and nowhere else: no file is written, no history kept.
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
| `cmd/amer`          | the ready binary, a thin `main` over the root package: `serve`, `gen`, then `backup verify` | 1, 2  |
| `internal/store`    | the single writer, the read pool, the changes of the schema             | 1     |
| `internal/schema`   | the tables, fields and rules, and the SQL that changes them            | 2     |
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
  It is open to the public only when the schema says so (§5.2).
- **Write**: create, update and delete records by table and `id`, several at once applying all or none.
  No SQL writes from Go outside a component's files (§0 rule 4).
- **Read**: any SQL query, on the read-only pool.
- **Hook a write**, on one table. *Before*, inside the transaction: it sees the record before and after,
  may complete it, write others, or refuse with a code; it calls nothing slow. *After*, once committed: it
  can no longer refuse, and its failure is logged without undoing the write.
- **Send a message** (step 3) on a channel the project names before the start, declaring who may follow it: `anyone`,
  every account, or the members of a scope, each message then naming the scope (§6.6).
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
| file         | step 4                                                              |                               |
| geometry     | step 6                                                              |                               |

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
the fields, what is served and the functions open to the public. For example:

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
      "accounts": { "access": "scope", "write": ["title", "body", "status", "tags"] },
      "realtime": true
    }
  },
  "functions": { "contact": { "public": true } }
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
- the table of a component is changed by the component alone: the admin sets what is served of it (`api`, `public`, `accounts`, `realtime`), and
  nothing else (`component_table`).

A mistake is corrected by another change, or by restoring a backup, which changes the epoch (`sync.md` §S8).

### §4.3 The tables of a component

A component holds its tables in the program, as numbered SQL files, `0001_<title>.sql`, applied at the start and never
shown to the user. Its tables are named `<component>_…`: a component creating another name is refused, and so is a table
of the project taking the prefix of a component. The prefix `_` is the engine's, for a table, an index, a trigger or a
view.

- **One file** is SQL, then, when it says more than SQL can, a last SQL comment opening with `/* amer` and holding the
  JSON of §4.2, the only one of the file. Each key of a table (`fields`, `api`, `public`, `accounts`, `realtime`) replaces what an earlier file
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
On any error everything is undone and the server does not start. A database that already exists is first copied to
`backups/` in the work directory; the last five of these copies are kept, and a copy whose files failed is removed.

What a change of the schema does to offline clients is `sync.md` §S7.

### §4.4 System tables

| Table                         | Holds                                                                                                                                      | Step |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| `_meta`, `_migrations`        | the epoch, the schema version, the rules of the tables; the files applied of each component                                                 | 1    |
| `_rel_<table>_<field>`        | the lists of relations (§4.1)                                                                                                              | 2    |
| `_accounts`                   | the accounts: the provider's `issuer` and `sub`, the name, the e-mail, whether disabled (§7)                                              | 3    |
| `_scopes`, `_members`, `_invitations` | the scopes, the role of each account in them, the invitations pending (§5.3)                                                      | 3    |
| `_files`, `_jobs`             | files and tasks                                                                                                                            | 4    |
| `_audit`                      | the writes of the administrator                                                                                                            | 5    |
| `_changes`, `_clients`        | the sync journal and its clients (`sync.md` §S2)                                                                                           | on demand |

## §5 Rules — steps 2 and 3

### §5.1 Who may do what

| Caller            | Known by                              | May                                                                        |
| ----------------- | ------------------------------------- | -------------------------------------------------------------------------- |
| the administrator | the sign-in (§5.4)                    | everything, tables not switched on included, when asking as such (§6.2)    |
| an account        | the sign-in, without the role         | what `accounts` opens (§5.3)                                               |
| a visitor         | nothing                               | what `public` opens, in reading (§5.2)                                     |

- A table is served to the visitors and the accounts once its `api` is true. A table not served answers as if it did
  not exist.
- The rules are a closed list, turned into parameterised SQL: `public` and `accounts`. Anything else is written in Go.
- The administrator has an account like anyone else: a front shows them what this account may read, and the
  administration alone shows everything.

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

### §5.3 The accounts and the scopes — step 3

`accounts` says, table by table, what an account may do beyond the public reads:

| `access` | An account                                                                                                    |
| -------- | ------------------------------------------------------------------------------------------------------------- |
| absent   | reads what a visitor reads, and writes nothing                                                                |
| `read`   | reads every record, all its fields                                                                            |
| `scope`  | reads and writes the records of its scopes, by its role in each; `write` lists the fields it may write        |

**A scope** is a space holding records, and one mechanism serves one's own records and the shared ones (ADR-0024):

- **The personal scope** is made with the account, its only member, for good. A record an account creates goes there
  unless the write names another scope.
- **A shared scope** has a name and is created by the administrator alone. Its members have one of three roles, the same
  everywhere: `reader` reads; `editor` also creates, changes and deletes any record of the scope; `owner` also renames
  the scope, invites, withdraws a member and changes a role. The administrator does all of it on every scope.
- A member may leave. The last owner cannot leave, be withdrawn nor lose the role, but by the administrator.
- A scope is deleted by the administrator alone, once it holds no record.

**A record in a scope** carries it in `_scope`, a column the table gains when its access becomes `scope`:

- The records already there have none: the administrator alone reads them, but for what `public` opens, until they put
  them in a scope. Leaving the access `scope` keeps the column and its values.
- A component's table declares `_scope` in its files; without it, the access `scope` is refused (`component_table`).
- A record of a scope points only at records of the same scope, or of a table without scopes; any other, and one its
  author cannot read, is an `unknown_record`, so that nothing hidden is guessed.
- A unique field, or index, is unique within the scope, the records without one counting together. A change of access
  that breaks a uniqueness is refused as a new constraint is (§4.2). What a component's SQL declares unique stays so
  for the whole table.
- A record moves to another scope, by its `_scope`, when the caller may write in both. It is refused while a relation
  ties it to the former one, in either direction.
- `public` applies on top: a published record is read by the visitors whatever its scope, unless this scope is closed
  (§7).

**An invitation** is a token for one scope and one role, made by an owner. It is used once, expires after 7 days, may
be withdrawn before, and is shown when made and never again, only its digest being kept. Whoever opens it signs in, then
accepts. One used, expired, withdrawn or unknown answers the same, `not_found`; accepted by a member, it changes nothing
and is not used up. Its link is the root of the front with the token after `#`, `/#invitation=<token>`, which no server
logs.

### §5.4 The sign-in

The administrator signs in through an OIDC provider, with the owner's library `goauth` (ADR-0019): Pocket ID or
Zitadel, named by the settings of `project.md` §5.

- **In production**, the instance does not start without a provider's settings, and names the one that is missing.
- **When the provider does not answer** (ADR-0026), at the start or later, the instance runs and serves the visitors;
  what needs a session answers `unavailable`. It asks again by itself, a minute apart at most, and the sign-in comes
  back without a restart. There is no other way in: a provider lost for good is replaced by another in the settings,
  whose administrator's role opens the administration at once, and the accounts are attached to it again (§7).
- The server drives the whole flow; the browser holds a sealed `HttpOnly` cookie and no token of the provider, but for
  the one that names the session to end, given back to the provider at the logout. The cookie is the only way in: a
  token sent in a header is ignored.
  The provider is asked whether the session still holds, its answer kept 15 seconds, the roles 30: an account disabled
  there, or that lost the role, loses the administration within that time.
- A sign-in and a sign-out come back to the path of this instance given in `return_to`, the administration by default,
  a cookie keeping it meanwhile; the provider returns from a sign-out to `/api/auth/signed-out`.
- A sign-in that fails comes back there with its reason, `sign_in`: `expired` (not started here, or too
  long ago), `refused` by the provider, `failed`.
- The administrator is who holds, at the provider, the role `AUTH_ADMIN_ROLE` names, `admin` by default. Someone
  signed in without it has an account (§7) and no access to the administration, which tells them so.
- **In development**, the sign-in is simulated: signed out, one is a visitor; signing in shows a page
  offering three accounts by their names alone, without a password: the administrator, and two without the role, so that one is seen not to
  read the other's data. A front under development is thus seen as its visitors see it. It takes
  both a binary built with the tag `authdemo` and `AUTH_DEMO`, refuses a provider configured beside it and a host that
  is not loopback, and answers only to a loopback name. The image is never built with that tag.

## §6 HTTP API — steps 1 and 2

One process serves the API and the admin on one port (ADR-0015).

| Route               | Serves                                                                            | Step |
| ------------------- | --------------------------------------------------------------------------------- | ---- |
| `/api/version`      | the version, the commit and its date, to anyone                                   | 1    |
| `/api/status`       | the state of the storage (`admin.md` §A1), for the administrator | 1    |
| `/api/t/{table}`    | the records (§6.2)                                                                | 2    |
| `/api/batch`        | several writes, all or none (§6.2)                                                | 2    |
| `/api/schema`       | the tables, their fields and rules, and their changes, for the administrator (§6.3) | 2  |
| `/api/openapi.json` | the contract of the tables switched on, OpenAPI 3.1, for the administrator (ADR-0022) | 2 |
| `/api/rpc/{name}`   | the functions a project adds in Go, streamed if need be: for the administrator, and anyone when it is public | 1, 2 |
| `/api/auth/…`       | the sign-in: `config`, `session`, `login`, `callback`, `logout`, `signed-out`, to anyone | 2    |
| `/api/me`           | the account of the caller and its scopes (§7)                                     | 3    |
| `/api/accounts`     | the accounts, for the administrator (§7)                                          | 3    |
| `/api/scopes`       | the scopes, their members and invitations (§6.5)                                  | 3    |
| `/api/invitations/accept` | the entry in a scope, for an account (§6.5)                                 | 3    |
| `/ws`               | the change signals and the messages of the project (§6.6)                         | 3    |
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
| 403    | `forbidden`          | the account is not the administrator's, or its role does not allow the write |
| 403    | `disabled`           | the account is disabled (§7)                                               |
| 403    | `host_refused`       | under the simulated sign-in, the request names a host that is not loopback (§5.4) |
| 403    | `origin_refused`     | a browser sends a write from another site                                  |
| 404    | `not_found`          | no such route, function or record                                          |
| 405    | `method_not_allowed` |                                                                            |
| 409    | `conflict`           | the version changed; `params.current` is the record in place, or the schema version |
| 409    | `referenced`         | a record still points at the one deleted; `params` name its `table` and `field` |
| 409    | `unsupported`, `in_use`, `component_table` | a change of the schema that cannot be made (§4.2); `params` name the `table` and the `field` |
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
| `schema`    | `version`, `epoch` |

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

- **A write is made by the account** of the caller, within §5.3, or with `as=admin` by the administrator, on any table,
  switched on or not. A table the caller has no access to answers 404, and in a batch is a problem, `unknown`, at
  `writes[1].table`. A write takes no parameter but `as` and the `_version` of a delete.
- **An account** gets 404 for a record it cannot read, 403 for one its role only reads, and the problem `read_only` for a
  field it may not write. `_scope`, on a table that has it, is given on a creation, or on an update to move the record.
- **The version is compulsory** on an update and a delete, 1 at least: a record changed since answers a conflict.
- **A batch applies all or none**, in the order given: a composed document is never half written. A write may
  name a record created earlier in the batch, by the `id` the client made. `create` takes `table`, `id` if the
  client made one and `values`; `update` all of them; `delete` no `values`. What is missing or out of place in the
  writes is told for all of them at once; after that, the first write refused stops the batch, and a failure
  without `params.problems` adds its rank to the answer, `{"code": "…", "params": {…}, "write": 1}`.
- A write answers, and a conflict shows, the record as a read gives it to its author.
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
- **Who reads** is said by `as`, for each table read, the included ones too. `visitor`, the default: what anyone reads,
  whoever is signed in. `account`: what `accounts` opens to the caller, every field and `_scope` included, or what a
  visitor reads where it opens nothing. `admin`: everything. `account` is refused to who is signed out (401), `admin` to
  anyone but the administrator (401, or 403), instead of the answer of a visitor: a front learns so that its session ended.
- Any other parameter is refused, as an unknown field is, so that a filter misspelt never answers everything. Its problem
  has the parameter for path, `filter[status][gt]`. Of `sort`, `limit`, `cursor`, `include` and `as`, each is given once.

### §6.3 The schema — step 2

| Request                                   | Does                                                                          |
| ----------------------------------------- | ----------------------------------------------------------------------------- |
| `GET /api/schema`                         | the schema version, the tables with their number of records, fields, indexes and rules, the functions |
| `PUT /api/schema/tables/{table}`          | creates the table, or brings it to the definition given; a field or a table renamed gives its former name in `was` |
| `DELETE /api/schema/tables/{table}`       | drops it; refused while another table points at it                            |
| `PUT /api/schema/functions/{name}`        | opens a function to the public, or closes it                                  |
| `POST /api/schema/tables/{table}/visitor` | the first page a visitor would receive under the `public` given, not saved    |

Each change carries the schema `version` it was made from, 0 for an instance without any table yet: in the body beside
`fields`, `indexes`, `api`, `public`, `accounts` and `realtime`, beside `public` for a function, as the parameter `version` for a drop. It answers
`{"version": …}`, the new one, or the same when nothing changes.

With `dry_run=true` it is only described: `changes`, false when there is nothing to change; `lost`, by field or table, the number of records holding a value that would go; `problems`, the constraints that
records in place break (§6.1). A definition gives all its fields: one left out is dropped, and a body without `fields` is
refused. A change with problems is refused, the same list in `params.problems`.

- **`GET /api/schema`** answers `version`; `tables`, by name, each as it is put, with its `records` and its `component`, empty for the project's;
  `functions`, by name, each with `public`, and `missing` when the schema opens one this binary does not have.
- A table that does not exist answers 404 to a drop. So does a function this binary does not have, unless it is public
  and is being closed.
- A refusal names what it is about: `params.table` for `component_table` and `in_use`, and `params.field` too for
  `unsupported`; `params.version`, the one in place, for `conflict`.
- **The preview** takes `{"public": {…}}` and answers as `GET /api/t/{table}?as=visitor` would once these rules are saved
  and the table switched on. It takes no parameter; a `public` that names an unknown field is refused as in a definition.

### §6.4 The contract of the tables — step 2

Both are made from the schema, never from each other, and are the same text for the same schema.

**`GET /api/openapi.json`** describes, in OpenAPI 3.1, the routes of the tables switched on, `/api/batch` and the
functions open to the public. Of each table: the record the administrator reads, the one a visitor reads when `public`
opens it, what a create and an update take, and each filter its fields accept. Every constraint OpenAPI can say is said:
the type, what is required, the allowed values, the pattern, the bounds. Who may call an operation is in `x-access`:
`admin`, or `rules` when the rules of the table decide.

**`amer gen`** writes one TypeScript file from the database of the work directory, which it only reads, whether the
instance runs or not; without a database it fails and leaves the former file. A project with its own binary calls the same from Go. The file depends on nothing and holds:

- the types of the records a visitor reads, by table: the public fields of the tables switched on, an empty value being
  `null` unless the field is required, the allowed values as a union. A table no visitor reads is not in it;
- a client: the list of a table, with its filters, sort, limit, cursor and included relations; one record; the call of a
  public function. A table, a field, an operator or a relation that does not exist does not compile;
- the failure it throws, with the status, the `code` and the `params` of §6.1. A network failure is left as it is.

The client reads as a visitor unless told to read as the account: a public page shows its administrator what everyone
sees. For the accounts (step 3), the file also holds the types of the records an account reads, creates and updates, and
the client their writes and batches, `/api/me`, the scopes, the invitations, and the subscription of §6.6, which connects
again by itself. It never asks as the administrator.

### §6.5 The scopes — step 3

| Request                                        | Does                                                             | For              |
| ---------------------------------------------- | ---------------------------------------------------------------- | ---------------- |
| `GET /api/scopes`                              | every scope, with its kind, its state, its members and records counted | administrator |
| `POST /api/scopes`                             | creates a shared one: `name`, and the account of its `owner` if chosen | administrator |
| `PATCH /api/scopes/{id}`                       | renames it                                                       | owner            |
| `DELETE /api/scopes/{id}`                      | deletes it; 409 `in_use` while it holds a record                 | administrator    |
| `GET /api/scopes/{id}/members`                 | the members: `account`, `name`, `role`                           | member           |
| `PATCH`, `DELETE /api/scopes/{id}/members/{account}` | changes the `role`; withdraws the member, or leaves       | owner, or oneself to leave |
| `GET`, `POST /api/scopes/{id}/invitations`     | those pending; a new one for a `role`, answering its `token` and `expires_at` | owner |
| `DELETE /api/scopes/{id}/invitations/{invitation}` | withdraws it                                                 | owner            |
| `POST /api/invitations/accept`                 | enters the scope with a `token`, and answers it with the role    | account          |

A scope the caller is not a member of answers 404. The administrator does everything here. What would leave a shared
scope without an owner answers 409, `last_owner`; a personal scope is neither renamed, shared nor deleted, 409,
`personal_scope`.

### §6.6 Real time — step 3

One WebSocket, `/ws` (ADR-0025), its caller chosen by `as` as in §6.2. A connection says what it follows, each message
replacing the former one, and is told that something changed, never what:

| From   | Message                                                                | Says                                         |
| ------ | ---------------------------------------------------------------------- | -------------------------------------------- |
| client | `{"type": "subscribe", "tables": ["a"], "channels": ["b"]}`            | what it follows                              |
| server | `{"type": "subscribed"}`                                               | from now on, no change is missed             |
| server | `{"type": "refused", "code": "…", "params": {…}}`                      | nothing is followed: a table or channel is absent for this caller |
| server | `{"type": "changed", "table": "a"}`                                    | the table is to be read again                |
| server | `{"type": "message", "channel": "b", "data": …}`                       | a message of the project                     |

- **Switched on by table**, `realtime` in the rules, off at first; a table that is off is refused as an absent one.
- **A signal goes to who could read the record before the write or can after it**, and for a visitor only when what
  they see changes: a draft, or a hidden field, tells no visitor anything. It leaves after the commit.
- Signals of one table that wait for a connection are one, so that none is lost to a slow client. When what a connection
  may read changes (its scopes, the rules), its tables are signalled too.
- **A project's messages** are sent from Go (§2.1), in order, to those connected; they are not kept. A client with 64 of
  them waiting is disconnected. It then connects again, subscribes, and reads its tables again.
- **A connection is cut at once** when its account is disabled or deleted in Amer, and within 15 seconds when the
  provider ends the session or no longer answers. One whose session has to be renewed is closed too, and connects again.
- The `Origin` is checked at the opening. A message from a client is 64 KiB at most.

## §7 Accounts — step 3

- **Whoever the provider lets sign in has an account**, made at the first sign-in with its personal scope. Who may sign
  in is decided at the provider.
- An account is bound to the provider (`issuer`) and to who it names there (`sub`), never by an e-mail. Amer keeps
  beside them the name and the e-mail, brought up to date when the provider's change. The e-mail is shown to the administrator and to the
  person alone; the name, to the members of their shared scopes too.
- Roles in the scopes stay in the engine; the provider only says who is the administrator.
- **Disabled** by the administrator, an account is refused at once, its connections included; its records and roles are
  kept, what is published stays so, and it may be enabled again. The provider's own refusal takes the time of §5.4.
- **Deleted** by the administrator, an account loses its identity, its name, its e-mail and its roles. Its personal scope
  is closed: the administrator alone reads its records, those published included. What it wrote in a shared scope stays
  there. The same person signing in later gets a new, empty account.
- **Attached again**: after a change of provider, the administrator gives a former account the identity of the new one
  the person got by signing in; the new one disappears, and is refused if it holds a record or a role (`in_use`).
- The administrator can neither disable nor delete their own account, nor attach it to another (409, `own_account`).
- The `Origin` is checked on every write and on the WebSocket.
- Another provider than those of `goauth` is added there, not here.

| Request                            | Does                                                                                      |
| ---------------------------------- | ----------------------------------------------------------------------------------------- |
| `GET /api/me`                      | the caller's `id`, `name`, `email`, and `scopes`: `id`, `name`, `role`, `personal`        |
| `GET /api/accounts`                | the accounts, the latest first, `q` searching the name and the e-mail, `limit` and `cursor` as in §6.2 |
| `PATCH /api/accounts/{id}`         | `disabled`, true or false                                                                 |
| `POST /api/accounts/{id}/attach`   | takes the identity of the account `from`                                                  |
| `DELETE /api/accounts/{id}`        | deletes it                                                                                |

An account is `id`, `name`, `email`, `issuer`, `disabled`, `created_at`, `seen_at`, the instant of its last request to
the hour, and `scopes` as in `/api/me`; a personal scope has an empty name and the role `owner`. The list answers
`{"items": […], "next": …}`, a change and an attachment `{"item": {…}}`, a deletion 204.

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
