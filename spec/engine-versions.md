# Amer — the versions of the API

Companion of `engine.md`, whose rules hold here (ADR-0034). Step 4 ter.

## §13.1 What a version is

A version is a contract over the tables, not a copy of them: the tables it serves, the name it gives each, and the fields it serves of each with their names. The
records exist once, and what one version writes, the others read.

- **`/api` stays** as it is and follows the tables; an instance without a version works as before.
- **Its name** is given by Amer: `v1`, then the next number. That of a deleted version is never given again.
- **Its names** obey the rules of the names of tables and fields (`engine.md` §4.1), and are unique within the version. A table is served once in it. The system fields are always served, under their own names.
- **Who may read or write stays on the table**, the same everywhere: a version opens nothing, and a table whose API is off answers as absent. A field a visitor may
  not read is absent for them in a version too.
- A value is never converted.

## §13.2 What it serves

| Address                               | Serves                                                                        |
| ------------------------------------- | ----------------------------------------------------------------------------- |
| `/api/v1/t/{table}`, `/{id}`          | the records, read and written as in `engine.md` §6.2, under the version's names |
| `/api/v1/batch`                       | several writes, all or none                                                   |
| `/api/v1/openapi.json`                | its description, for the administrator                                        |
| `/ws?version=v1`                      | real time: the tables followed and signalled go by its names                  |

- **Everything goes by its names**: the parameters, the bodies, the records, those included, and the refusals with their paths and params. The real name
  of a table or a field that has another one there is unknown, as one left out is.
- A relation gives the `id` it points at, even when the version does not serve the table pointed at; it cannot then be included.
- A create that lacks a required field the version leaves out is refused (`required`), under the field's own name: that version cannot create in this table.
- The files, the functions, the sign-in and the settings have no version.
- `amer gen -api v1` writes the client of a version, `amer gen` that of `/api`.
- A version that does not exist, or switched off, answers `not_found`.

## §13.3 When the tables change

| Change                                     | What the versions do                                                              |
| ------------------------------------------ | --------------------------------------------------------------------------------- |
| a table or a field renamed                 | they follow it and keep the name they give                                        |
| a table or a field added                   | they do not serve it until it is added to them                                    |
| a table or a field deleted                 | refused, `served`, while one serves it                                            |
| the type of a field, or the table it points at, changed | refused, `served`, while one serves it                               |
| a constraint, an index, the rights changed | they follow the table                                                             |

`served` is a 409 whose `params` give the `table`, the `field` when it is one, and `versions`, the names of those concerned. A version switched off still holds what it serves, since it may be switched
on again; deleting it lets go of it.

**With migrations** (`engine-migrations.md`), a change of a version is written as one, and a change of the tables that moves one, a rename, carries it too: the comment of
the step takes `versions`, by name, each whole, or null for one deleted. The start refuses a step after which a version serves what no longer exists, or a field of another type.

## §13.4 Their administration

For the administrator alone. A change carries the schema `version` it was made from and makes a new one, as a change of a table does (`engine.md` §6.3).

| Request                              | Does                                                                                       |
| ------------------------------------ | ------------------------------------------------------------------------------------------ |
| `GET /api/versions`                  | `{"version": …, "versions": […]}`, by number, each with `name`, `on`, `last_used_at` or null, and `tables`: a list of `name`, `table` and `fields`, a list of `name` and `field` |
| `POST /api/versions`                 | creates the next one, on, from the copy of another, `{"version": …, "from": "v1"}`, or, without `from`, from the tables whose API is on, with all their fields; 201, `{"name": …, "version": …}` |
| `PUT /api/versions/{name}`           | replaces its `on` and `tables`; `{"version": …}`                                            |
| `DELETE /api/versions/{name}?version=` | deletes it; `{"version": …}`                                                             |

- A refusal of a content is `invalid`, its paths being `tables.<n>.name`, `tables.<n>.table`, `tables.<n>.fields.<n>.name` and `.field`: `pattern`, `duplicate`, `unknown` or `required`.
- **The last use** of a version is the time of the last request it answered, whoever asked, to the minute. It is kept apart from the schema, and written once a minute at most.
