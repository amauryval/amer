# Project — Specification

The target state of everything around the code: identity, layout, toolchain, image, CI,
documentation. What the application does is `engine.md` and the specs beside it. Read-only during an
audit.

## §0 Rules

1. The documentation describes the code as it is. It carries no history and no abandoned choice,
   except the decision records of `spec/adr/`, which keep why a choice was made.
2. A command written in the documentation runs as written.
3. One source per convention: a rule lives in one file and is referenced from the others.
4. Every operator or contributor task is a `mise` task, named after what it does.
5. The repository builds from public dependencies alone (ADR-0011).

## §1 Identity

Amer: a generic backend served by a single Go binary, which stores the tables one creates in its
administration and serves what one chooses of them. It provides no application (ADR-0012).

| Item      | Amer                                |
| --------- | ----------------------------------- |
| Go module | `github.com/amauryval/amer`         |
| Package   | the root, `amer` (ADR-0014)         |
| Binary    | `cmd/amer`                          |
| Image     | `ghcr.io/my-ava-portfolio/amer`     |
| Data      | the work directory, one per project |

## §2 Repository layout

| Path        | Holds                                                                                         |
| ----------- | --------------------------------------------------------------------------------------------- |
| the root    | the Go package `amer`, what a project imports                                                 |
| `cmd/`      | the ready binary                                                                              |
| `internal/` | the core, one package per subject (`engine.md` §2)                                            |
| `modules/`  | the optional modules, from step 6                                                             |
| `web/`      | the administration interface, and `embed.go`, which embeds what is built from it              |
| `data/`     | the development data directory — not tracked                                                  |
| `bin/`      | the output of `build-app` — not tracked                                                       |
| `docs/`     | the architecture map, the package views and their tests                                       |
| `spec/`     | the specifications, indexed by `spec/README.md`                                               |
| `scripts/`  | `ldflags.sh`, the single source of the build identity; `check-specs.sh`, the limits of a spec |
| `.claude/`  | the skills, agents and hook driving assisted work                                             |

## §3 Toolchain

`mise.toml` pins the tools and holds the tasks. `lint` runs `check-specs`, then `golangci-lint`;
`build-prod` adds `audit-deps`, the tests and the build. `check-specs` refuses a spec over 700 lines or
holding a block of code (ADR-0010).

- Dependencies follow ADR-0005: `go` in `mise.toml` and the `golang:` image of the `Dockerfile` name
  the same patch release.
- The front (ADR-0013) has its part of `lint`, `test-all`, `format` and `audit-deps`; `build-app` builds it
  before the binary. What is built is not committed (ADR-0018): a binary built without it logs a warning,
  serves the API and answers 404 at `/_/`.

## §4 Access

The administration is closed on every host: it opens with a link made on the server's machine (ADR-0019,
`engine.md` §5.4). What an instance serves to visitors is what its rules open. Behind a proxy that ends TLS, the
session's cookie is not marked `Secure`: step 4, which puts the first application online, settles what is
believed of a proxy.

## §5 Image and deployment

The `Dockerfile` builds the admin, then the binary, and runs it as uid 10001 over `/data`, on port 3000 and
`HOST=0.0.0.0`, its migrations in `/data/migrations`. Secrets are passed as environment variables, never as
flags. The commands `serve`, `migrate`, `admin-link` and `gen` take, each what concerns it:

| Flag          | Environment      | Default                                                                  |
| ------------- | ---------------- | ------------------------------------------------------------------------ |
| `-workdir`    | `WORK_DIR`       | `data` beside the executable                                             |
| `-migrations` | `MIGRATIONS_DIR` | `migrations` in the current directory                                    |
| `-host`       | `HOST`           | `127.0.0.1` (`serve`; `admin-link` writes it in the link)                |
| `-port`       | `PORT`           | `3000` (the same)                                                        |
| `-out`        |                  | the standard output (`gen` only)                                         |

`LOG_LEVEL` sets the log's level. An absent directory of migrations is a project without any yet: the first
change made in the admin creates it, and one named by hand is a warning in the log.

## §6 Continuous integration

`tests.yml` runs `lint`, `audit-deps` then `test-all` on the push of a branch, never of a tag, and on
demand. `docker_image_registry.yml` builds and pushes the image of any tag (ADR-0008), with `CR_PAT`.

`publish_module.yml`, on demand and given a version, publishes the Go package: it builds the admin, commits it apart
from any branch over the chosen commit, and tags that commit `vX.Y.Z`, the form Go asks for (ADR-0018). A tag of that
form builds no image.

## §7 Documentation

- `README.md` — the requirements, the main `mise` tasks, running the executable, Docker, CI.
- `docs/architecture.md` — the architecture map (ADR-0007), in French; `docs/swagger.json` — the API
  description of the fixed routes (ADR-0006), that of the tables being served by the instance (ADR-0022);
  `docs/packages.md` — the packages and their imports, generated and never served.
- `CLAUDE.md` — the rules and the map of the repository; `.claude/CLAUDE.md` the generic workflow;
  `.claude/skills` the conventions; `.claude/agents` the developer and test agents;
  `.claude/hooks/block-dangerous-bash.sh` the boundary of the Git and server commands.
