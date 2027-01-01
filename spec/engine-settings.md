# Instance settings — Specification

A part of `engine.md` (§10).

## §10.4 Administration settings

**The settings of the administration** (ADR-0031), step 4, are kept in the database, each with a default, and apply without a restart. Each exists there alone: no variable,
flag nor option of the package says it too. An archive holds them.

| Setting       | Default | Takes                                                                     |
| ------------- | ------- | ------------------------------------------------------------------------- |
| `max_file_mb` | 50      | the largest file sent, in MiB, 1 to 10 240                                |
| `archive_every` | 1     | the days from one archive to the next, 1 to 30 (`engine-archives.md` §10.2) |
| `archive_at`  | 03:00   | the hour of the archive, `HH:MM`, in the server's time                    |
| `map_style`   | OpenFreeMap | the background of the maps, an `https` address of 2 000 characters at most, its host a plain name (no user, no IPv6), or empty for none (`admin.md` §A5) |
| `rate_limit`  | 300     | the requests a minute for one address: 0 for no limit, or 60 to 100 000, less locking the administrator out |
| `tile_rate` | 1 200 | tile and extent requests per minute for one address, 1 200 to 6 000 |
| `export_rate` | 10 | exports per minute for one address, 1 to 60 |
| `export_concurrent` | 5 | exports received at once for one address, 1 to 10 |
| `socket_concurrent` | 100 | open connections of `/ws` for one address, 100 to 500 |
| `archive_keep_days` | 7 | daily groups with an automatic archive to keep, 1 to 30 |
| `archive_keep_weeks` | 4 | weekly groups with an automatic archive to keep, 1 to 52 |
| `archive_keep_others` | 5 | other archives to keep, 1 to 30 |
| `unheld_days` | 1 | days before sweeping an unreferenced file, 1 to 30 |
| `job_history` | 20 | runs kept per job, 20 to 100, applied when a job ends or interrupted runs are handled |
| `map_view` | empty | fallback camera for the admin maps, empty for the world view or `zoom/latitude/longitude` |

`GET /api/settings` gives them all, and `PATCH /api/settings` changes those it names and gives them all back, for the administrator alone; a value refused is `invalid`, by the
name of the setting, and changes none. `GET /api/settings/info` gives the server time zone and disk reserve and free space in bytes, with null for unknown free space.
`POST /api/settings/retention` takes the proposed patch and previews the current archive names outside that policy in `disk` and `storage`. It sets `storage_error` if the remote inventory could not be read.
