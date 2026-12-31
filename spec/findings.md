# Findings

The gaps the audits found between the specs and the code, one row per finding, grouped by kind. The
`audit` skill gives how a finding is classified, written and removed.

Scope is where the fix lands: `engine`, `admin`, a module's name, or `project` for everything around
the code. Identifiers are stable:
`BLK-n`, `LIM-n`, `TODO-n`, `IMP-n`, with a `P` for a project finding (`TODO-P1`).

## Blockers

What breaks correct use — fixed before any new feature.

| Id    | Scope  | Finding | Effect | Reference |
| ----- | ------ | ------- | ------ | --------- |
| BLK-2 | engine | `gatherMigrations` in `internal/store/gather.go` combines stored scripts without checking the files on disk. Editing an applied file while Amer runs and gathering it with two others removes the edited file and omits the edit from the result. | Local work is lost without warning. Refuse the gather before replacing any file if its content has changed. | `engine-migrations.md` §12.3, §12.4 |
| BLK-3 | engine | In `internal/archives/restore.go`, canceling the context when `Restore` reports the replacement step still returns success and commits the staged directory. The scheduler has no indication that cancellation is too late. | An accepted cancellation can still replace the database. Coordinate the commit with `jobs.Finish` and check cancellation before committing a command-line restore. | `engine-archives.md` §10.4, §10.5, `engine.md` §9 |

## Limitations

What is deliberately not done — scope decisions, not defects.

| Id    | Scope  | Finding | Effect | Reference |
| ----- | ------ | ------- | ------ | --------- |
| LIM-1 | engine | A component whose files were applied cannot be unplugged: its files disappear, which stops the start. | Removing a component needs a way to say so, to be asked when one is really removed. | `engine.md` §4.3 |
| LIM-2 | engine | OpenAPI cannot tell apart two addresses of a project such as `/a/{id}` and `/a/{rest...}`, or `/a/` and `/a/{$}`: of two public functions of one method there, the first by name is described. | Both are served; the description lacks one. | `engine.md` §6.4 |
| LIM-3 | engine | With the functions over geometries, a question of `Analyze` may make PROJ open a file of the server as a grid, by a projection written with `+nadgrids`. DuckDB has no setting against it. | No content comes back. The question is written by the project, whose code opens any file anyway; a text from a visitor is never put in it, nor a projection from one. | `modules.md` §M2 |
| LIM-4 | engine | A FlatGeobuf cannot be imported. | DuckDB crashes on some damaged ones, and Amer with it: 19 of about 1 200 tried. It is converted to a GeoPackage first, as QGIS does. | `engine-files.md` §8.9 |

## Todo

Identified debt: gaps between the specs and the code.

| Id       | Scope  | Finding | Effect | Reference |
| -------- | ------ | ------- | ------ | --------- |
| TODO-A2 | admin | In `useDialogFocus.ts`, unmounting an open dialog releases its listeners without restoring focus. Opening Export with Enter and closing it with Escape leaves focus on the document body at all three widths. Return focus to the connected trigger and cover all closing paths. | Keyboard users lose their place in the record list. | `admin.md` §A0, §A12 |
| TODO-A3 | admin | `ChangelogView.vue` has no keyboard target inside the scrolling main region of `AdminShell.vue`. Make the scrolling region reachable and test Page Down and End on a long release list. | At 360 px Page Down left the scroll position at zero with 2,087 px of content in a 744 px viewport. | `admin.md` §A0, §A13 |
| TODO-A4 | admin | `TableChannel.vue` dims the whole fieldset while the API is off. Keep the explanatory text at full contrast while retaining the indication that changes are not served yet. | The role explanation measures 2.83 to 1 in the light theme and 4.05 to 1 in the dark theme. Editable controls look disabled. | `admin.md` §A0, §A3 |
| TODO-A5 | admin | `HelpLink.vue` names a controls target when `HelpPanel.vue` has not mounted it. Only reference an existing panel. | Contextual help on the structure and exposure tabs has an unresolved relationship in both themes. | `admin.md` §A11 |
| TODO-A6 | admin | Align the visible search prompt and accessible button name in `SearchPalette.vue` and `frShell.ts`. Preserve the icon-only mobile label. | The visible words do not match the accessible name on tablet and desktop, complicating voice control. | `admin.md` §A1 |
| TODO-3 | engine | `InterruptJobRuns` in `internal/store/jobs.go` marks interrupted runs without applying the retention limit used by `EndJobRun`. Apply the limit to each affected job in the same transaction. Test a job with twenty completed runs and an interrupted one, alongside an unrelated job. | The API returns 21 runs after restart. Repeated interruptions grow the history until a run ends normally. | `engine.md` §9 |
| TODO-1   | engine | `engine-backends.md` §15.2 allows concurrent PostgreSQL writes to the same record to win independently of request arrival, while `engine.md` §0 rule 2 makes server arrival order authoritative. Settle the PostgreSQL ordering guarantee or explicitly narrow the shared rule and define the caller-visible result before implementation. | Concurrent unversioned writes can leave a later-arriving request overwritten by an earlier one, contrary to the current engine-wide contract. | `engine.md` §0; `engine-backends.md` §15.2 |

## Improvements

Uncommitted leads, to be decided before being planned.

| Id    | Scope  | Finding | Effect | Reference |
| ----- | ------ | ------- | ------ | --------- |
| IMP-1 | engine | Add a same-fixture benchmark comparing Amer's SQLite-to-Go-to-DuckDB batches with GoGeoServer's direct DuckDB query in `internal/darow/engine/geo.go`; measure the same million-point and million-polygon tiles, separating cold and warm runs and recording latency, bytes and peak memory. Amer's existing benchmark has no direct-query comparator, and GoGeoServer has no tile benchmark. | There is no measured basis to say whether avoiding the intermediate transfer outweighs Amer's aggregation and smaller low-zoom output. | `engine-geometry.md` §14.6 |
| IMP-A1 | admin | The production build reports 630 kB for the main JavaScript chunk and 1,072 kB for the map background chunk after minification. Measure first load and first map opening separately before deciding which imports to defer. | Smaller initial transfers may improve startup on slower devices. The build warning alone does not establish a slowdown. | `admin.md` §A0, §A5 |
| IMP-A2 | admin | In `ExportDialog.vue`, give field search a full row or a persistent label at phone width. | At 360 px the bulk selection action leaves the search prompt visibly truncated. | `admin.md` §A0, §A12 |
| IMP-3 | engine | Measure queue wait and end-to-end response latency separately from the commit window in `internal/store/status.go`. Include mixed writes, file exports, map traffic and searches that return no rows. | Commit latency alone cannot explain a user waiting for a queued write or a slow read. | `engine.md` §10 |
| IMP-A3 | admin | Show the age of the newest remote copy in the watch summary alongside the existing storage warnings in `archiveRisks.ts` and `watchPoints.ts`. | An older remote copy can satisfy the presence check even when the most recent recovery point is only local. | `admin.md` §A1, §A7 |
