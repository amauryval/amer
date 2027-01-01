# Archives — Specification

A part of `engine.md` (§10), whose rules hold here (ADR-0029, ADR-0030).

## §10.1 What an archive is

- **One zip file**: a manifest first (its format, when and why it was made, the version of Amer, the version of the schema), a copy of the database taken in one go while
  the instance serves, then every content the files of that copy name. The reduced images are not in it, nor a content that had disappeared, which the log says.
- It is made whole under a temporary name, then named: a file of the directory is a complete archive. An interruption leaves nothing that is listed, and what it left is removed by the next one.
- **Its name says when and why**: the time in UTC, then `night` (made by itself), `asked`, `restore` (made before a restore) or `change` (made before the files of
  a component are applied at a start, §4.3; it is removed when they are undone).
- They are in `archives/` in the work directory, readable by the instance's user alone. Nothing of them is ever served without the administrator's session.
- No content is removed while an archive is made (§8.5). One archive, restore or removal at a time: the next one waits.

## §10.2 When, and how long

- **Every so many days, at an hour** of the server, two settings of the administration, each day at 03:00 by default; one missed is made at the next start. The days are counted from the
  last archive that succeeded, asked for or not, so that no more than that many days pass without one; the first of an instance is made when the hour first comes, and one that failed is tried
  again the next day at that hour. A change of these settings makes nothing at once: the next one is due when the hour comes. It is a job of Amer, `_archive`, shown with
  those of the project (§9), with its progress. The administrator starts the same job to ask for one.
- **What is kept**, on the disk and on the storage alike, follows the three retention settings of §10. For automatic archives, keep the last of each selected local day and each selected local ISO week that has one. For the others, keep the latest selected number. Rotation follows creation of a new archive and uses one policy throughout. Saving the settings schedules no deletion on its own.
- **One pinned** is kept until it is unpinned, and counts for nothing in the above. A pin has a label, 100 characters at most, which may be empty and may be changed.

## §10.3 The storage

- Set by an address, a bucket, a region, a prefix, two keys, and **the key of the archives**, 32 characters at least, without which the start is refused. All are read from the environment only.
- **An archive is encrypted by Amer before it leaves**, by pieces that can neither be changed, cut nor moved unseen. Its name and the label of its pin are there in clear. The key is not kept by Amer elsewhere than in its settings: lost, the copies are worth nothing.
- After each archive, what is on the disk and not there is sent, pins included, then what is no longer to be kept there is removed.
  **What is missing from the disk is never a reason to remove it there**: a blank machine empties nothing.
- A copy that fails fails the job, with its cause; the archive on the disk stays, and is sent the next time.

## §10.4 Restoring

- **An archive is checked before anything is touched**: it is unpacked aside, whole, every content being the one its record says (size and digest), then opened as an instance would, its integrity and its foreign keys verified and the missing files
  of the components applied. One that fails any of this is refused, `params.reason` saying which: `unreadable`, `damaged`, `key` (encrypted with another key), `newer` (made by files this binary does not have).
- Then what is in place is archived (`restore`), the instance stops as in any stop, everything is replaced in one go, and it starts again by itself. A machine without a database has nothing to archive.
  What is written between that archive and the stop, a few seconds, is lost. A database so broken that it cannot be archived refuses the restore: the command says to move it away first.
- **An interruption at any point** leaves the former data, or the restored ones whole: a replacement begun is finished at the next start.
- The database restored takes a new epoch (`sync.md` §S8), and holds the run of the job `_restore` that brought it; the run that made the archive is `done` there.
- It is the job `_restore`, which has no schedule, with its progress; one from the storage is first brought back. Whether started from the
  administration or by the command, it is the same work.
- **By command**: `amer restore <archive>`, the instance being stopped, `<archive>` being a name, on the disk or on the storage, or the path of a file, encrypted or
  not; `amer archives` lists those there are. A project in Go does the same through the public package, its components being needed to open its database.

## §10.5 Routes, for the administrator alone

| Route                                  | Does                                                                              |
| -------------------------------------- | --------------------------------------------------------------------------------- |
| `GET /api/archives`                    | the archives, latest first: `name`, `made_at`, `reason`, `bytes`, `pinned`, `label`, `on_disk`, `on_storage`; `storage` is whether one is set, `storage_error` whether it could not be read, those of the disk being listed all the same; `next_at` |
| `POST /api/archives`                   | asks for one: 204, or `running`                                                   |
| `GET /api/archives/{name}/content`     | downloads it, in clear, from the disk or else from the storage                    |
| `PUT /api/archives/{name}/pin`         | pins it with its `label`, or changes the label                                    |
| `DELETE /api/archives/{name}/pin`      | unpins it                                                                         |
| `DELETE /api/archives/{name}`          | removes it, on the disk and on the storage; one pinned is refused (`pinned`, 409) |
| `POST /api/archives/{name}/restore`    | asks for its restore: 204, or `running`                                           |

A name that is not one of an archive is `not_found`. The jobs `_archive` and `_restore` are started by these routes alone, and cancelled as any other (§9);
a restore can no longer be once the replacement has begun.
