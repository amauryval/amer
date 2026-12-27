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
| LIM-2 | engine | A record deleted or emptied by a foreign key (`ON DELETE CASCADE`, `SET NULL`) runs no hook, and an emptied one keeps its `_version`. | A hand-written migration using them hides changes from the hooks. Step 2, which declares what a relation does on delete, does it through the write path. | `engine.md` §0 rule 4, §4.1 |

## Todo

Identified debt: gaps between the specs and the code.

| Id      | Scope   | Finding | Effect | Reference |
| ------- | ------- | ------- | ------ | --------- |
| TODO-P1 | project | `.env.example` and `.env.local.example` were written for the former skeleton. The variables read are those of `project.md` §5. | They name variables nothing reads, such as those of the former sign-in. | `project.md` §5 |

## Improvements

Uncommitted leads, to be decided before being planned.

_None identified to date._
