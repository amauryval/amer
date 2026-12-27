# Findings

The gaps the audits found between the specs and the code, one row per finding, grouped by kind. The
`audit` skill gives how a finding is classified, written and removed.

Scope is where the fix lands: `engine`, `admin`, a module's name, or `project` for everything around
the code. Identifiers are stable:
`BLK-n`, `LIM-n`, `TODO-n`, `IMP-n`, with a `P` for a project finding (`TODO-P1`).

## Blockers

What breaks correct use — fixed before any new feature.

_None identified to date._

## Limitations

What is deliberately not done — scope decisions, not defects.

_None identified to date._

## Todo

Identified debt: gaps between the specs and the code.

| Id      | Scope   | Finding | Effect | Reference |
| ------- | ------- | ------- | ------ | --------- |
| TODO-P1 | project | The code is still the skeleton built on `go-pkg`: `cmd/amer`, `cmd/amer-api`, `cmd/internal/boot`, `cmd/internal/modules`, `internal/amer`, `docs/docs.go`, `docs/packages_test.go`. Step 1 replaces it, and with it what only served that library: `GOPRIVATE` and the `go-pkg` paths of `mise.toml`, `scripts/ldflags.sh` and the `Dockerfile`, the `github_token` secret, `PLATFORM_TOKEN` in both workflows, the sign-in variables of the environment examples, and the passages of `README.md`, `docs/architecture.md` and the `app-docs` and `build-version` skills that describe it. | Amer cannot be built without the private repository, against ADR-0011. | `ROADMAP.md`, step 1 |
| TODO-1  | engine  | The SQLite embedded is 3.51.2 (`modernc.org/sqlite` v1.44.3, through `go-pkg`). Step 1 takes a driver embedding 3.51.3 or later, at least 14 days old (ADR-0005). | Possible corruption in WAL mode. | `engine.md` §3 |

## Improvements

Uncommitted leads, to be decided before being planned.

_None identified to date._
