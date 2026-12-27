# ADR-0017 — A migration is one SQL file with its rules, and a component brings its own

Status: Superseded by ADR-0020

## Context

The schema and the access rules change together and must be read, reviewed and replayed together, by hand
or from the admin. A business component plugged into a project needs its tables, whose history is not the
project's.

## Decision

A migration is one numbered file: SQL for the tables, then the rules and channels as TOML in a last SQL
comment, `/* amer … */`. Each component carries its own series, recorded under its name; its tables take its
name as a prefix.

## Consequences

- The file runs as is in any SQLite tool, and its fingerprint covers the tables and the rules at once.
- Two components, or a component and the project, never compete for a number or a table name.
- Renaming a component means renaming its tables: its name is chosen for good.
- A component's published migration is never changed, only followed by another.
- `engine.md` §4.2 carries the rules.
