# ADR-0023 — The tables live in the database alone

Status: Accepted. Superseded by ADR-0033 for a project that gives migrations

## Context

Each change of a table made in the admin was written as a SQL file of the project, replayed by every other instance.
It kept the tables of two instances alike, at the price of a directory to deploy, bring back and keep in step, of a
schema that could be read only, and of a history nobody reads. The user refused it: one edits the tables as needed, the
database changes, and nothing is kept of how it got there.

## Decision

The database is the only record of the tables of a project and of what is served of them. The admin changes them in the
running instance, in production as elsewhere and on a table already served; the writer applies each change in one
transaction. What SQL does not say (types, constraints, public fields, functions open) is JSON in the same database.
No file is written and no history is kept.

A component, whose code is deployed to instances its author does not see, still creates its own tables from numbered SQL
files held in the program, its rules in a last SQL comment, `/* amer {…} */`. The user of the instance sees nothing of it.

## Consequences

- Nothing can be out of step: no directory, no read-only schema, no file to bring back from production.
- The tables made on one instance do not reach another by a deployment: they are made there too, or come with a backup
  restored there.
- The way back from a change is a backup (step 4), never a file.
- What is not in the database is not reviewed with the code: the TypeScript client, generated from it, is what shows a
  change of the tables in the project's history.
- `engine.md` §4 and §6.3 carry the rules.
