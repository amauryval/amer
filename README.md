# Amer

**Shape your backend. Ship your application.**

Amer gives your project a backend you can configure instead of building from scratch. Create tables
and access rules in the admin; Amer serves them through a REST API, with generated OpenAPI
documentation and a dependency-free TypeScript client.

Use the ready-to-run Go binary, or embed Amer in your Go application and add your own routes,
functions and hooks. Your project keeps its own frontend and application-specific behavior; Amer
provides the backend foundation.

### Why teams choose Amer

- **Configure, then build:** tables and access rules are managed in the admin, and the API follows
  the model you create.
- **One backend, two ways to use it:** start with the standalone binary or import the same engine
  into a Go project when you need custom behavior.
- **Evolve without losing track:** versioned APIs and file-based migrations keep changes explicit
  as your application grows.
- **Keep the stack focused:** SQLite stores application data; DuckDB handles analysis, data files
  and map tiles. OIDC sign-in and encrypted S3-compatible archives are built in.

### Features

**Model data and publish an API.** Create tables and fields in the administration, set access rules,
and choose which tables and operations the API exposes. The REST API, OpenAPI description and
TypeScript client are generated from that model.

<!-- Screenshot to add: ![Table and record management](docs/screenshots/model-data.png) -->

**Control access with your identity provider.** Connect an OIDC provider such as Pocket ID or
Zitadel. Provider roles determine what signed-in users can do; visitors can use only what the
configured rules make public. The administration always requires a sign-in.

![Table access and API settings in Amer's administration](docs/audit-2026-12-31/diffusion-bureau.png)

*Configure API exposure, public access, role permissions and real-time notifications for each table.*

**Evolve APIs and schemas deliberately.** Publish named APIs for different frontends and keep
numbered versions available as contracts change. In development, Amer can write schema changes to
migration files; deployments validate and apply pending migrations at startup, with an archive
made before changes that may affect data.

<!-- Screenshot to add: ![Named APIs and versions](docs/screenshots/api-versions.png) -->
<!-- Screenshot to add: ![Schema migrations](docs/screenshots/schema-migrations.png) -->

**Build responsive frontends with generated clients.** Generate a dependency-free TypeScript client
for the current, named or versioned API. It supports visitor and signed-in-user access, writes,
sign-in and real-time subscriptions. WebSocket messages signal that a table changed; clients read
the updated records through the API.

<!-- Screenshot to add: ![Generated TypeScript client documentation](docs/screenshots/typescript-client.png) -->

**Extend the backend in Go.** Use Amer as a standalone binary or import it into your Go application.
Add RPC functions, custom HTTP routes, write hooks and real-time channels; serve your own frontend
alongside Amer when useful.

<!-- Screenshot to add: ![Go functions and extension points](docs/screenshots/go-functions.png) -->

**Work with files and geographic data.** Keep uploaded files with the instance, analyze supported
data files and selected records with DuckDB, and serve map tiles from geometry fields. SQLite is the
default durable store; DuckDB handles analysis and geographic processing rather than replacing it.

<!-- Screenshot to add: ![Data file management](docs/screenshots/data-files.png) -->
<!-- Screenshot to add: ![Geographic records on a map](docs/screenshots/map-view.png) -->

**Back up and restore the instance.** Amer creates scheduled or on-demand archives of the database
and files, and can restore them. Configure an S3-compatible destination to keep encrypted copies
off the server.

<!-- Screenshot to add: ![Instance archives and restore](docs/screenshots/archives.png) -->

[Try Amer locally](#quick-start) · [Embed it in Go](#as-a-go-package) ·
[Deploy it](#going-online) · [Explore the architecture](docs/architecture.md)

## Requirements

[mise](https://mise.jdx.dev/), which installs the toolchain listed in [mise.toml](mise.toml). Entering the
directory runs `mise install` and `mise run setup` (the front's dependencies, the pre-commit hooks).

A C and C++ compiler (`gcc` and `g++`, or `clang`) is needed besides: DuckDB, which makes the map's vector tiles,
is built with cgo. A project importing the package needs it too. At the first tile an instance downloads the spatial
extension of DuckDB into `duckdb/extensions` of its work directory; a server without the Internet has it put there by hand.

## Quick start

From the repository root, install the tools and start the development instance with its admin:

```sh
mise install
mise run setup
mise run dev
```

Open [http://localhost:5173/admin/](http://localhost:5173/admin/) and sign in as `demo-admin`. On an empty
`./data` directory, Amer loads sample tables and records for you to explore. You can also create a
table named `items`, add a text field named `title`, and save a record.

To try the API, open that table's **Diffusion** tab, enable the API and public read access, then run:

```sh
curl http://127.0.0.1:3000/api/table/items
```

Stop the development servers with `Ctrl+C`. Your instance data stays in `./data`. The `dev` task uses
a simulated sign-in for local development; it is not included in the release build.

## Development

| Command                | Does                                                              |
| ---------------------- | ----------------------------------------------------------------- |
| `mise run dev`         | The instance on `./data` and the admin's dev server, together     |
| `mise run dev-server`  | The instance alone, port 3000, its admin rebuilt when it changed |
| `mise run dev-front`   | The admin's dev server alone, on `http://localhost:5173/admin/`   |
| `mise run test-all`    | Every test                                                        |
| `mise run lint`        | The linters of Go and the front, and the specs' limits            |
| `mise run format`      | Format Go and the front                                           |
| `mise run bench`       | Measure the storage                                               |
| `mise run build-app`   | Build `bin/amer`, admin included                                  |
| `mise run db-shell`    | Open `./data/amer.db` read-only in `sqlite3`                      |

`mise tasks` lists the others.

## Running

```sh
./bin/amer serve                                        # data in bin/data/, http://127.0.0.1:3000/admin/
./bin/amer serve -workdir /srv/app
./bin/amer gen -workdir /srv/app -out client.ts          # the TypeScript client of the tables
./bin/amer gen -workdir /srv/app -api v1 -out client.ts  # that of a version of the API
./bin/amer gen -workdir /srv/app -api shop -out shop.ts  # that of a named API, or shop/v1
./bin/amer gen -migrations ./migrations -out client.ts   # from the migrations, without a database
```

The file of `amer gen` depends on nothing and holds two clients: `createClient()` reads, calls and follows as a visitor;
`createUserClient()` also writes, signs in and out, and reads and follows as the signed-in user. Each call of their
`follow` opens its own WebSocket.

| Flag          | Environment      | Default                                 |
| ------------- | ---------------- | --------------------------------------- |
| `-workdir`    | `WORK_DIR`       | `data/` beside the executable           |
| `-host`       | `HOST`           | `127.0.0.1`                             |
| `-port`       | `PORT`           | `3000`                                  |
| `-trusted-proxy` | `TRUSTED_PROXY` | none; the addresses or ranges of the proxies in front, separated by commas |
| `-base-path`  | `BASE_PATH`      | none; the [prefix](#under-a-prefix) of the addresses of Amer, `/amer`; also for `gen` |
| `-front`      | `FRONT_DIR`      | none; the directory of your built front, served at the root |
| `-migrations` | `MIGRATIONS_DIR` | none; the directory of your [migrations](#migrations) |
| `-write-migrations` | `WRITE_MIGRATIONS` | `false`; write the changes of the tables in that directory, for development |
| `-demo`       | `DEMO`           | `false`; load the demonstration on an instance without tables |

`-demo`, or `Options.Demo` of the package, loads a library to try Amer with: seven tables, their records,
covers, geometries and data files, its books open to visitors, only on an instance without tables and never beside migrations.
`mise run dev` and `dev-server` load it by default on `./data`; with `DEMO=false` in `.env.local`, they do not.

All but `-workdir` are those of `serve`, `-base-path` and `-migrations` being also those of `gen`; `restore` also takes `-migrations` and `-write-migrations`. The size of the files sent, the hour of the archive of the night and the limit of
requests per address are changed in the administration, without a restart.

`LOG_LEVEL` is `debug`, `info`, `warn` or `error`. mise loads `.env` and `.env.local` for its tasks.

## Sign-in

The administration needs a sign-in; visitors get what the rules open. `serve` does not start without one.

**In production**, an OIDC provider, Pocket ID or Zitadel:

| Flag               | Environment                                       | Holds                                              |
| ------------------ | ------------------------------------------------- | -------------------------------------------------- |
| `-auth-provider`   | `AUTH_PROVIDER`                                   | `pocketid` or `zitadel`                            |
| `-auth-issuer`     | `AUTH_ISSUER`                                     | the provider's address, `https` beyond loopback    |
| `-auth-audience`   | `AUTH_AUDIENCE`                                   | the client id of this instance at the provider     |
| `-auth-admin-role` | `AUTH_ADMIN_ROLE`                                 | the administrator's role there, `admin` by default |
|                    | `AUTH_REDIRECT_URL`                               | the public address of the instance                 |
|                    | `AUTH_CLIENT_SECRET`                              | the client's secret at the provider                |
|                    | `AUTH_COOKIE_SECRET` or `AUTH_COOKIE_SECRET_FILE` | what seals the cookie, 32 bytes at least           |

Declare at the provider, `<origin>` being that of `AUTH_REDIRECT_URL`: the callback
`<origin>/api/auth/callback` and the logout `<origin>/api/auth/signed-out`. The provider must offer token
introspection. While it does not answer, the instance serves its visitors and nobody signs in.

**In development**, the sign-in is simulated: signing in is picking, without a password, `demo-admin`, the
administrator, a `demo-<role>` for each role the tables, functions and channels name, or `demo-none`, without any. It
takes a binary built with `-tags authdemo`, `AUTH_DEMO=true` (or `-auth-demo`), no provider setting and a
loopback host. The task `dev` turns it on. The release build does not have the tag.

## A front at the root

With `-front` or `FRONT_DIR`, the files of a built front are served at `/`, and `index.html` answers any path without an
extension, for the front's router. The directory must hold an `index.html`. `/api/`, `/admin/` and `/ws` stay Amer's ([or its prefix](#under-a-prefix)), names
beginning with a dot are never served, and what is under `assets/` is kept a year by the browsers.

## Under a prefix

An application with an `/api` of its own gives Amer a prefix at the start, `-base-path /amer` or `Options.BasePath`:
lower case letters, digits and hyphens, one element or more. The API, `/ws` and the admin then answer under it alone,
and everything Amer writes follows: the client of `amer gen -base-path /amer`, OpenAPI, the sign-in and the two
addresses to declare at the provider. The rest of the domain is yours:

```go
app := amer.New(amer.Options{WorkDir: "data", BasePath: "/amer", Front: front, Auth: auth})
app.FunctionAt("orders", "GET /api/orders", listOrders) // your own API
```

| Address                     | Answers                                                 |
| --------------------------- | ------------------------------------------------------- |
| `/api/orders`               | `listOrders`                                            |
| `/`                         | your front                                              |
| `/amer/api/table/{table}`   | the records                                             |
| `/amer/api/rpc/{name}`      | the functions called by name                            |
| `/amer/admin/`              | the admin                                               |

Without a prefix, `/api/`, `/ws` and `/admin/` are Amer's.

## Navigation between the application and Amer

The application links to `/admin/` with Amer's prefix when configured. With `BASE_PATH=/amer`, its link points to
`/amer/admin/`.

When embedding Amer, set `amer.Options.AppHomePath` to show a return link in the administration's account menu.
Use `/` for an application at the root or `/app/` for one served at that path. An empty value hides the link.

## The tables

They are created and changed in the admin, in development as in production. Without migrations they live in the database
alone (ADR-0023): there is no file to write, deploy or keep in step, and each instance has its own.

## Several APIs and their versions

`/api` is the main API: it serves every table whose API is on, all four operations unless you restrict a table there
(`as=admin` lets the administrator read and write past that, at `/api` alone). In the admin you can add **named APIs** over the same
records, one by front: `shop`, at `/shop/api`, serves only the tables and fields chosen for it, under the names and for
the operations (read, create, update, delete) chosen. A named API can be renamed: its addresses change at once. The rights stay on the tables. Files, functions and sign-in stay
under `/api`.

Each API has numbered versions. **Start a front on `/api/v1`** (or `/shop/api/v1`): freeze it before renaming or
removing what it uses, and it keeps its address and names while v2 moves on. A former version can be deprecated (its
answers carry `Deprecation`, RFC 9745) or deleted; nothing is retired by itself. `amer gen -api v1`, `shop` or
`shop/v1` writes its client, and a program using the package calls `GenerateVersionTypeScript`.

## Migrations

So that an update of your application changes its tables, with their values, keep migrations in your repository
(ADR-0033). They are SQL files Amer writes, `20261229-161205_items_rename_nom_to_titre.sql`, applied at the start in the
order of their names, all or none.

- **Develop**: run with `-migrations ./migrations -write-migrations` and change the tables in the admin. Each change adds
  a file; commit them with your code. The last ones, when no other instance has applied them, can be gathered into one.
- **Deploy**: give the files, `-migrations DIR`, or embedded in your program. The missing ones are applied at the start,
  after an archive of the data.
- **First time**, on an instance that already has tables: written and with no file, its structure becomes the first one,
  `…_start.sql`. Elsewhere that file must make exactly the structure in place, or the start stops.
- **A loss refused**: a step that would lose values it does not accept, or that records break (required, unique, bounds),
  stops the start and nothing is changed. Fix the data, or the file if it was never applied anywhere; adding
  `"accept_loss":true` to its comment accepts that the values go.
- **An online change to bring back**: a change made on a deployed instance is recorded there. Download it
  (`GET /api/migrations`, then `/api/migrations/{name}`) and commit it before the next update, which otherwise stops.

```go
//go:embed migrations
var files embed.FS

migrations, err := fs.Sub(files, "migrations")
if err != nil {
	return err
}
app := amer.New(amer.Options{WorkDir: "data", Port: 3000, Migrations: migrations})
```

In development, set `WriteMigrations: "migrations"` instead: the directory is read and written.

A front follows the tables switched on for real time through the WebSocket `/ws`: it is told that a table changed, never
what, and reads it again through the API.

## As a Go package

A project imports `github.com/amauryval/amer` to add functions, hooks around the writes, channels and
components bringing their own tables:

```go
app := amer.New(amer.Options{WorkDir: "data", Port: 3000,
	Auth: amer.Auth{Demo: true}, // development, built with -tags authdemo
})

app.Function("add-item", func(w http.ResponseWriter, r *http.Request) error {
	return app.Write(r.Context(), func(tx *amer.Tx) error {
		_, err := tx.Create("items", amer.Record{"title": r.FormValue("title")})
		return err
	})
})

err := app.Run(ctx)
```

`amer.OptionsFromEnv()` reads the options from the variables of the ready binary, the sign-in and the archives
included, with `data` where the program is started as data directory; the program then sets what it embeds.

A component carries its tables as numbered SQL files embedded in the program, `0001_items.sql`, applied at the start. Its
tables take its name for prefix, and declare the columns Amer fills in:

```sql
CREATE TABLE shop_items (
  _rowid     INTEGER PRIMARY KEY,
  id         TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  _version   INTEGER NOT NULL,
  title      TEXT NOT NULL
);
```

The function answers `POST /api/rpc/add-item`. `app.FunctionAt("order", "GET /orders/{id}", fn)` gives one an address of
its own instead, its parameters read with `r.PathValue("id")`. Import a published version, `go get github.com/amauryval/amer@vX.Y.Z`:
it holds the built admin, which an ordinary commit does not (ADR-0018).

After declaring a function, `app.DescribeFunction("add-item", "Creates an item for the signed-in user.")`
adds a description to the administration. In a job callback, `run.Summarize("12 items exported.")`
adds a result to the run history. The latest summary is kept when the job ends.

While the repository is private, tell Go to ask GitHub itself, `GOPRIVATE=github.com/amauryval/*`, and git needs a right to read it: your
usual credentials, or in a CI a token with read access to this repository.

`app.Channel(amer.Channel{Name: "news", Public: true})`, before the start, declares a channel the clients of `/ws` may
follow: `Public`, or else the `Roles` listed, the administrator always. `app.Send("news", data)` then sends them `data`
as JSON; nothing is kept.

[example/](example/) is such a project, serving each user their own records: `cd example && AUTH_DEMO=true go run -tags authdemo .`

A project can serve an upload through its own share route with
`app.ServeSharedFile(w, r, id)`. Resolve the file ID permitted by the share before
calling it on each request. The method serves ranges and image sizes and can serve
TileJSON and tiles from routes with the `column`, `z`, `x` and `y` path parameters.
Files flagged private remain inaccessible through this method. The response is never
stored in an HTTP cache.

A project serves its front with `Options.Front`, any `fs.FS`, and may give the head of its pages, for search engines and
link previews. `amer.ErrNotFound` answers 404 with the front:

```go
app.Page("/notes/{id}", func(r *http.Request) (amer.Page, error) {
	return amer.Page{Title: "Note " + r.PathValue("id"), Description: "…", Image: "/cover.png"}, nil
})
```

Use `app.PrivatePage(path, head)` for a front page reached through an application
share link. It renders the same HTML as `app.Page` and sends
`Cache-Control: private, no-store` and `X-Robots-Tag: noindex, nofollow, noarchive`.
Validate the link in the callback and return `amer.ErrNotFound` if it is missing,
expired or revoked.

`app.Analyze` asks DuckDB a question over records chosen by a question to SQLite (`amer.Records`), data files kept by
the instance (`amer.DataFile`) or several of both, and gives its rows. The question reaches nothing else, writes
nothing and reads the records without the rights of a caller: the function decides what it answers.
Never build the question from a text a visitor sent, nor take a projection from one: pass values in `Args`, and choose
projections in your code.

```go
err := app.Analyze(r.Context(), amer.Analysis{
	Sources: map[string]amer.Source{
		"items": amer.Records("SELECT id, a FROM items WHERE a = ?", "x"),
		"b":     amer.DataFile(fileID),
	},
	Query: "SELECT items.a, CAST(sum(b.n) AS BIGINT) FROM items JOIN b USING (id) GROUP BY items.a",
}, func(rows *sql.Rows) error {
	for rows.Next() {
		var a string
		var total int64
		if err := rows.Scan(&a, &total); err != nil {
			return err
		}
	}
	return rows.Err()
})
```

`amer.CallerOf(r)` tells who calls: a visitor or a user, with their identifier at the provider, their roles and whether
they are the administrator. Ask before answering, and return its error as is. A hook reads who writes in
`change.Author`, nil for a write made outside any request.

## Archives

Every night, Amer makes an archive of the database and of the files in `archives/`, in the data directory. Its hour, in
the server's time (03:00 by default), and the days from one to the next, 1 to 30, are settings of the administration, where an archive is also asked, downloaded,
pinned, removed or restored. One is made too before a restore, and before the files of a component change the database.

With a storage set, the archives are also copied there, encrypted:

| Environment                                    | Holds                                                    |
| ---------------------------------------------- | -------------------------------------------------------- |
| `ARCHIVE_S3_ENDPOINT`                          | the S3 storage's address; none is used without it        |
| `ARCHIVE_S3_BUCKET`                            | the bucket                                               |
| `ARCHIVE_S3_REGION`                            | `us-east-1` by default                                   |
| `ARCHIVE_S3_PREFIX`                            | before the names, empty by default                       |
| `ARCHIVE_S3_ACCESS_KEY`, `ARCHIVE_S3_SECRET_KEY` | the storage's keys                                     |
| `ARCHIVE_KEY`                                  | what encrypts the copies, 32 characters at least; required with a storage |

**Keep a copy of `ARCHIVE_KEY` away from the server.** Without it, the copies of the storage cannot be read, and a lost
server takes its key with it.

```sh
amer archives -workdir /srv/app                  # lists those of the disk and of the storage
amer restore -workdir /srv/app <name or file>    # replaces the data, the instance being stopped
```

`restore` takes a name of the list or the path of a downloaded file, encrypted or not. What is in place is archived
first. Both read the `ARCHIVE_` variables.

An archive, as a file sent, is refused when it would leave less than 1 GiB free on the disk of the data directory.

## Going online

The program behind [Caddy](https://caddyserver.com/), which obtains the certificate, on the same machine. Amer listens on
`127.0.0.1` by default: only Caddy reaches it.

```
# Caddyfile
app.example.com
reverse_proxy 127.0.0.1:3000
```

- The environment of the program holds the [sign-in](#sign-in) and the [archives](#archives), with
  `AUTH_REDIRECT_URL=https://app.example.com`, and `TRUSTED_PROXY=127.0.0.1`: without it, every visitor shares one limit of
  requests, and the log says so once.
- At the sign-in provider, declare the callback `https://app.example.com/api/auth/callback` and the logout
  `https://app.example.com/api/auth/signed-out`.
- The hour of the archive follows the time zone of the server; `TZ` sets another.
- **Upgrading**: replace the program, then start it again.
- **Restoring on a blank machine**: put back the program, the `Caddyfile` and the environment, its `ARCHIVE_` variables included,
  then `amer archives` gives the names kept on the storage and `amer restore <name>` puts one back, before the start.

## Continuous integration

- [tests.yml](.github/workflows/tests.yml) runs the lint, the audit and the tests on every push of a
  branch.
- [publish_module.yml](.github/workflows/publish_module.yml), on demand and given a version, tags `vX.Y.Z` the
  Go package with its built admin. Such a tag never changes once published.

## Documentation

- [spec/](spec/) — the specifications; [spec/README.md](spec/README.md) indexes them.
- [docs/architecture.md](docs/architecture.md) — the architecture map.
