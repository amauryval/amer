# ADR-0019 — The administration opens by a one-time link, on every host

Status: Accepted

## Context

An administration open on loopback makes everyone there the administrator: a front under development would read the
drafts, and a leak would show only once online. The sign-in comes at step 3, and will depend on a provider that may
be down. A second process cannot write to the database of a running instance.

## Decision

The administration is closed everywhere, loopback included. `amer admin-link`, run on the server's machine, signs a
short-lived link with a secret kept in the work directory; the instance checks it, consumes it and opens a session. No
option opens the administration to everyone.

## Consequences

- Whoever reads the work directory is the administrator, which was already true of its database.
- An instance starts on any host: what it serves is what its rules open.
- The link stays after step 3, as the way in when the provider is down.
- `engine.md` §5.4 carries the rules.
