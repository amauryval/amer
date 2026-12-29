# Amer — the APIs and their versions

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
| `/api/v1/table/{table}`, `/{id}`          | the records, read and written as in `engine.md` §6.2, under the version's names |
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

| Request                                    | Does                                                                                  |
| ------------------------------------------ | ------------------------------------------------------------------------------------- |
| `GET /api/apis`                            | `{"version": …, "apis": […]}`, `main` first, then by name: each with `name`, `current`, `current_used_at`, `tables`, for `main` those whose API is on with all their fields, and `versions`, the frozen ones by number, each with `name`, `on`, `deprecated_at`, `last_used_at` and `tables`: a list of `name`, `table`, `allows` (§13.6) and `fields`, a list of `name` and `field` |
| `POST /api/apis`                           | a named one, `{"version": …, "name": "shop", "tables": […]}`; 201, `{"name": …, "current": …, "version": …}` |
| `PUT /api/apis/main`                       | what it allows, `{"version": …, "allows": {"items": ["read"]}}`, a table left out staying as it is; `{"version": …}` |
| `PUT /api/apis/{api}`                      | what the current version of a named one serves, `{"version": …, "tables": […]}`; `{"version": …}` |
| `PUT /api/apis/{api}/name`                 | renames a named one (§13.6), `{"version": …, "name": "store"}`; `{"version": …}`   |
| `DELETE /api/apis/{api}?version=`          | a named one with all its versions; `{"version": …}`                                   |
| `POST /api/apis/{api}/versions`            | freezes its current version, on, `{"version": …}`; 201, `{"name": "v1", "current": "v2", "version": …}` |
| `PUT /api/apis/{api}/versions/{name}`      | replaces the `on`, `deprecated` (§13.5) and `tables` of a frozen one, all three given; `{"version": …}` |
| `DELETE /api/apis/{api}/versions/{name}?version=` | deletes it; `{"version": …}`                                                   |
| `POST /api/apis/{api}/versions/retire`     | retires several (§13.5)                                                               |

- A refusal of a content is `invalid`, its paths being `tables.<n>.name`, `tables.<n>.table`, `tables.<n>.fields.<n>.name` and `.field`: `pattern`, `duplicate`, `unknown` or `required`.
- **The last use** of a version is the time of the last request it answered, whoever asked, to the minute. `/shop/api` counts for its current version; `/api`, which the administration itself reads, does not. It is kept apart from the schema, and written once a minute at most.

## §13.5 Retiring the former versions

- **A version deprecated** answers as before. Each of its answers carries the header `Deprecation` with the time it was deprecated (RFC 9745), the opening of `/ws` included, its OpenAPI and the client of
  `amer gen` say it, and it still holds what it serves. `deprecated_at`, null at first, is in what `GET /api/apis` gives of it; `PUT` takes `deprecated`, true or false, the time being the server's and kept while it stays true. Deprecating signals nothing in real time.
- **Several at once**: `POST /api/apis/{api}/versions/retire`, `{"version": …, "keep": "v8", "how": "deprecate"}`, does so to every frozen version before the one kept, or deletes them with `"delete"`, all or none, in one change of the
  schema and one migration. `keep` is a frozen version or the current one, else `unknown`. It answers `{"version": …, "versions": […]}`, the names of all
  those before the one kept; a version already deprecated keeps its time, and nothing to change changes nothing.
- Nothing is retired by itself, at a date or for lack of use.

## §13.6 Several APIs — step 4 quater

An instance serves one API, `main`, at `/api`, and as many named ones as wanted, each for one front, at `/shop/api` for `shop`, under the prefix when there is one. All
that is said above of the versions of `/api` holds for each: its own numbers, its own frozen versions, its own last uses.

- **A named one serves what is chosen for it**, tables, fields and names, as a frozen version does. Its current version is changed at will and does not follow the tables: a table or a field added is not in it until it
  is added to it. `main` alone follows them.
- **It holds what it serves**, its current version included: deleting or retyping it is refused (§13.3), a rename is followed. `versions` then gives `shop/v2`, and `v1` for those of `main`.
- **Freezing** its current version makes the next one start as a copy of it.
- **What it allows on each table**, `allows`: one or more of `read`, `create`, `update` and `delete`, for everyone, the administrator included. It opens nothing: the rights of the table are needed besides. A write not allowed is
  `method_not_allowed`, in a batch too, which is then refused whole, and neither OpenAPI nor the client has it. A table without `read` is, to be read, included or followed, as one not served; the record a write answers is given all the same.
  `main` allows the four on a table until it is changed there, and a version frozen from it keeps what it allowed.
- **On `main`**, `allows` is kept with the rights of the table: it follows its rename, and goes with it in a migration. `as=admin`, for the administrator alone, is outside what `main` allows, for a write and a batch as for a read, at `/api` without a number: the
  administration works so, whatever the fronts are allowed. It lifts nothing elsewhere, real time included, and the writes of the project in Go are not concerned. A change of it is signalled in real time as one of the tables it is said of.
- **The rights stay on the table**, the same in every API. A table served by a named one is still in `main` when its API is on, and absent from both when it is off: what a visitor or a user may read is decided by its rules alone.

| Address                                           | Serves                                             |
| ------------------------------------------------- | -------------------------------------------------- |
| `/shop/api/table/{table}`, `/{id}`, `/shop/api/batch` | the records, by the names of its current version |
| `/shop/api/v1/…`                                  | the same for one of its versions, the current one included |
| `/shop/api/openapi.json`, `/shop/api/v1/openapi.json` | its description, for the administrator         |
| `/shop/ws`, `/shop/ws?version=v1`                 | real time, by its names                            |

- The files, the functions, the sign-in and the administration are common to all, under `/api` alone; so is a channel of the project, followed from any `/ws`.
- `amer gen -api shop` writes the client of its current version, `-api shop/v1` that of one, with the common addresses as they are.
- **Its name** is of lower case letters, digits and hyphens, a letter first, 40 characters at most (`pattern`); `api`, `ws`, `main` and what reads as a version, `v1`, are `reserved`.
- **Renamed**, it keeps what it serves and allows, its versions, their numbers and their last uses. Its addresses are those of the new name at once: the former ones no longer exist, nothing leads from one to the other, and the connections of its
  `/ws` are closed as those of a deleted one. The name is checked as that of a new one; its own changes nothing. `main` is not renamed (`not_found`).
- **An address is never taken from the project**: a name that is the first element of the address of one of its functions or pages is refused (`taken`), and such a function added later stops the start, which names both.
  Everything under `/shop/api` and `/shop/ws` is then Amer's; the rest of `/shop/` stays the project's.
- An API deleted and made again under the same name goes on from the number after its last one, and so does one made under a name given up by a renaming. One renamed to a name used before keeps its numbers, its next one being after the last of both.
- With migrations, a version of a named one is written `shop/v1` in the comment of a step.
