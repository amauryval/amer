---
name: app-docs
description:
    Keep the application's documentation in step with the code — the API description swag writes from
    the routes' comments (docs/swagger.json, ADR-0006) and the architecture map (docs/architecture.md,
    ADR-0007). Use in the same change as anything that adds, removes or alters an HTTP route, a
    binary, a package, a module, a system table or a front area; and whenever the API doc, the swagger
    or the architecture map is asked about or found stale.
---

# Application documentation

These files are part of the change that makes them stale, never a follow-up. The API of the tables
is described by the instance from its schema (ADR-0022): no comment, no file.

| File                   | Written by                                      | Kept true by                                                                 |
| ---------------------- | ----------------------------------------------- | ---------------------------------------------------------------------------- |
| `docs/swagger.json`    | `mise run generate-api-doc`, never by hand      | `check-api-doc-generated` (run by `test-go`), `internal/api/swagger_test.go` |
| `docs/architecture.md` | hand, in French                                 | `Test_ArchitecturePaths` (every path it names exists) and the review         |
| `docs/packages.md`     | `mise run generate-architecture`, never by hand | `Test_PackagesMap` (it equals the imports of the code)                       |

## A route changes → its `swag` block

Every operation has one declared function whose doc comment carries its block: a first prose line, an
empty `//` line, then the tags. `internal/api/status.go` is the model.

- **`@Tags`** `amer`, or the module's name. **`@Router`** the path under `/api`, with the method.
- **`@x-access`** `"public"` or `"admin"`: who may call it.
- **`@Success` / `@Failure`** the statuses of `spec/engine.md` §6.1 the route can answer, failures as
  `{object} Problem`; the types are the Go types of the answer.
- The route is added to `routes()` of `internal/api/routes.go`, and the contract to the spec.
- Then `mise run generate-api-doc`, and commit `docs/swagger.json` with the change.

`mise run test-go` fails when the description is stale, when a served route is not described, or when an
operation lacks its `x-access`.

## The architecture changes → `docs/architecture.md`

| Change                                        | Section of the map                |
| --------------------------------------------- | --------------------------------- |
| the path of a request, a guard                | Vue d'ensemble                    |
| a system table                                | Modèle de données                 |
| a binary, a package, a module                 | Couches                           |
| the writer, the hooks                         | Écriture                          |
| a file of the work directory                  | Stockage                          |
| a step of the start or of the stop            | Démarrage                         |
| a front area                                  | Front, Vue d'ensemble             |

- **Name the code.** Every node gives the package path, and the file when one file carries it, so the map
  leads into the code.
- **Packages are generated.** Never draw a package graph by hand: after moving code, run
  `mise run generate-architecture` and read the diff. An arrow that should not exist is fixed in the code,
  not in the map.
- **Routes are not listed**: the description does.
- **Paragraphs are short prose**, one idea each. The page reads `#` headings, paragraphs, `` `code` `` and
  ` ```mermaid ` diagrams, nothing else.
- **Diagrams fit the page**: `flowchart TB`, short labels broken with `<br/>`, the classes already used
  (`root`, `module`, `storage`, `bin`).

## Check

```bash
mise run check-api-doc-generated
mise run generate-architecture
go test ./docs ./internal/api
```
