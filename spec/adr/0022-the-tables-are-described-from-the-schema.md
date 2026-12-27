# ADR-0022 — The API of the tables is described from the schema, the fixed routes from their comments

Status: Accepted

## Context

ADR-0006 describes a route from the comments of its handler. The tables are made at run time: they have one handler for
all, and no comment.

## Decision

The instance generates the OpenAPI description of its tables from its schema and serves it. The fixed routes keep
`docs/swagger.json`, written by swag (ADR-0006).

## Consequences

- The description of the tables cannot lag: it is made from what is served.
- `amer gen` starts from the same schema, not from the description.
- Two descriptions exist, for two readers: the fronts of a project, and those who develop Amer.
