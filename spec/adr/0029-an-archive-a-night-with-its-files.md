# ADR-0029 — An archive a night, with its files, and a copy elsewhere

Status: Accepted

## Context

A lost server loses its data. A replication tool for SQLite would bring the loss down to a few seconds, at the price of
a second program to install and watch, and it copies the database alone: the files, on the disk beside it, would need a copy of their own,
consistent with it. The user accepts to lose a day.

## Decision

Amer makes an archive a night, and one when asked, holding the database and the files together. It keeps the last seven nights and
one a week for a month, on its disk, and the pinned ones until they are unpinned.

When an S3 storage is set, each archive is also sent there, encrypted by Amer with a key of the settings. Without
one, the archives stay on the disk, where the tools of the user can copy them.

No replication.

## Consequences

- One program, and an archive restored is whole: no file missing from its records, nor the reverse.
- Up to a day of writes is lost with the server. A replication may be added later, beside the archives.
- The key is to be kept away from the server: lost, the copies on the storage are worth nothing.
- Each archive holds every file: the disk and the storage need several times their size.
- `engine.md` §10 carries it.
