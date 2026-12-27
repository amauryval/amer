# ADR-0010 — A spec says what the application does, the code says how

Status: Accepted

## Context

Specs holding file trees, signatures, SQL and props say everything twice, grow until nobody reads
them, and stop matching the code.

## Decision

A spec holds what the reader of the code cannot find there: what the user gets, the business rules,
the contracts between two sides, a trap whose cause does not show, and the reason as a reference to
its record. Files, signatures, components, keys and the list of the tests stay in the code. What a
change needs beyond the spec is in its brief, which the change makes obsolete.

## Consequences

- A change of behaviour is a change of the spec first; a refactor changes no spec.
- `check-specs` refuses a spec over 700 lines or holding a block of code, at the commit and in `lint`.
