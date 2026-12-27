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
| `cmd/amer`          | the ready binary, a thin `main` over the root package: `serve`, `migrate`, then `gen` and `backup verify` | 1     |
| `internal/store`    | the single writer, the read pool, the migrations                        | 1     |
| `internal/schema`   | the tables, fields, rules and channels, the generated triggers          | 1, 2  |
| `internal/rules`    | the access rules, turned into parameterised SQL                         | 2     |
| `internal/api`      | the HTTP routes and the API description                                 | 1, 2  |
| `web`               | the administration interface, embedded                                  | 1     |
| `internal/auth`     | the OIDC client, the sessions                                           | 3     |
| `internal/realtime` | the WebSocket hub                                                       | 3     |
| `internal/files`    | the files, on disk or S3                                                | 4     |
| `internal/jobs`     | the persisted queue, the scheduled tasks                                | 4     |
| `internal/sync`     | push, pull, compaction                                                  | 9     |
| `modules/<name>`    | `geo`, `duckdb`, `mcp`, `crdt`                                          | 6 on  |

A project uses Amer in one of two ways (ADR-0014): the ready binary with its files, or its own binary
importing the package `github.com/amauryval/amer`, to add Go functions, hooks and business components.
Both behave alike. Only the root package and `modules/` can be imported from outside; the rest is
internal and may change freely.

A module uses the core through the root package, as a project's component does; the core never imports a
module.

### §2.1 What a project may do in Go

- **Start an instance**, with the same options as the binary. It stops cleanly when asked: the writes
  already accepted are answered first.
- **Add a function**: a name, served by `POST /api/rpc/{name}`. Two functions of one name stop the start.
  Until step 2 lets it be opened, a function is the administrator's, like the rest (§0 rule 3).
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

| Type       | Holds                                                                                  |
| ---------- | -------------------------------------------------------------------------------------- |
| text       | with an optional pattern, length bounds, list of allowed values                         |
| number     | integer or decimal, with optional bounds                                                |
| boolean    |                                                                                        |
| date       | a day, or an instant with its zone                                                      |
| structured | a JSON value that is part of the record, such as a list of `{ label, value }`           |
| relation   | one record of a table, or an ordered list of them; what a delete does to it is declared |
| file       | step 4                                                                                 |
| geometry   | step 6                                                                                 |

A field may be required, unique, and have a default. A write is refused with every problem found, one
per field path, each a code with its parameters. A relation to an unknown record is refused, and a
record still pointed at is not deleted unless its relation says so (refuse, delete with it, or
empty).

### §4.2 Migrations

A change made in the admin (step 2) writes a numbered migration, which may also be written by hand. The
project keeps these files beside its front, in the directory it names, `migrations` by default. At start
the engine applies the missing ones and records them in `_migrations` with their fingerprint. The start
stops, naming the file, when one already applied was modified or has disappeared, when two have the same
number, or when a missing one comes before the last applied.

**One file per migration** (ADR-0017), `0001_<title>.sql`: SQL, then, when it changes rules or channels,
a last SQL comment opening with `/* amer` and holding TOML. The whole file stays valid for any SQLite tool.
Step 2 gives the TOML its content; before it, a file holding that block is refused rather than ignored.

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

There is no backward migration: a mistake is corrected by a new one. Restoring the backup is the last
resort, and changes the epoch (`sync.md` §S8). In production the schema is locked by default; an
option unlocks it for small projects.

What a migration does to offline clients is `sync.md` §S7.

### §4.3 System tables

| Table                         | Holds                                                                                                                                      | Step |
| ----------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------ | ---- |
| `_meta`, `_migrations`        | the epoch, the schema version, the migrations applied                                                                                      | 1    |
| `_scopes`, `_members`         | the scopes, their public visibility, the roles                                                                                             | 2, 3 |
| `_tokens`                     | service tokens, hashed, with expiry and revocation                                                                                         | 2    |
| `_users`, `_identities`       | local profiles, bound to a provider by `issuer` and `sub`                                                                                  | 3    |
| `_sessions`                   | sessions, hashed, with expiry and revocation                                                                                               | 3    |
| `_files`, `_jobs`             | files and tasks                                                                                                                            | 4    |
| `_audit`                      | the writes of the administrator and of the assistants                                                                                      | 5, 8 |
| `_changes`, `_clients`        | the sync journal and its clients (`sync.md` §S2)                                                                                           | 9    |

## §5 Rules — step 2

### §5.1 Access rules

A table has one rule per action: `read`, `create`, `update`, `delete`. The project's files hold them
as the admin saves them; writing them by hand stays possible. For example:

```toml
[tables.notes]
scope = "space_id"

[tables.notes.rules]
read   = "member(scope)"
create = "member(scope, 'editor')"
update = "member(scope, 'editor')"
delete = "member(scope, 'owner')"
```

- A missing rule forbids the action.
- A rule is one of a closed list of predicates (`public`, `member`, `owner`, `admin`), turned into
  parameterised SQL; anything else is written in Go. This closed list is the roadmap's proposal.
- `update` is checked on the state before and the state after.
- Moving a record to another scope needs the right to delete in the former and to create in the
  latter.

### §5.2 Public reads

A visitor reads public data without an account; an account serves only what a rule reserves.

- `public()` opens a table, with a filter on a column, such as `status = 'published'`: a draft is
  never served to a visitor.
- A visitor receives only the columns of `public_fields`, on every channel. Without that list,
  nothing is exposed.
- Anonymous access has a rate limit per IP and a maximum number of connections. Behind a proxy, the
  forwarded IP is believed only when the proxy is declared.
- An anonymous write (a contact form) goes through a dedicated function, validated and strictly
  limited.

### §5.3 The scope

A synchronised table puts each record in a scope: a personal space, a project, a team. The right to
read is decided for the whole scope, so the server does not evaluate a rule per record and per
subscriber, and a change of rights is one clear event.

What this costs: the synchronised tables of a scope all have the same readers, a different right
calls for another scope, and a relation between synchronised tables stays inside one scope. Tables
served by REST alone keep a rule per record. Every table has a scope internally, an invisible
`default` one when the project declares none (the roadmap's proposal).

## §6 HTTP API — steps 1 and 2

One process serves the API and the admin on one port (ADR-0015).

| Route               | Serves                                                                            | Step |
| ------------------- | --------------------------------------------------------------------------------- | ---- |
| `/api/version`      | the version, the commit and its date, to anyone                                   | 1    |
| `/api/status`       | the state of the storage and the migrations (`admin.md` §A1), for the administrator | 1    |
| `/api/t/{table}`    | the records: read, create, update, delete, filters, sort, pagination by cursor    | 2    |
| `/api/schema`       | tables, fields, rules and channels, for the administrator                         | 2    |
| `/api/tokens`       | revocable tokens for scripts, services and MCP clients                            | 2    |
| `/api/openapi.json` | the contract, generated from the tables                                           | 2    |
| `/api/rpc/{name}`   | the functions a project adds in Go, streamed if need be                           | 1    |
| `/api/auth/…`       | the OIDC redirection and return, sign-out, the current session                    | 3    |
| `/api/scopes`       | creation, members, invitations, visibility                                        | 3    |
| `/ws`               | change signals, then sync and presence                                            | 3    |
| `/api/files`        | upload and download, under the same rules as the data                             | 4    |
| `/mcp`              | the MCP server (`modules.md` §M4)                                                 | 8    |

- An update carries the version it was made from: a record changed since answers a conflict with the
  current one.
- Several writes sent together apply all or none: a composed document is never half written.
- A new or changed table answers without a restart.
- `amer gen` writes the TypeScript types and client of a project's tables.

### §6.1 What every answer obeys — step 1

A failure answers `{"code": "…", "params": {…}}`, `params` left out when empty; its cause goes to the log
alone.

| Status | Code                 | When                                                                       |
| ------ | -------------------- | -------------------------------------------------------------------------- |
| 400    | `invalid`            | the write names an unknown table or column, gives a column the engine sets or a value it cannot store, or breaks a constraint |
| 403    | `host_refused`       | the request names a host the instance does not answer to (`project.md` §4) |
| 403    | `origin_refused`     | a browser sends a write from another site                                  |
| 404    | `not_found`          | no such route, function or record                                          |
| 405    | `method_not_allowed` |                                                                            |
| 409    | `conflict`           | the version changed; `params.current` is the record in place               |
| 422    | the hook's own code  | a hook, or a function, refused; `params` are its own                       |
| 500    | `internal`           | anything else, a panic included                                            |
| 503    | `unavailable`        | the instance is stopping                                                   |

A request body is 10 MiB at most (413, `too_large`). `GET /api/version` answers `version`, `commit`,
`build_date`. `GET /api/status` answers:

| Object      | Fields                                                                                                                     |
| ----------- | -------------------------------------------------------------------------------------------------------------------------- |
| `version`   | `version`, `commit`, `build_date`, `sqlite`                                                                                |
| `storage`   | `database_bytes`, `wal_bytes`, `writes`, `groups`, `mean_group_size`, `commit_median_ms`, `commit_p99_ms`                  |
| `schema`    | `version`, `epoch`, `migrations`: a list, the latest first, of `component` (empty for the project), `number`, `title`, `applied_at` |

## §7 Identity — step 3

The engine is a plain OIDC client and depends on no provider: Pocket ID, Authentik, Keycloak,
Zitadel, Google or another that follows the standard. A project declares one or several:

```toml
[[auth.providers]]
name              = "pocketid"
issuer            = "https://id.example.com"
client_id         = "my-app"
client_secret_env = "OIDC_SECRET"
```

- Authorization Code flow with PKCE, `state` and `nonce` checked. The engine then opens its own
  session, a random token stored hashed: neither the requests nor a revocation depend on the
  provider.
- An account is bound to `issuer` and `sub`. Two identities are never merged on the word of an
  e-mail: a second one is attached from an open session.
- The browser is authenticated by an `HttpOnly`, `SameSite=Lax` cookie, and the `Origin` is checked on
  every write and on the WebSocket; the other clients by the `Authorization` header.
- Roles and scope members stay in the engine. The first administrator is named on the command line.
- When the provider is down, a one-time link made on the command line opens the administration. The
  same link opens it before step 3.
- An account disabled at the provider keeps its local session until it expires: sessions are short,
  or revoked explicitly.
- An OAuth2 service without OIDC, such as GitHub, needs an adapter of its own.

## §8 Files — step 4

A file follows the rules of the record holding it. Files are served with `nosniff`, and those a
browser would run (HTML, SVG) as a download. A task removes the files nothing points at any more.
Files are backed up with the database, consistently with it.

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
