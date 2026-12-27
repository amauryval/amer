---
name: app-docs
description:
    Keep the application's documentation in step with the code — the API description swag writes
    from the routes' comments (docs/swagger.json, ADR-0006) and the architecture map
    (docs/architecture.md, ADR-0007), both shown at /admin/docs. Use in the same change as anything
    that adds, removes or alters an HTTP route (a handler, a resource.Register, a platform route), a
    module, a binary, a package, a table, a document kind, a pointer
    between documents or a front area; and whenever the API doc, the swagger or the architecture map
    is asked about or found stale.
---

# Application documentation

This skill describes the skeleton built on `go-pkg`. Step 1 of `spec/ROADMAP.md` replaces that code and
step 2 reopens how the API is described (ADR-0006): each updates this skill in its branch.

Two files of the Go package `docs` are embedded (`docs/packages.md` is generated and checked beside
them, never shown) in every binary and shown to the administrator at `/admin/docs`
(`go-pkg/spec/packages/apidoc.md`, `web-platform/spec/areas/docs-page.md`). They are part of the
change that makes them stale, never a follow-up.

| File                   | Written by                                      | Kept true by                                                                           |
| ---------------------- | ----------------------------------------------- | -------------------------------------------------------------------------------------- |
| `docs/swagger.json`    | `mise run generate-api-doc`, never by hand      | `check-api-doc-generated` (run by `test-go`) and `cmd/internal/modules/apidoc_test.go` |
| `docs/architecture.md` | hand, in French                                 | `Test_ArchitecturePaths` (every path it names exists) and the review                   |
| `docs/packages.md`     | `mise run generate-architecture`, never by hand | `Test_PackagesMap` (it equals the imports of the code)                                 |

## A route changes → its `swag` block

Every operation has one declared function whose doc comment carries its block: a first prose line,
an empty `//` line, then the tags. `swag` merges two operations written in one comment and ignores a
comment inside a function body.

```go
// summary serves the route: a thing and every document it reaches.
//
//	@Summary	A thing and every document it reaches
//	@Tags		amer
//	@Param		id	path	string	true	"Thing id"
//	@Produce	json
//	@Success	200	{object}	data.Summary
//	@Failure	404	{object}	apperr.Problem
//	@x-access	"public"
//	@Router		/amer/things/{id}/summary [get]
func (s *Server) summary(w http.ResponseWriter, r *http.Request) {
```

- **Where the block lives.** On the handler when it is a declared function or method. A route with
  no handler of its own — the five operations `resource.Register` serves for a document, a closure,
  the sign-in's routes — has its block on an empty `doc<Operation><Document>` function in the
  `routes_doc.go` of the package that mounts it, under `//go:build apidoc` (read by `swag`, never
  compiled): `internal/<module>/rest/routes_doc.go`, `go-pkg/starter/routes_doc.go`,
  `go-pkg/auth/routes_doc.go`. A new document kind adds its five functions there, copied from a
  sibling kind.
- **`@Tags`** the module's name, or `platform`. **`@Router`** the path under `/api/v1`, with the
  method; a platform route names `{module}`, never a module.
- **`@x-access`** `"public"`, `"guest"` or `"admin"`: the scope the route actually sits in — the
  group's `Scopes.Guest` / `Scopes.Admin`, and `ByMethod` making every write `admin`
  (`go-pkg/spec/packages/auth.md`).
- **`@Success` / `@Failure`** the statuses of the route's error mapping in its spec (§6 of the
  module's `back.md`), failures as `{object} apperr.Problem`; the types are the Go types of the body
  and the answer.
- Then `mise run generate-api-doc`, and commit `docs/swagger.json` with the change.

`mise run test-go` fails when the description is stale, when a route the router serves has no block
(`apidoc.Missing` names it) or when an operation lacks its `x-access` (`apidoc.Unscoped`).

## The architecture changes → `docs/architecture.md`

Update the map in the same change when it adds, removes, renames or moves:

| Change                                                | Section of the map                                |
| ----------------------------------------------------- | ------------------------------------------------- |
| a binary, `cmd/internal/*`                            | Couches, Démarrage                                |
| a package of `go-pkg/`                                | Couches                                           |
| a module, or a package or file of `internal/<module>` | Couches, Module … (a new module: its own section) |
| a document kind, a field or a pointer (`Targets`)     | Modèle de données                                 |
| a table, a database                                   | Stockage                                          |
| a step of the start-up or of the request path         | Démarrage, Vue d'ensemble                         |
| a front area                                          | Front, Vue d'ensemble                             |

- **Name the code.** Every node gives the package path, and the file when one file carries it
  (`store/refs.go`), so the map leads into the code. A node naming a path that no longer exists is a
  bug: check each path the change touches still resolves.
- **Packages are generated.** The views of the packages and their imports are
  `docs/packages.md`: never draw a package graph by hand; after moving code, run
  `mise run generate-architecture` and read the diff — an arrow that should not exist is a breach of
  the repository's layering, to fix in the code, not in the map. A two-way arrow between two nodes
  (a directory importing another that imports it back) fails `Test_PackagesOneWay`: move the shared
  piece down until the arrow goes one way.
- **Routes are not drawn.** The table of the routes and their access is built from the description;
  the map never lists routes.
- **Paragraphs are prose**, shown justified across the page.
- **The grammar the page reads**: `#` or `##` headings (one entry of the section bar each),
  paragraphs, `` `code` ``, and fenced ` ```mermaid ` diagrams; nothing else is rendered.
- **It opens on two pictures**: `Vue d'ensemble` (a flowchart of a click, from the page to the
  database and back through the socket, each node naming its code) and `Modèle de données` (one
  `classDiagram` per module: each document with its fields, each pointer an association with its
  multiplicities and its field, an activity's roles a composition). Keep both simple: business
  fields only, no `id`/`label`/timestamps, no pointer field drawn as an attribute.
- **Paragraphs are short**: one idea each, a long section cut into several.
- **Diagrams fit the page width**: prefer `flowchart TB`, short labels broken with `<br/>`, and the
  classes already used (`platform`, `module`, `storage`, `bin`) for the layers' colours.

## Check

```bash
mise run check-api-doc-generated
mise run generate-architecture
go test ./docs ./cmd/internal/modules
```

and open `/admin/docs` when a diagram changed: a
diagram that does not parse shows `Ce diagramme n'a pas pu être dessiné.`
