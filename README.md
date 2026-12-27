# Amer

A generic backend in the spirit of PocketBase, with its own code: one Go binary, SQLite, and an
administration where one creates tables and rules and chooses what the API serves. It is meant to be
used as a ready binary or imported as a Go package. Amer provides no application; each project brings
its own front.

**Early days.** Today one creates the tables in the admin, chooses what is served and to whom, and edits the records;
the REST API, its OpenAPI description and a TypeScript client follow. Only the administrator signs in: accounts for the
users of a project come next, in the order of [spec/ROADMAP.md](spec/ROADMAP.md); the specifications are in
[spec/](spec/).

## Requirements

[mise](https://mise.jdx.dev/), which installs the toolchain listed in [mise.toml](mise.toml). Entering the
directory runs `mise install` and `mise run setup` (the front's dependencies, the pre-commit hooks).

## Development

| Command                | Does                                                              |
| ---------------------- | ----------------------------------------------------------------- |
| `mise run dev`         | The instance on `./data` and the admin's dev server, together     |
| `mise run dev-server`  | The instance alone, port 3000                                     |
| `mise run dev-front`   | The admin's dev server alone, on `http://localhost:5173/_/`       |
| `mise run test-all`    | Every test                                                        |
| `mise run lint`        | The linters of Go and the front, and the specs' limits            |
| `mise run format`      | Format Go and the front                                           |
| `mise run bench`       | Measure the storage                                               |
| `mise run build-app`   | Build `bin/amer`, admin included                                  |
| `mise run db-shell`    | Open `./data/amer.db` read-only in `sqlite3`                      |

`mise tasks` lists the others.

## Running

```sh
./bin/amer serve                                        # data in bin/data/, http://127.0.0.1:3000/_/
./bin/amer serve -workdir /srv/app -migrations ./migrations
./bin/amer migrate -workdir /srv/app -migrations ./migrations
./bin/amer gen -migrations ./migrations -out client.ts   # the TypeScript client of the tables
```

| Flag          | Environment      | Default                                 |
| ------------- | ---------------- | --------------------------------------- |
| `-workdir`    | `WORK_DIR`       | `data/` beside the executable           |
| `-migrations` | `MIGRATIONS_DIR` | `migrations/` in the current directory, where the changes of the tables are written |
| `-host`       | `HOST`           | `127.0.0.1`                             |
| `-port`       | `PORT`           | `3000`                                  |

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
`<origin>/api/auth/callback` and the logout `<origin>/_/`. The provider must offer token introspection.

**In development**, the sign-in is simulated: signing in, without a password, makes one the administrator. It
takes a binary built with `-tags authdemo`, `AUTH_DEMO=true` (or `-auth-demo`), no provider setting and a
loopback host. The task `dev` turns it on. Neither the release build nor the image has the tag.

## A migration

A numbered SQL file, `0001_items.sql`, applied once at the start. A table declares five columns that Amer
fills in:

```sql
CREATE TABLE items (
  _rowid     INTEGER PRIMARY KEY,
  id         TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  _version   INTEGER NOT NULL,
  title      TEXT NOT NULL
);
```

## As a Go package

A project imports `github.com/amauryval/amer` to add functions, hooks around the writes, and components
bringing their own tables:

```go
app := amer.New(amer.Options{WorkDir: "data", Migrations: os.DirFS("migrations"), Port: 3000,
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

The function answers `POST /api/rpc/add-item`. Import a published version, `go get github.com/amauryval/amer@vX.Y.Z`:
it holds the built admin, which an ordinary commit does not (ADR-0018).

## Docker

```sh
docker build -t amer .
docker run -d -p 3000:3000 -v amer-data:/data --env-file amer.env amer
```

`amer.env` holds the settings of the [sign-in](#sign-in), without which the container does not start. The
container runs as uid 10001 and keeps its data in `/data`; mount the migrations and name them with
`MIGRATIONS_DIR`. TLS and the proxy in front belong to each deployment, not to this repository.

## Continuous integration

- [tests.yml](.github/workflows/tests.yml) runs the lint, the audit and the tests on every push of a
  branch.
- [docker_image_registry.yml](.github/workflows/docker_image_registry.yml), on any tag, builds and
  pushes the image to `ghcr.io/my-ava-portfolio/amer`, tagged by the git tag. It needs the `CR_PAT`
  secret.
- [publish_module.yml](.github/workflows/publish_module.yml), on demand and given a version, tags `vX.Y.Z` the
  Go package with its built admin. Such a tag builds no image, and never changes once published.

## Documentation

- [spec/](spec/) — the specifications; [spec/README.md](spec/README.md) indexes them.
- [docs/architecture.md](docs/architecture.md) — the architecture map.
