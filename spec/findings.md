# Findings

The gaps the audits found between the specs and the code, one row per finding, grouped by kind. The
`audit` skill gives how a finding is classified, written and removed.

Scope is where the fix lands: `engine`, `admin`, a module's name, or `project` for everything around
the code. Identifiers are stable:
`BLK-n`, `LIM-n`, `TODO-n`, `IMP-n`, with a `P` for a project finding (`TODO-P1`).

## Blockers

What breaks correct use — fixed before any new feature.

_None identified to date._

## Limitations

What is deliberately not done — scope decisions, not defects.

| Id    | Scope  | Finding | Effect | Reference |
| ----- | ------ | ------- | ------ | --------- |
| LIM-1 | engine | A component whose migrations were applied cannot be unplugged: its files disappear, which stops the start. | Removing a component needs a way to say so, to be asked when one is really removed. | `engine.md` §4.2 |

## Todo

Identified debt: gaps between the specs and the code.

_None identified to date._

## Improvements

Uncommitted leads, to be decided before being planned.

_None identified to date._
