# Amer — SQL views

Companion of `engine.md`, whose rules hold here. Proposal on demand (`ROADMAP.md`, Later).

## §16 SQL views

A project can give a name to a reusable read over its primary database. For example, a view can bring
references from several tables and ordered relation lists into one result with named columns. Application
code can query that result wherever it needs the same projection. It still chooses which rows the caller
is entitled to see and supplies any request-specific parameters in the query that reads the view.

### §16.1 Definition and lifecycle

- The project declares a native view in a SQL migration for its primary backend. SQLite and PostgreSQL
  support `CREATE VIEW`. Use the selected backend's SQL and give result columns explicit, stable names.
- A view has a name and a query. Its rows follow the committed source data and have no storage or
  Amer record identifiers of their own. An aggregate or join can therefore be used without an `id` column.
  An ordered relation still stores its positions in its link table (`engine.md` §4.1).
- A migration can change a source and its dependent views together. A schema change that would leave a
  managed view invalid is refused atomically, naming the affected view. Creating a fresh instance and
  restoring an archive must preserve the view definitions and their results over the corresponding data.

### §16.2 Administration

- An administrator can find declared views, see their SQL and output columns, and open a bounded
  read-only preview. The screen identifies a view as a view wherever it is listed with tables.
- Preview is available to administrators only. The server bounds execution time and returned rows
  and reports truncation, query failure, or expiry of the time limit.
- If editing is needed, an administrator can submit a view definition to preview and save through
  the schema change and migration workflow (`engine-migrations.md` §12.4). The editor accepts a view
  definition, with the same validation as a migration. A failed preview or save leaves the saved
  definition intact.

### §16.3 Exposure

The initial delivery covers project SQL reads and administrative inspection. Views stay out of automatic
API exposure and generated clients. A later API contract would require explicit publication and tests for
which rows and columns each caller may see. The access rules of a source table do not automatically apply
to SQL that reads a view. Publication depends on a concrete use case and a way to enforce its access rules.

The saved DuckDB queries in the roadmap serve analysis over tables and data files. A native view belongs
to the project's primary database schema and can be joined from another application query there.
