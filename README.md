# Amer

A generic backend in the spirit of PocketBase, with its own code: one Go binary, SQLite, and an
administration where one creates tables and rules and chooses what the API serves. It is meant to be
used as a ready binary or imported as a Go package. Amer provides no application; each project brings
its own front.

**Not usable yet.** The specifications are in [spec/](spec/), the order of the work in
[spec/ROADMAP.md](spec/ROADMAP.md). The code is still a skeleton built on the private library
`github.com/MyAppLibs/go-pkg`, which step 1 replaces: what follows describes that skeleton.

## Requirements

- [mise](https://mise.jdx.dev/), which installs the toolchain listed in [mise.toml](mise.toml).
- Read access to the private `MyAppLibs/go-pkg` repository, through git's credentials.

Entering the directory runs `mise install` and `mise run setup` (pre-commit hooks).

## Development

| Command                    | Does                                               |
| -------------------------- | -------------------------------------------------- |
| `mise run dev-server`      | The API, on `./data`                               |
| `mise run dev-server-demo` | The API with the simulated sign-in, on `./data`    |
| `mise run dev-app`         | The full app, on `./data`                          |
| `mise run test-all`        | Every test                                         |
| `mise run lint`            | Go linter and specs' limits                        |
| `mise run format`          | Format Go code                                     |
| `mise run build-app`       | Build `bin/amer`                                   |
| `mise run db-shell [mod]`  | Open `./data/amer.db` read-only in `sqlite3`       |

`mise tasks` lists the others.

## Running

`bin/amer` is self-contained. It keeps its data in a `data/` directory beside it, created at the
first start: `amer.db` and `backups/`.

```sh
./bin/amer                     # data in bin/data/, served on http://127.0.0.1:3000
./bin/amer -workdir /srv/amer  # data in /srv/amer/
```

The main options:

| Flag          | Environment  | Default                       |
| ------------- | ------------ | ----------------------------- |
| `-host`       | `HOST`       | `127.0.0.1`                   |
| `-port`       | `PORT`       | `3000`                        |
| `-workdir`    | `WORK_DIR`   | `data/` beside the executable |
| `-open-admin` | `OPEN_ADMIN` | `false`                       |

`./bin/amer -h` lists every option (CORS, rate limit, backups, sign-in), and
[.env.example](.env.example) their environment variables; mise loads `.env` and `.env.local` for its
tasks.

## Sign-in

Without sign-in every route is open to whoever reaches the port. The binary then starts on a
loopback host only (the default); on any other it stops with an error, unless `-open-admin` accepts
an administration open to anyone. Sign-in goes through [goauth](https://github.com/amauryval/goauth)
and an OIDC provider, configured by the `AUTH_*` variables of [.env.example](.env.example); the
application is then read and changed by an administrator alone.

`mise run dev-server-demo` runs a simulated sign-in for local development; it is compiled only under
the `authdemo` tag, never in the image.

## Docker

```sh
GITHUB_TOKEN=<token> docker build --secret id=github_token,env=GITHUB_TOKEN -t amer .
docker run -d -p 127.0.0.1:3000:3000 -v amer-data:/data -e OPEN_ADMIN=true amer
```

The image listens on every interface of its container and refuses to start without sign-in.
`OPEN_ADMIN=true` lifts that to try it on one's own machine, hence `127.0.0.1` in front of it. To
serve others, drop `OPEN_ADMIN` and set the `AUTH_*` variables.

The build reads the platform's private repository with the secret `github_token`, a GitHub token
allowed to read it, never written to a layer. The container runs as uid 10001 and keeps its data
in `/data`. It is deployed behind Caddy: the [Caddyfile](Caddyfile) carries TLS and the
browsing-context headers.

## Continuous integration

- [tests.yml](.github/workflows/tests.yml) runs the lint, the audit and the tests on every push of a
  branch. It needs the `PLATFORM_TOKEN` secret.
- [docker_image_registry.yml](.github/workflows/docker_image_registry.yml), on any tag, builds and
  pushes the image to `ghcr.io/my-ava-portfolio/amer`, tagged by the git tag. It needs the
  `PLATFORM_TOKEN` and `CR_PAT` secrets.

## Documentation

- [spec/](spec/) — the specifications; [spec/README.md](spec/README.md) indexes them.
- [docs/architecture.md](docs/architecture.md) — the architecture map.
