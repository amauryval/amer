# Project subagents

Each `.md` file here defines a subagent, selectable by the `Agent` tool's `subagent_type`. When and
in which order they run is in `CLAUDE.md`, and only there.

| Agent            | Model    | Writes |
| --- | --- | --- |
| `go-developer`   | `sonnet` | production Go: the root package, `internal/`, `modules/`, `cmd/` |
| `vue3-developer` | `sonnet` | the administration: the production code of `web/` |
| `test-writer`    | `haiku`  | every test, Go and front, from its brief alone |

Each agent reads only the skills and files its definition names, and keeps its context small (reads
by ranges, quiet checks, no re-read after an edit).
