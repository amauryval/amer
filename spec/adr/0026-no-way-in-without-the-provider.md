# ADR-0026 — Without its provider an instance runs, and nobody signs in

Status: Accepted

## Context

An instance used to refuse to start when its provider did not answer, public data included. A second way into the
administration, a one-time link or a local access, would be one more door to protect; the user refused both.

## Decision

An instance starts and serves its visitors while the provider is out of reach, and asks it again by itself. There is no
emergency way in. The settings of a provider remain compulsory in production.

## Consequences

- During an outage nobody signs in, the administrator included; public pages go on.
- A provider lost for good is replaced in the settings: Amer keeps nothing of the former one.
- A provider's address mistyped no longer stops the start: the log says it at each attempt.
- `engine.md` §5.4 carries the rules.
