# ADR-0042 — The administration has a readable address

Status: Superseded by ADR-0043

## Context

`/_/` is terse and unclear when an application links to Amer's administration. The administration needs a distinct address that remains under Amer's configured prefix.

## Decision

The administration is served at `/admin/`, or at `{BASE_PATH}/admin/` when the instance has a prefix. Amer reserves `/admin/` for itself; project functions cannot use it. The former `/_/` address is not served or redirected.

Project functions remain named and their access remains set in the schema as in `engine.md` §5.5. Their addresses are outside `/api/`, `/admin/` and `/ws`.

## Consequences

- Applications link to the administration at `/admin/`, including the instance prefix when configured.
- The administration router, sign-in return paths and development server use the same address.
- Requests to the former `/_/` address are not found.
