# Administration — Specification

The interface served at `/_/`, the only one Amer has. `engine.md` is the main file and its rules hold
here. It configures what an instance stores and serves, then shows and edits its data.

## §A0 Rules

1. **Vue 3, TypeScript, Tailwind and DaisyUI** (ADR-0013), in `web/`, embedded in the binary. An
   existing component of the owner's is reused before a new one is written, and only what a screen uses
   is brought in.
2. The admin goes through the same API as any application: rules, versions, hooks and sync apply.
3. The administrator's role is apart from the scope roles, and each of their changes is recorded.
4. Every text is in French, in one catalog; the server sends codes (ADR-0003).

## §A1 Tables and rules — step 2

- Create, change and delete tables, fields, indexes and access rules. The API follows without a
  restart.
- Try a rule as a visitor or as a given account before saving it.
- Before a destructive change: the number of records touched, a backup, a confirmation.
- Each change writes its migration (`engine.md` §4.2).

## §A2 Channels — step 2, then one channel per step

One screen shows, table by table, what leaves Amer, by which channel and for whom. Nothing is served
until it is switched on there.

| Channel                              | Settings                                                    | Step |
| ------------------------------------ | ----------------------------------------------------------- | ---- |
| REST API                             | visible fields, rules, public access and publication filter | 2    |
| Real time                            | on or off                                                   | 3    |
| Geographic layers                    | attributes, zoom levels, services                           | 7    |
| MCP                                  | tables readable, tables writable, functions                 | 8    |
| Offline                              | on or off, scope, conflict policy                           | 9    |

A preview shows the exact answer a visitor or a given account receives. The address of each channel
is copied from this screen with an example of a call. These settings are saved with the schema, in
the same migrations.

## §A3 Data as a table — step 5

- Columns and inputs made from the schema: text, number, boolean, date, relation, file.
- Sort, filter, full-text search and pagination on the server; editing in place.
- CSV import with a preview and an error report, and export; GeoJSON at step 6.
- When the record changed meanwhile, both versions are shown.

Until step 5, the admin only lists the records of a table and edits one in a plain form. The table
and the form inputs are the owner's existing components.

## §A4 Data on a map — step 6

Points, lines and polygons drawn and edited, with snapping, undo and redo; the selection is shared
with the table and the attributes edited beside the map. Records are shown as tiles filtered by the
rights; only the one being edited is loaded whole. The map and its
drawing tools are the owner's existing components.
