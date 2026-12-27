# ADR-0001 — Amer is an application of the platform's private Go library

Status: Superseded by ADR-0011

## Context

The owner's web applications are built the same way: one Go binary, an embedded interface,
backups, an optional sign-in, live updates. Copies of that common part drift: a fix made in one is
carried to the others by hand, or not at all.

## Decision

Amer imports the platform and never copies it: the Go module `github.com/MyAppLibs/go-pkg`, a
private repository versioned on its own. The
repository holds only its modules, its binaries and its own specs. A module reaches the platform
through its contracts, never imports another module, and what two modules share as business goes to
`internal/common`. A mechanism a module needs and the platform lacks is made
generic and goes to the platform first.

## Consequences

- The platform also has a web library, `@myapplibs/web-platform`, made for Vue. Amer does not use it:
  its frontend is not chosen, and that choice gets its own record.
- A platform change is made, tested and tagged in its library, then reaches Amer by an upgrade.
- CI and the image read the private repository with a token, never written to a layer.
- The library's `spec/` is the authority on the platform; Amer's specs name only what it adds.
