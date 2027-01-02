# ADR-0043 — The former admin address is a project route

Status: Accepted

## Context

Moving the administration to `/admin/` should not reserve the old path for Amer or keep a compatibility response there.

## Decision

The administration is served at `/admin/`, or at `{BASE_PATH}/admin/` when the instance has a prefix. Amer does not reserve `/_/`; it follows normal project routing. The administration has no alias or redirect at that address.

## Consequences

- Applications link to the administration at `/admin/`, including the instance prefix when configured.
- The administration router, sign-in return paths and development server use the same address.
- Project functions and the front may use `/_/` like any other path outside Amer's reserved addresses.
