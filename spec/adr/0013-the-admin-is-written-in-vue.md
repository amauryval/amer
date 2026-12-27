# ADR-0013 — The administration is written in Vue 3 and reuses the owner's components

Status: Accepted

## Context

The administration needs an editable table, forms made from a schema, a map where geometries are
drawn. The owner's applications already have all of these as Vue 3 components, in `web-platform`,
styled with Tailwind and DaisyUI. Writing them again without a framework would be lighter to build and
much longer to do.

## Decision

The administration is written in Vue 3, TypeScript, Tailwind and DaisyUI, in `web/`, and embedded in
the binary. It reuses the existing components rather than writing new ones. Amer staying standalone
(ADR-0011), a component is taken into Amer and adapted, not imported from the library; step 2 confirms
this before the first one is taken. Only what a screen uses is brought in, with the dependencies it
needs and no others.

## Consequences

- npm, a bundler and their upgrades enter the repository at step 2, with their part of the lint, the
  tests, the audit (ADR-0005) and CI.
- A component taken into Amer lives its own life: a fix made on one side is carried by hand.
- A project importing the Go package receives what the repository holds, and Go builds no front: the
  built administration must be in the released version, or the project gets an empty one. Step 2
  decides how.
