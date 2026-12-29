# Amer — the versions of the API

Companion of `engine.md`, whose rules hold here (ADR-0034). Step 4 ter.

## §13.1 What a version is

A version is a contract over the tables, not a copy of them: the tables it serves, the name it gives each, and the fields it serves of each with their names. The
records exist once, and what one version writes, the others read.

- **There is always a current version**, `v1` at first: it follows the tables, serving those whose API is on under their own names. A front reads `/api/v1` from the first day; `/api`, without a number, is always the current one.
- **Going to the next version** freezes the current one as the tables are, and the next number becomes the current one: whoever reads `/api/v1` goes on, at the same address, while the tables change under `v2`.
- What follows on what a version holds is about the frozen ones: the current one holds nothing, and keeps nothing from changing. The number of a deleted version is never given again.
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
- `amer gen -api v1` writes the client of a version, the current one included, which goes on working once it is frozen; `amer gen` that of `/api`.
- `/api/v1` and the others answer in the same way for the current version, as `/api` does.
- A version that does not exist, or switched off, answers `not_found`.
- **In real time**, a change of a version is signalled to those following it as a change of the tables they follow; one switched off or deleted closes its connections. What is followed keeps
  its real table through a rename.
- **A table renamed meanwhile** never has a request read or write under a name that means something else: the names are those of one state of the schema, from the request to its answer.

## §13.3 When the tables change, for a frozen version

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
It refuses so the files of a component too, naming the versions: they let go of it under the former binary first.

## §13.4 Their administration

For the administrator alone. A change carries the schema `version` it was made from and makes a new one, as a change of a table does (`engine.md` §6.3).

| Request                              | Does                                                                                       |
| ------------------------------------ | ------------------------------------------------------------------------------------------ |
| `GET /api/versions`                  | `{"version": …, "current": "v2", "current_used_at": …, "versions": […]}`, the frozen ones by number, each with `name`, `on`, `last_used_at` or null, and `tables`: a list of `name`, `table` and `fields`, a list of `name` and `field` |
| `POST /api/versions`                 | freezes the current one, on, with the tables whose API is on and all their fields, `{"version": …}`; 201, `{"name": "v1", "current": "v2", "version": …}` |
| `PUT /api/versions/{name}`           | replaces its `on`, `deprecated` (§13.5) and `tables`, all three given; `{"version": …}`          |
| `DELETE /api/versions/{name}?version=` | deletes it; `{"version": …}`                                                             |

- A refusal of a content is `invalid`, its paths being `tables.<n>.name`, `tables.<n>.table`, `tables.<n>.fields.<n>.name` and `.field`: `pattern`, `duplicate`, `unknown` or `required`.
- **The last use** of a version is the time of the last request it answered, whoever asked, to the minute. It is kept apart from the schema, and written once a minute at most.

## §13.5 Retiring the former versions

- **A version deprecated** answers as before. Each of its answers carries the header `Deprecation` with the time it was deprecated (RFC 9745), the opening of `/ws` included, its OpenAPI and the client of
  `amer gen` say it, and it still holds what it serves. `deprecated_at`, null at first, is in what `GET /api/versions` gives of it; `PUT` takes `deprecated`, true or false, the time being the server's and kept while it stays true. Deprecating signals nothing in real time.
- **Several at once**: `POST /api/versions/retire`, `{"version": …, "keep": "v8", "how": "deprecate"}`, does so to every frozen version before the one kept, or deletes them with `"delete"`, all or none, in one change of the
  schema and one migration. `keep` is a frozen version or the current one, else `unknown`. It answers `{"version": …, "versions": […]}`, the names of all
  those before the one kept; a version already deprecated keeps its time, and nothing to change changes nothing.
- Nothing is retired by itself, at a date or for lack of use.
