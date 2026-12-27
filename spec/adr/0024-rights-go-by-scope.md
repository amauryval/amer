# ADR-0024 — The rights of the accounts go by scope, one's own records included

Status: Accepted

## Context

An account manages its own records, and shares some with others. Both answer the same question: whose is this record? A
rule by owner beside a rule by shared scope makes two systems of rights to write, test and explain. A right evaluated by
record and by subscriber also makes signals and a later synchronisation costly.

## Decision

A record belongs to one scope, and the role of an account in this scope decides what it may do. Each account has a
personal scope, of which it is the only member; sharing is putting records in a shared one. The roles are `reader`,
`editor` and `owner`, the same in every project. A relation stays inside a scope, and a unique value is unique there.

## Consequences

- One rule to turn into SQL, and a change of rights is one event.
- The records of a scope all have the same readers: a different right calls for another scope.
- A record shared with its relations is moved with them, or loses them first.
- A value unique for a whole table, such as a public address, is not expressed on a table with scopes: a hook does it.
- `engine.md` §5.3 carries the rules, `sync.md` relies on them.
