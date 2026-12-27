# ADR-0024 — Rights go by the roles of the provider, and Amer keeps no account

Status: Accepted

## Context

People other than the administrator write in an application. Keeping their accounts, their spaces and their invitations in
Amer would double what the OIDC provider already does: people, groups, roles, removal.

## Decision

The provider manages the people and gives them roles. A table names the roles that may read it, and those that may write
it; Amer reads the roles of the session at each request, and stores nothing of anyone.

## Consequences

- No personal data, no page of accounts, nothing to clean when someone leaves.
- Everyone holding a role sees the same records. Records of one's own, or shared with some, are the project's own code
  until a real need reopens this.
- Offline use, which relies on scopes (`sync.md`), will have to define them.
- `goauth` only grants the two roles it is configured with: Amer assembles its public parts, the verifier and the browser
  flow, to read the names the provider gives.
- `engine.md` §5.3 carries the rules.
