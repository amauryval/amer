# ADR-0031 — The harmless settings live in the database, changed in the administration

Status: Accepted

## Context

Every setting was an environment variable: changing the size of a file or the hour of the archive meant access to
the server and a restart, and the file of the environment grew with each step.

## Decision

A setting whose wrong value neither exposes anything nor locks the administrator out lives in the database, with a
default, is changed in the administration and applies without a restart. It exists there alone, so no order between two
sources is to be known.

The environment keeps the secrets, what is needed before the database opens (directory, address, port), what would cut the
access (sign-in, declared proxies), and the storage of the archives, needed to restore a blank machine.

## Consequences

- A setting follows the data: an archive holds it, a restore brings it back.
- A project in Go does not set them either: a new instance starts with the defaults.
- A setting is bounded so that no value locks the administrator out.
- A new setting is first placed by this rule.
