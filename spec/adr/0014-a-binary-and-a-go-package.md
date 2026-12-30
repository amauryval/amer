# ADR-0014 — Amer is a ready binary and an importable Go package

Status: Accepted, amended by ADR-0039: the core needs cgo

## Context

A compiled binary cannot load a project's Go code. Some projects need none, their tables and rules
being enough; others, such as MyPortfolio, have functions of their own (checking a remote address,
making a thumbnail) that do not belong in a generic engine. The owner also wants to develop applications from
specialised, business components, without weighing the engine down with them.

## Decision

The root of the module, `github.com/amauryval/amer`, is a Go package a project imports to build its own
binary, adding functions, hooks and modules. A business component is a Go package of the project, or one shared
by several projects, that plugs into the root package like a module does. `cmd/amer`, the ready binary, is a thin `main` over that
same package: the two never differ in behaviour. The packages a project may import are the root and
`modules/`; everything else is under `internal/`.

## Consequences

- An application can be developed in two ways: tables and rules in the administration alone, or Go
  components over the engine. The second still uses the first.
- The contract by which a component plugs in is the same for Amer's own modules: they prove it.
- What the root package exports is a contract: small, documented, changed with care. Step 1 decides its
  first shape.
- A project importing Amer inherits its dependencies: another reason to keep them few, and the core
  free of cgo.
- The module must be fetchable by the projects importing it: from a private repository, they need its
  access, or a local `go.work`.
- Other languages reach Amer from outside, through the API with a token.
