# ADR-0012 — Amer is a generic backend and provides no application

Status: Accepted

## Context

Each of the owner's applications carries its own backend. PocketBase shows another way: one binary
where tables and rules are created in an administration, any front plugging into the API.

## Decision

Amer follows that way with its own code. It provides no application: its only interface is the
administration. Each project brings its front, runs its own instance and keeps its schema in files.

Amer must become able to replace MyPortfolio's backend. That need is a measure of what the engine must
offer (`spec/portfolio.md`), not a source of features named after it, and the replacement is a later
piece of work: MyPortfolio is not changed until it is decided.

## Consequences

- No notion of an application enters the engine; what is too particular stays the project's code.
- The pilot, a notes application, comes first (`spec/pilot.md`).
- A capability is judged by its use to at least two kinds of projects; otherwise it is a module.
