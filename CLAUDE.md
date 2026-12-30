# CLAUDE.md

## Purpose

Amer: a generic backend in the spirit of PocketBase, with its own code. One Go binary, SQLite, and an
administration where one creates tables and rules and chooses what is served; the API follows. It
provides no application: each project brings its front and runs its own instance (ADR-0012). It is used
as a ready binary, or imported as a Go package by a project that adds business components in Go
(ADR-0014). It must
become able to replace MyPortfolio's backend, later (`spec/portfolio.md`).

It is standalone (ADR-0011): no library of `MyAppLibs`. Built and run via `mise`.

**Where the work stands: `spec/ROADMAP.md`**, its table of steps and its journal.

## Repo map

- the root — the Go package `amer`, what a project imports; `cmd/amer` — the ready binary over it
- `internal/` — the core: `schema` (types, constraints, rules, the SQL of a change), `store`
  (schema, writer, reads), `api` (routes, errors, guards), `version`.
  The target split is `spec/engine.md` §2
- `tests` — the tests of a whole instance, seen from outside as a project sees it; those of a package are beside it
- `web` — the admin, Vue 3: `src/` and `embed.go`; what is built into `web/dist` is not tracked (ADR-0018)
- `docs` — `architecture.md`, `swagger.json` and the generated `packages.md` (the `app-docs` skill)
- `spec` — the authority on behaviour, indexed by `spec/README.md` (the `specs` skill). Implement what
  the specs say
- `data` — the dev data directory (not tracked)

## Rules

- **Generic or not at all.** The engine names no table, field, role or label of an application, not in
  code, a comment or a test fixture beyond a neutral name (`items`, `a`, `b`). A need only one kind of
  application has is a module or the project's own code. One exception, `internal/demo`: the set of the
  demonstration (`spec/engine.md` §10).
- **The core knows no module.** A module (`modules/<name>`) uses the core through the root package, never
  another module; the core runs without any.
- **The public package is small** (ADR-0014). What a project may import is the root package `amer` and
  the modules; everything else is `internal/`. A name exported there is a promise: it is added on a
  real need, never by convenience.
- **Standalone.** Nothing of `MyAppLibs` is imported by new code; `goauth`, the sign-in, is the owner's only library
  imported (ADR-0019). `../MyAppLibs/go-pkg` may be read for
  reference, never copied wholesale nor changed from here. An outside library is added only for a
  specialised job, and the user agrees first.
- **MyPortfolio is read only.** Neither it nor any other repository of the owner is changed from here.
- **The admin is Vue 3, TypeScript, Tailwind and DaisyUI** (ADR-0013), in `web/`. An existing component of
  `../MyAppLibs/web-platform` is reused before a new one is written: taken in and adapted, never
  imported, only when a screen uses it.
- **Every screen is responsive**: made and checked at the width of a phone (360 px), a tablet and a computer, by finger
  and by mouse (`spec/admin.md` §A0).
- The skills by layer: `essentials` for every implementation; `go-implementation`/`go-testing`,
  `vue3-implementation` for `web/`,
  `specs`, `app-docs` (with every change of a route, package, module or table), `build-version`,
  `audit`, `dependencies`.
- The dev servers are `go run` and `mise run dev*`; the release build is `mise run build-app`.

## Workflow

### A step of the roadmap

**One step, one branch, opened by its questions. Every step has a back and a front**: its questions,
its build and its exit criterion cover both. In order:

1. The branch, from `main`: `feat/step-<n>-<topic>`. A step starts once the branch of the previous one
   is merged.
2. **Challenge.** The session reads the step in `spec/ROADMAP.md`, the spec sections naming it, the code
   in place and the needs of `spec/portfolio.md` for this step.
3. **Questions.** It puts to the user, in French, every question the step needs: those of the roadmap,
   and those the reading raised. Each has what is at stake and a proposal. Nothing is taken as answered
   by silence, and no code is written before the answers.
4. **Decision.** The answers go to the journal of `spec/ROADMAP.md`, an ADR when hard to undo, and the
   specs are corrected: the first commit of the branch.
5. **Build**, one commit per intent, each as below. A question met on the way is asked, not guessed.
   A finding met on the way is settled before the next commit's work starts.
   Each part of the step ends with an **audit** of what it added (`audit` skill: the code against its
   spec, security, failures and concurrency, `essentials`, tests, dependencies, performance), and
   every finding is fixed before the next part starts: no debt is carried over. The user is given the
   result in a few lines.
6. **Review.** The whole step is audited the same way, its exit criterion is tested and its result
   shown; the roadmap's table and what follows are revised with the user; then the branch is pushed,
   and merged by the user or at their request.

**No finding is left open before going on**, at each stage above, and before a merge or the next step:
`spec/findings.md` has no row under Blockers, Todo and Improvements. Each is fixed, or dropped or turned
into a limitation by the user's decision, never by the session's. What blocks a fix is told to the user,
and the work stops there.

### A change

Every change, in this order: the session (`opus`) sorts it (`essentials`) and writes or validates its
spec (`specs`); `go-developer` or `vue3-developer`
(`sonnet`) writes the production code; the session reviews it; `test-writer` (`haiku`) writes every test; the session runs
`mise run lint` and `mise run test-all` once. **Done** means both pass, their output shown.

- **Before a feature.** The session tells the user in five lines what they will see, where, what it
  replaces, what it makes heavier and what it leaves out. No spec, agent or code before their yes.
  Within a step, the answers to its questions are that yes, for what they cover.
- **One feature at a time.** A feature is tried by the user in the browser and its branch merged
  before the next one starts. Asked for another while one waits, the session says which one waits,
  then follows their answer.
- **Small fix.** A fix of about twenty lines of production code or fewer, in one module, changing no
  spec, contract, route, table or wire type: the session writes it itself, with no spec step and no
  developer agent. Its tests still go to `test-writer`, then lint and test-all.
- **Briefs.** A developer gets the need, the packages or areas, the spec passages pasted, and the
  files, symbols and signatures wanted, which the spec leaves to the code (ADR-0010). Its report is
  `test-writer`'s brief, which gives (1) the changed production files and their symbols; (2) each
  behaviour to cover, the spec text pasted with the expected values; (3) the test files to adapt or
  remove and one sibling test to imitate; (4) what stays untested. A behaviour the test-writer finds
  the code not to honour is fixed in the code, never by bending the test.
  A brief to `test-writer` covers one package or one screen, about three test files; more is split
  into several runs, each a new agent. It never asks for a whole suite, which the session runs once.
- **Context.** The session reads a spec or a large file by ranges (`grep -n`, then `sed -n`), never
  re-reads what an agent reported.

## Commands

- `mise run test-all` — all tests (`test-go`, `test-front`)
- `mise run lint` — lint Go, the front and the specs' limits (`check-specs`)
- `mise run bench` — measure the storage; a change of the write path compares before and after
- `mise run audit-deps` — fail on a known vulnerability in what ships
- `mise run generate-architecture` — `docs/packages.md` (`test-go` fails when stale)
- `mise run generate-api-doc` — `docs/swagger.json` from the `swag` comments (`test-go` fails when
  stale)
- `mise run build-app` — the executable, admin included

## Generic workflow

The generic workflow in `.claude/CLAUDE.md` applies, adapted as follows. On any conflict, this file
wins.

- Step 3 is the Workflow above, run once per commit. Validate with `mise run lint` then
  `mise run test-all` only.
- A "Small fix" is the approved simplified workflow: no user approval, no roadmap and no council
  unless the user asks; steps 3 and 4 still apply.
- ADRs go in `spec/adr/`, one record each, for a choice hard to undo alone (`specs` skill, Decision
  records).
- The commit plan of a branch is `.claude/roadmap.md` (git-ignored, the `roadmap` skill), written when
  the user asks for one; `spec/ROADMAP.md` is the order of the steps. The first never duplicates the
  second.
- Council members are fresh `general-purpose` subagents, never the developer or `test-writer`
  agents. They may run on the session's model (`opus`), even on what the session wrote; only the
  models of the developer and `test-writer` agents are excluded. The Design lens reads
  `.claude/skills/essentials/SKILL.md` and the skill of each layer it judges (`go-implementation`,
  `go-testing`, `vue3-implementation`); a generic opinion that conflicts with them is not a finding.
  Findings of a council are recorded through the `audit` skill, then settled before going on
  (Workflow).
