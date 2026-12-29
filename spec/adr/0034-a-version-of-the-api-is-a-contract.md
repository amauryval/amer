# ADR-0034 — A version of the API is a contract over the tables

Status: Accepted.

## Context

An application in use reads the API while its tables change. A front already installed must go on working when a table or a field is renamed for
the next one. Copying the tables by version would keep the data twice, with two truths to reconcile.

## Decision

A version is a list of names: the tables and fields it serves, and what it calls them. The data and the rights exist once, on the tables. The current version, `v1` at first,
follows the tables; going to the next one freezes it as they are, at the same address. `/api` is always the current one. A version converts no value and holds no rule of access.

What would break a version is refused until it lets go: the deletion of what it serves, and a change of its type. A rename is followed.

The names are translated at the edge, on the way in and out; the storage and the rules know the tables alone.

## Consequences

- A new version costs no data and no write; a request pays for the translation of its names.
- An old version leaves no door open: closing a table closes it everywhere.
- A change of type is made by a new field, the old one leaving the versions one by one.
- A front that needs converted values is served by a function of the project.
