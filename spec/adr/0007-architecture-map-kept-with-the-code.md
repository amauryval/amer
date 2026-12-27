# ADR-0007 — The architecture map is kept with the code, and shown alone

Status: Accepted

## Context

A map drawn once is wrong at the first change; import graphs answer a reviewer's question about
layering, not what the application does and stores.

## Decision

`docs/architecture.md`, written by hand in French, opens on an overview of a click then on the data
model, and is changed with what it draws. The API serves it alone, beside the API description.
The views of the packages and their imports are generated into `docs/packages.md`, read in the
repository and never served.

## Consequences

- `go test ./docs` fails on a path the map names that no longer exists, a stale package view, or
  two packages importing each other's directories.
