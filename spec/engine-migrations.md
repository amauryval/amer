# Amer — the migrations of a project

Companion of `engine.md`, whose rules hold here (ADR-0033). Step 4 bis.

## §12.1 What is given

- A project in Go gives its migrations as a file system (embedded, usually); the ready binary reads them from a directory, by the flag
  `-migrations` or `MIGRATIONS_DIR`.
- In development the instance also **writes** them: the project names the directory, the ready binary takes `-write-migrations`. That
  directory is then the one read.
- Without any of it, nothing here applies: the tables are changed as in `engine.md` §6.3 and no trace is kept.

## §12.2 A file

- **Its name** is given by Amer: the UTC time then what it does, `20261229-161205_items_rename_nom_to_titre.sql`. Two never have the same time: the
  second one takes the next second. A name written by hand follows the same form. Files are applied in the order of their names.
- **Its content** is one or several steps, separated by a line `-- amer: step`. A step is SQL, then, when it says more than SQL can, a last comment
  `/* amer {…} */` as a component's file (`engine.md` §4.3), which also takes:
  - `rename`: the table renamed and its new name, its lists, rules and place following;
  - `functions`: who may call the functions;
  - `versions`: the versions of the API it changes (`engine-versions.md` §13.3);
  - `counts`: by table or field, the query counting the values the step loses, run just before it;
  - `accept_loss`: that these values may be lost.
- A step may transform the data in SQL. It cannot end its transaction, nor create a name that is the engine's or a component's.

## §12.3 At the start

The files not applied yet are applied after those of the components, all in one transaction: on any error everything is undone and the server
does not start. A database that already holds tables is archived first (`engine-archives.md` §10.1).

Before touching anything, the start stops, naming the file, when:

- one already applied was modified;
- files are to be applied and one applied here is missing from those given, made online or by another version: it is to be brought back first. With
  nothing to apply, a missing one is only said in the log;
- a step would lose values and does not accept it: the count is said;
- records break what a step tightens (a pattern, a bound, a length, a list of choices, required, unique), as a change in the administration would be refused;
- a step drops or renames a table that a hook of the project names, or touches a component's table.

A file older than the last one applied is applied: two branches were merged. What a file opens to the public, a table, a field or a filter changed or removed, is said in the log and kept with it.

**A database that already has tables**, when migrations are given for the first time:

- where they are written and there is none, the structure in place becomes the first file, `…_start.sql`, taken as applied;
- where the first file given is such a start, it is taken as applied if it makes exactly the structure in place, otherwise the start stops, naming
  the first table that differs;
- otherwise the start stops: nothing says how the two go together.

## §12.4 A change in the administration

Each change of the tables, of their rules or of the functions' access is kept with its file, in the same transaction, once migrations are given, and
from then on even by a start that gives none, which the log says:

- where they are written, the file is written in the directory before the commit, and removed if the change fails;
- elsewhere it stays in the database, waiting to be brought back.

A change that lost values and was confirmed accepts the loss; one that lost none does not, so that an instance holding some refuses it.

**Gathering**: where they are written, the last files, from one chosen to the latest, are gathered into one, with their steps in order; the files are replaced and
the record with them. Cut short between the two, the next start stops and says which file is missing or modified; the texts are still in the database. It is for those no other instance has applied, which the administrator says by asking for it.

**A restore** checks the archive with the migrations given, before anything in place is replaced, and writes no file: what the start would refuse is told as such
(`migrations_refused`, with the file and the reason), never as a damaged archive.

## §12.5 The record and the API

`_changes_applied` keeps, by name, the digest and the text of each file applied, when, whether it came from a file or from the administration, and
what it opened. For the administrator alone:

| Route                          | Does                                                                                                      |
| ------------------------------ | --------------------------------------------------------------------------------------------------------- |
| `GET /api/migrations`          | whether migrations are given and written, and those applied, latest first, each with its origin, what it opened and whether it is `missing` from the files given |
| `GET /api/migrations/{name}`   | the text of one, as a file to download                                                                    |
| `POST /api/migrations/gather`  | gathers from the one named by `from`; refused (`not_writable`) where they are not written                  |

A type changed rewrites the whole table, and nothing is served meanwhile. Measured on 4 ARM cores, a million records of 500 bytes (695 MB): a field renamed,
a type changed and every record transformed hold the start for 18 seconds, the archive before it included. No work by batches is planned.
