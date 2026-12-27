# ADR-0018 — The built admin is made at publication, not committed

Status: Accepted

## Context

The admin is embedded in the binary, but Go builds no front: a project importing the package gets what the
version it names holds. Committing the built files with each change fills the history and the reviews with
generated code.

## Decision

What is built from `web/` is ignored by git on the working branches. `build-app` and the image build it
before the binary. A version meant to be imported holds it: it is built when that version is published, on
a commit apart from `main`.

## Consequences

- The ready binary and the image always have the admin.
- A project importing an ordinary commit gets the API without the admin, and a warning at the start.
- Publishing a version for import needs its own CI step. Step 2 settles it, with
  ADR-0008, under which any tag builds the image; until then no version is published for import.
