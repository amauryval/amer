# ADR-0020 — A migration is one SQL file with its rules in JSON, and a component brings its own

Status: Superseded by ADR-0023

## Context

The schema and the access rules change together and must be read, reviewed and replayed together, by hand or from the
admin. A component plugged into a project needs its tables, whose history is not the project's. SQL does not say a
pattern, a public field or what a delete does. TOML reads better by hand, but Go does not read it without a library,
and the user prefers none.

## Decision

A migration is one numbered file: SQL for the tables, then what SQL cannot say as JSON in a last SQL comment,
`/* amer … */`. Each component carries its own series, recorded under its name; its tables take its name as a prefix.
The rules are a closed list, not a language.

## Consequences

- The file runs as is in any SQLite tool, and its fingerprint covers the tables and the rules at once.
- The JSON takes no comment: a reason is written in the SQL above it.
- Two components, or a component and the project, never compete for a number or a table name; renaming a component
  means renaming its tables.
- A component's published migration is never changed, only followed by another.
- `engine.md` §4.1, §4.2 and §5 carry the rules.
