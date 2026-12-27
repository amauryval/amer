# Amer

A generic backend in the spirit of PocketBase, with its own code: one Go binary, SQLite, and an
administration where one creates tables and rules and chooses what the API serves. It is meant to be
used as a ready binary or imported as a Go package. Amer provides no application; each project brings
its own front.

**Early days.** Today Amer stores: it applies a project's migrations, writes and reads records from Go, and
its admin shows the state of the instance. Tables, rules and the REST API come next, in the order of
[spec/ROADMAP.md](spec/ROADMAP.md); the specifications are in [spec/](spec/).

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
```

| Flag          | Environment      | Default                                 |
| ------------- | ---------------- | --------------------------------------- |
| `-workdir`    | `WORK_DIR`       | `data/` beside the executable           |
| `-migrations` | `MIGRATIONS_DIR` | `migrations/` in the current directory, where the changes of the tables are written |
| `-host`       | `HOST`           | `127.0.0.1`                             |
| `-port`       | `PORT`           | `3000`                                  |
| `-open-admin` | `OPEN_ADMIN`     | `false`                                 |

`LOG_LEVEL` is `debug`, `info`, `warn` or `error`. mise loads `.env` and `.env.local` for its tasks.

There is no sign-in yet: the instance starts on a loopback host only, and answers only to a loopback
name. `-open-admin` lifts both, and leaves the administration open to whoever reaches the port.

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
app := amer.New(amer.Options{WorkDir: "data", Migrations: os.DirFS("migrations"), Port: 3000})

app.Function("add-item", func(w http.ResponseWriter, r *http.Request) error {
	return app.Write(r.Context(), func(tx *amer.Tx) error {
		_, err := tx.Create("items", amer.Record{"title": r.FormValue("title")})
		return err
	})
})

err := app.Run(ctx)
```

The function answers `POST /api/rpc/add-item`. A project importing the package has the API without the
admin for now (ADR-0018).

## Docker

```sh
docker build -t amer .
docker run -d -p 127.0.0.1:3000:3000 -v amer-data:/data -e OPEN_ADMIN=true amer
```

The image listens on every interface of its container, so it refuses to start without `OPEN_ADMIN=true`
until sign-in exists: keep `127.0.0.1` in front of the published port. The container runs as uid 10001 and
keeps its data in `/data`; mount the migrations and name them with `MIGRATIONS_DIR`. TLS
and the proxy in front belong to each deployment, not to this repository.

## Continuous integration

- [tests.yml](.github/workflows/tests.yml) runs the lint, the audit and the tests on every push of a
  branch.
- [docker_image_registry.yml](.github/workflows/docker_image_registry.yml), on any tag, builds and
  pushes the image to `ghcr.io/my-ava-portfolio/amer`, tagged by the git tag. It needs the `CR_PAT`
  secret.

## Documentation

- [spec/](spec/) — the specifications; [spec/README.md](spec/README.md) indexes them.
- [docs/architecture.md](docs/architecture.md) — the architecture map.
