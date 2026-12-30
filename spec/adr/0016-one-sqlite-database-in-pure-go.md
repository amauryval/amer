# ADR-0016 — One SQLite database per instance, in pure Go, and no confirmed write lost

Status: Accepted, amended by ADR-0039: the SQLite driver stays in pure Go, the build no longer is

## Context

Relations and grouped writes cross the tables of a project and of its components: they need one database.
A cgo driver complicates every build for another machine, and every project importing the package. The two
drivers were measured on SQLite 3.54.1, `synchronous=FULL`, records of about 600 bytes, commits grouped
up to 100, on a virtual machine (arm64, 4 cores, ext4):

| Clients writing at once | `modernc.org/sqlite` | `mattn/go-sqlite3` (cgo) |
| ----------------------- | -------------------- | ------------------------ |
| 1                       | 1 300 writes/s       | 1 800 writes/s           |
| 16                      | 10 300 writes/s      | 12 500 writes/s          |
| 100                     | 37 600 writes/s      | 39 800 writes/s          |

`synchronous=NORMAL` is about twelve times faster for a lone client, and may lose the last confirmed writes on
a power cut.

## Decision

An instance has one database, `amer.db`, opened through `modernc.org/sqlite`, in WAL mode with
`synchronous=FULL`. One writer groups the waiting writes into one commit, and answers only after it.

## Consequences

- Every build is pure Go (`CGO_ENABLED=0`); what needs cgo stays out of the core (`modules.md` §M2).
- A confirmed write survives a power cut, as far as the disk honours a synchronisation. The test kills the
  process, which does not prove the power cut itself.
- A lone client pays one disk synchronisation per write: an import groups its records.
- The SQLite shell reads the database beside the running instance (`mise run db-shell`).
