# Amer — optional PostgreSQL/PostGIS backend

This specification describes an optional future PostgreSQL/PostGIS backend. The feature remains
on demand and is not implemented; SQLite remains the current default.

## §15 Database backends — on demand

### §15.1 Choice and boundary

- SQLite with DuckDB remains the default. An instance may instead select PostgreSQL with PostGIS as
  its primary database. The choice is made before the instance starts and does not change while it
  runs.
- Each project declares exactly one database backend that it supports. Startup refuses to serve if
  the configured backend does not match the project's declaration.
- PostgreSQL and PostGIS are installed, provisioned and operated by the owner. Amer connects to a
  database the owner provides; it does not install extensions, create servers, manage replication,
  or tune or monitor the PostgreSQL service. PostGIS must already be available in the selected
  database.
- A selected PostgreSQL database has a dedicated namespace for one Amer instance. The owner
  provides the database and installs PostGIS; Amer creates and uses its namespace. The connection
  role needs only the rights required there and is not a PostgreSQL superuser.
- Amer never silently falls back to another backend. An unavailable database, missing PostGIS
  extension, insufficient rights or backend mismatch is an explicit startup or operation failure.
- A populated SQLite database is not converted when PostgreSQL is selected, nor is a populated
  PostgreSQL database converted to SQLite. There is no live backend switch or cross-backend restore.
  The selected database is initialized from its own migrations. Files remain in Amer's work
  directory and are not moved into PostgreSQL.
- Multiple PostgreSQL transactions may run concurrently within one Amer instance. Sharing one
  PostgreSQL database between multiple Amer processes is not part of this contract.

### §15.2 Behavior common to both backends

- The REST API, administration, rules, hooks, logical schema, record values and error meanings do
  not depend on the selected backend.
- Every write still follows Amer's single write path: rules and hooks run, record versions advance,
  and the caller is answered only after commit. A failed operation is never reported as applied.
- One `Write` call, including all its record operations, is atomic: either all of them commit or
  none do. A refusal rolls back that call without undoing an unrelated call. Before hooks run in its
  transaction; after hooks and notifications run only after commit.
- Schema changes and migrations are atomic. Reads that combine statements observe one consistent
  schema and data snapshot; a schema change is never partly visible.
- UUIDv7 identifiers, UTC instants to the millisecond, JSON values, relation behavior and
  `_version` values have the same externally visible representation and constraints.
- A nonzero version supplied to update or delete is a precondition. If another write has changed the
  record, the operation returns the existing conflict with the current record and writes nothing.

SQLite retains its ordered single writer and its grouped commits (`engine.md` §3). PostgreSQL runs
independent write transactions concurrently. PostgreSQL does not promise that concurrent requests
commit in HTTP arrival order. Without a supplied base version, concurrent writes to the same record
are serialized by PostgreSQL's row locking. Both valid writes may succeed, each acknowledging its
own committed change. The later write in that serialization determines the final value where the
writes overlap. Clients that need to detect a concurrent change supply the version they read.
Writes that supply the same base version cannot both succeed. Deadlocks, connection loss and other
database failures fail the affected call explicitly; Amer does not report success or automatically
repeat project callbacks.

### §15.3 Logical schema and values

- Amer's logical field types, required and unique constraints, defaults, foreign-key behavior,
  indexes, access rules and system metadata are the same in both backends. Each backend enforces
  them in its own schema; a constraint cannot be weakened merely because its SQL representation
  differs.
- The database's native types and internal keys are not part of the public record contract.
  `id` remains the UUIDv7 string, `_version` remains an integer, and created/updated instants are
  returned in the existing UTC ISO 8601 form.
- Structured values remain JSON values at the API boundary. Geometry values remain GeoJSON at the
  API boundary, regardless of their native representation in PostgreSQL.
- A change made in the administration has the same conversion, loss count, conflict behavior and
  all-or-nothing result as a change under SQLite (`engine.md` §4.2). Indexes and relation lists
  remain consistent in the same commit.

### §15.4 SQL supplied by a project

`App.Query` and `Records(query)` are read-only queries against the project's selected database and
use that backend's native SQL dialect. Parameters are bound as values. `Analysis.Query` is SQL
executed by DuckDB; each `Records(query)` source it reads is executed by the selected database.
`App.Query` retains its public `*sql.Rows` result. A project that scans into explicit destination
types gets the values of those types; values scanned into `any` may differ between database drivers.
Amer does not translate project SQL between backend dialects.

### §15.5 Migrations and schema changes

- A project's migrations use the native SQL dialect of the one backend it declares. The project
  does not promise that its migration files run on another backend. Startup on a backend that does
  not match the project's declaration is refused before serving requests.
- A component provides migrations for every backend Amer advertises that can include that
  component. Amer's own components support every backend Amer advertises.
- The applied record identifies the migration and its digest under the existing migration rules
  (`engine-migrations.md` §12.3). A changed or missing applied migration is refused.
- Schema changes made in the administration retain one logical definition. Amer applies them using
  the selected backend's schema operations in one transaction and records them in that backend's
  native SQL dialect.
- A migration that fails leaves its transaction unapplied and prevents startup or the schema change
  from succeeding. Amer never runs the other backend's SQL as a fallback.

### §15.6 PostGIS, DuckDB and files

- In PostgreSQL mode, PostGIS stores geometry fields in their declared SRID and provides their
  spatial index and bounding-box filtering. The geometry API contract remains `engine-geometry.md`
  §14: writes and answers use GeoJSON, coordinates are not projected on write, and rectangle
  filtering retains its inclusive bounding-box semantics.
- DuckDB remains part of Amer in both modes. It continues to read the files Amer manages, run
  project analyses, and make vector tiles. It never opens the PostgreSQL database directly.
- Amer reads geometry records and their permitted properties through the selected database and
  gives only those authorized values to DuckDB for tiles. PostGIS does not change tile contents,
  access rules, filters, limits, cache behavior or the DuckDB tile algorithm.
- PostGIS does not replace DuckDB's file readers or project analysis engine. Data files remain on
  the Amer host and are read there by DuckDB as in `engine-files.md` §8.7.

### §15.7 Archives and restoration

- Amer's archive still holds one consistent snapshot of its selected database and the file contents
  that snapshot names. The database portion is backend-specific; an archive records its backend.
- In PostgreSQL mode, Amer uses compatible `pg_dump` and `pg_restore` executables available on the
  host. Amer checks for them before an archive or restore and reports a missing or incompatible
  utility without claiming success. The PostgreSQL server and those executables are installed and
  maintained by the owner; they run as the Amer process and connect using its configured database
  credentials.
- A PostgreSQL archive restores only to PostgreSQL with PostGIS available; a SQLite archive restores
  only to SQLite. Cross-backend conversion is not an archive or restore operation.
- The archive contains Amer's database and managed files, not PostgreSQL roles, server settings,
  extensions, replication state or other databases. PostGIS must be provisioned before restoring.
- Restore validates the archive and required backend tools before replacing the current instance.
  A mismatch or failed restore leaves the existing data untouched, under the restore guarantees of
  `engine-archives.md` §10.4.

### §15.8 Configuration, visibility and limits

- The backend is selected by startup configuration shared by the ready binary and the public Go
  package. SQLite remains the default when no alternative is selected. PostgreSQL connection
  credentials are secret configuration, never a command-line argument, status value or log field.
- The configured backend must match the one backend declared by the project (§15.1).
- The administrator's state page identifies the selected backend and its database version. In
  PostgreSQL mode it also identifies the PostGIS version. It never shows connection credentials.
- The state page also shows the schema version and the maximum content size of one stored file.
- DuckDB is an analytical engine, not the configured database backend. Reading the state does not
  open DuckDB or load its extensions just to collect its version or resource statistics.
- There is no administration action to switch backends. Switching a populated instance requires a
  separate, explicit data migration facility, which this specification does not provide.
- Amer does not promise that PostgreSQL is faster than SQLite for a particular workload. Its
  supported releases are measured with concurrent writes, reads, schema changes, geometry filters,
  analyses and archive/restore; any performance claim names the tested setup.
