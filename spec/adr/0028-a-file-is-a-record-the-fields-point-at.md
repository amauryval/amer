# ADR-0028 — A file is a record the fields point at

Status: Accepted

## Context

A table needs files: photos, attachments. A file could belong to one record and leave with it, or be sent once and held by
several. Its rights could be its own, or come from the records. MyPortfolio needs both a file public with its record and a
private photo that a published profile points at without ever serving it.

## Decision

A file is a record of the engine's table `_files`, and a field of type `file` or `files` is a relation, or a list of
relations, to it. The mechanisms of the relations serve as they are: the foreign key, the link table, the inclusion, the refusal to
delete what is still held.

A file has no rights of its own but one mark, `private`. It is opened by who may read a field that holds it. The mark closes
it to the visitors whatever points at it.

The contents stay on the disk, beside the database.

A link to a page or a video elsewhere is a record of `_files` too, with an address in place of a content: one list mixes photos
and videos in the order wanted. Amer never calls the address.

## Consequences

- One rule to understand: who reads the record opens its files. Nothing is opened by oversight, and withdrawing a
  record closes its files.
- Opening a file asks which records hold it, over the fields of every table: each of those columns is indexed.
- A write naming a file must check that its author may open it, or pointing at a file would be a way to read it.
- A file nobody holds is removed after a day: there is no library of unused files.
- `engine-files.md` carries it.
