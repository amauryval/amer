# Specifications

The target state of Amer, written in English. The specs are the authority on behaviour:
`docs/architecture.md` maps where it lives in the code. They come from the owner's source
specification and roadmap; from here on, this directory is the one kept up to date.

| Path           | Specifies                                                                      |
| -------------- | ------------------------------------------------------------------------------ |
| `ROADMAP.md`   | the order of the work, the questions of each step, the journal of decisions    |
| `engine.md`    | the core: storage, schema, rules, API, identity, files, jobs                   |
| `engine-files.md` | its part on the files: rights, routes, reduced images, disk                  |
| `engine-settings.md` | instance settings, defaults and archive retention preview |
| `engine-archives.md` | its part on the archives: content, retention, storage, restore          |
| `engine-migrations.md` | its part on the migrations a project gives: files, start, record    |
| `engine-versions.md` | its part on the APIs and their versions: contract, addresses, administration |
| `engine-geometry.md` | its part on the geometries: field, changes, reading by rectangle        |
| `engine-backends.md` | optional PostgreSQL/PostGIS primary database backend; DuckDB remains       |
| `engine-views.md` | proposed native SQL views, their lifecycle and administration                  |
| `admin.md`     | the administration interface                                                   |
| `modules.md`   | the optional parts: DuckDB, geographic services, MCP, CRDT          |
| `sync.md`      | the offline protocol and its SDK                                               |
| `pilot.md`     | the first application on Amer, a notes application                             |
| `portfolio.md` | what Amer must be able to do to replace MyPortfolio's backend one day          |
| `project.md`   | everything around the code: identity, layout, toolchain, deployment, CI, docs  |
| `findings.md`  | the audit findings: blockers, limitations, todo, improvements                  |
| `adr/`         | the decisions behind the specs, one file each                                  |

## Decisions

Why the specs say what they say. How a spec, a part of a split spec and a record are written is the
`specs` skill.

| ADR                                                        | Decision                                                                    |
| ---------------------------------------------------------- | --------------------------------------------------------------------------- |
| [0001](adr/0001-built-on-the-platform.md)                  | superseded by 0011: Amer was an application of the platform's library       |
| [0002](adr/0002-single-executable-embedded-front.md)       | superseded by 0015: the API apart, on loopback                              |
| [0003](adr/0003-server-writes-no-user-text.md)             | the server writes no text for the user                                      |
| [0004](adr/0004-sqlite-one-file-per-module.md)             | superseded by 0016: one database file per module                            |
| [0005](adr/0005-known-vulnerabilities-gate-the-build.md)   | a known vulnerability in what ships gates the build; a version waits 14 days |
| [0006](adr/0006-api-described-by-swag-from-comments.md)    | the API is described by swag from the handlers' comments, and never lags    |
| [0007](adr/0007-architecture-map-kept-with-the-code.md)    | the architecture map is kept with the code and shown alone                  |
| [0008](adr/0008-any-tag-builds-the-image.md)               | superseded by 0036: any tag builds the image, without running the tests again |
| [0009](adr/0009-no-open-administration-by-default.md)      | superseded by 0019: without sign-in, a loopback host only                   |
| [0010](adr/0010-a-spec-says-what-the-code-says-how.md)     | a spec says what the application does, the code says how                    |
| [0011](adr/0011-amer-is-standalone.md)                     | Amer is standalone and takes on as much as it can itself                    |
| [0012](adr/0012-a-generic-backend-without-application.md)  | a generic backend, no application; able one day to replace MyPortfolio's    |
| [0013](adr/0013-the-admin-is-written-in-vue.md)            | the administration is written in Vue 3 and reuses the owner's components    |
| [0014](adr/0014-a-binary-and-a-go-package.md)              | Amer is a ready binary and an importable Go package                         |
| [0015](adr/0015-one-process-one-port.md)                   | one process serves the API and the admin on one port                        |
| [0016](adr/0016-one-sqlite-database-in-pure-go.md)         | one SQLite database per instance, in pure Go, no confirmed write lost       |
| [0017](adr/0017-a-migration-is-one-sql-file.md)            | superseded by 0020: the rules of a migration in TOML                        |
| [0018](adr/0018-the-built-admin-is-not-committed.md)       | the built admin is made at publication, not committed                       |
| [0019](adr/0019-the-administration-needs-a-sign-in.md)     | the administration needs a sign-in, by `goauth`; simulated in development   |
| [0020](adr/0020-a-migration-carries-its-rules-in-json.md)  | superseded by 0023: the project's tables in SQL files |
| [0021](adr/0021-the-schema-changes-in-the-running-instance.md) | superseded by 0023: each change written as a file |
| [0022](adr/0022-the-tables-are-described-from-the-schema.md) | the tables' API is described from the schema, the fixed routes by swag    |
| [0023](adr/0023-the-tables-live-in-the-database-alone.md)  | the tables live in the database alone, changed in the running instance      |
| [0024](adr/0024-rights-go-by-the-roles-of-the-provider.md) | rights go by the roles of the provider, and Amer keeps no account         |
| [0025](adr/0025-real-time-by-websocket.md)                 | real time goes through one WebSocket, with `coder/websocket`                |
| [0026](adr/0026-no-way-in-without-the-provider.md)         | without its provider an instance runs, and nobody signs in                  |
| [0027](adr/0027-a-function-has-one-access-and-may-have-its-address.md) | superseded by 0043: a function has one access, set in the admin, and may have its own address |
| [0028](adr/0028-a-file-is-a-record-the-fields-point-at.md) | a file is a record the fields point at, and is opened by who reads one of them |
| [0029](adr/0029-an-archive-a-night-with-its-files.md)      | an archive a night, files included, a copy encrypted elsewhere, no replication |
| [0030](adr/0030-archives-encrypted-and-sent-by-amer-itself.md) | the archives are encrypted and sent by Amer itself, without a library |
| [0031](adr/0031-the-harmless-settings-live-in-the-database.md) | the harmless settings live in the database, changed in the administration |
| [0032](adr/0032-the-administration-is-drawn-after-the-seamark.md) | the administration is drawn after the seamark its name means |
| [0033](adr/0033-the-application-gives-its-migrations.md)   | the application gives its migrations, written by the administration          |
| [0034](adr/0034-a-version-of-the-api-is-a-contract.md)     | a version of the API is a contract over the tables, not a copy of them       |
| [0035](adr/0035-the-addresses-of-amer-fit-under-one-prefix.md) | the addresses of Amer fit under one prefix, chosen at the start          |
| [0036](adr/0036-amer-builds-no-image.md)                   | Amer is a Go package and a ready binary, without a container image           |
| [0037](adr/0037-the-engine-keeps-geometries-without-projecting-them.md) | the engine keeps geometries as they came and projects none |
| [0038](adr/0038-duckdb-works-on-a-copy-of-what-sqlite-keeps.md) | superseded by 0039 |
| [0039](adr/0039-duckdb-reads-what-amer-gives-it-and-keeps-nothing.md) | DuckDB is part of Amer, reads what Amer gives it and keeps nothing |
| [0040](adr/0040-postgresql-postgis-is-an-alternative-backend.md) | superseded by 0041: PostgreSQL/PostGIS is an alternative backend |
| [0041](adr/0041-a-project-declares-one-database-backend.md) | PostgreSQL/PostGIS is optional; a project declares one backend |
| [0042](adr/0042-the-administration-has-a-readable-address.md) | superseded by 0043: the administration uses `/admin/`, under the instance prefix |
| [0043](adr/0043-the-former-admin-address-is-a-project-route.md) | the administration has no alias, and `/_/` belongs to project routing |
| [0044](adr/0044-the-project-gives-the-administration-its-home-path.md) | the project gives the administration its home path |

## Reading order

`ROADMAP.md` first, for the current step and its questions; then the sections of `engine.md` that name
this step, and `pilot.md`. `findings.md` says what is already known to be missing or wrong.
