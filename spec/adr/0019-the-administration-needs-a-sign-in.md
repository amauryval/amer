# ADR-0019 — The administration needs a sign-in: a provider in production, simulated in development

Status: Accepted, amended by ADR-0026 on an instance without its provider

## Context

An administration open on loopback makes everyone there the administrator: a front under development would read the
drafts, and a leak would show only once online. MyPortfolio already answers this, with the owner's library `goauth`,
Pocket ID or Zitadel, and a simulated sign-in. The user wants the same here.

## Decision

Amer imports `goauth` and reads the same settings as MyPortfolio. In production an instance does not start without a
provider. In development the sign-in is simulated, in a binary built for it alone (`authdemo`): signed out one is a
visitor, signed in the administrator. No option opens the administration to everyone.

## Consequences

- The sign-in of the administrator comes at step 2; the accounts of a project's users stay at step 3.
- `goauth` is the one library of the owner Amer depends on, an exception to ADR-0011: security code is not written
  twice. Its repository is made public, so that Amer still builds from public dependencies. It brings `go-oidc` and
  `oauth2`.
- The providers are those `goauth` knows.
- Without its provider, an instance neither starts nor opens its administration. Step 3 asks what the emergency way
  in is.
- `engine.md` §5.4 and `project.md` §5 carry the rules.
