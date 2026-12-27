# ADR-0004 — SQLite, pure Go, one database file per module

Status: Superseded by ADR-0016

## Context

A module's data is written one document at a time, by one user, and has to be backed up and restored
without touching another module's.

## Decision

Each module is stored in `<work-dir>/<module>.db`, an SQLite file in WAL mode, opened through the
platform's `database` package and its driver written in Go. A module's migrations start at version 1.

## Consequences

- Every build is pure Go (`CGO_ENABLED=0`).
- The SQLite shell reads a module's file beside the running app (`mise run db-shell`).
- A need for analytical queries over large volumes would call for a new record.
