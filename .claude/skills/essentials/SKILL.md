---
name: essentials
description:
    The essential rules of this repository — simple, SOLID, DRY — that every line of code obeys, Go or
    admin interface, before any other convention. Use before writing, changing or reviewing any code,
    core or module, and as the first grid of every audit.
---

## When to Use This Skill

- Before any implementation, engine or admin interface
- Reviewing code, yours or a subagent's
- Auditing: these rules are a grid of their own, beside each spec's §0

# Essentials Skill

Three rules come before every other convention. When another skill, a spec passage or a habit of the
code contradicts them, they win and the contradiction is a finding. They have no exception.

They serve the rules of `CLAUDE.md`: the core is generic and knows neither an application nor a module;
a module (`modules/<name>`) is complete on its own and never imports another. DRY never crosses that
line sideways: a mechanism two modules share is made generic and moved down into the core.

## 1. Simple

The simplest code that does the job, read once and understood.

- **One function, one job.** A function that loads, decides and writes is three functions. Over ~50
  lines, or nested more than three levels deep, it is split.
- **One file, one subject.** Under ~300 lines, whatever the language, with a 15% margin: a file is over
  the limit past 345 lines, never before. A file that grows past it is split along its subjects, not
  extended.
- **No speculative generality.** No option, parameter, interface or layer for a case that does not
  exist yet. An interface has a second implementation or a test double that needs it.
- **No cleverness.** A plain loop beats a chain of helpers; an early return beats a nested `if`; a
  name that says what a value is beats a comment.
- **Names tell the truth.** A flag meaning "a save is pending" is named `saving`, not `canEdit`. The
  same notion carries the same name everywhere.

## 2. SOLID

- **S — single responsibility.** A type or a script module changes for one reason. A store
  that also maps HTTP errors is two things.
- **O — open/closed.** A new field type, predicate, channel or module is added by a new value of an
  existing contract, not by a new `switch`
  case spread over several files.
- **L — Liskov.** Every implementation of an interface honours the whole contract: same errors for
  the same failures, same events, same side effects.
- **I — interface segregation.** An interface is declared by its consumer and holds only what that
  consumer calls (the composition root narrows the concrete types).
- **D — dependency inversion.** The packages depend on abstractions; concretions are wired in
  one composition root, the root package. Nothing reaches for a global.

## 3. DRY

Every piece of knowledge — a rule, an algorithm, a SQL statement, a lifecycle, a mapping, a piece of
UI behaviour — lives in exactly one place.

- **The second copy is the trigger.** When code is about to be written a second time, it is factored
  instead: in the module when it is the module's knowledge, in the core when it is a mechanism.
- **Factor knowledge, not shape.** Five lines with the same shape and different knowledge (decode,
  call, encode, in a handler) are not duplication: sibling handlers look alike. Two copies of the same SQL, the same status machine, the same error
  mapping, are.
- **One spelling per notion.** One constant per string the code compares against; one enum per
  status; one helper per operation (parse a limit, report a failure).
- **The factored piece is simple.** A shared helper takes what varies as plain parameters (a table
  name, a label), never a flag that switches between the old copies' behaviours. When the
  copies disagree, the disagreement is a bug to settle first, not a parameter to preserve.

## Checks

Run on every change and every audit; read each hit, do not count them.

```sh
# Go: duplication, complexity and length, in a scratch config (the repo's lint config is untouched)
cat > "$SCRATCH/golangci.yml" <<'EOF'
version: "2"
linters:
  default: none
  enable: [dupl, gocognit, funlen, nestif, goconst]
  settings:
    dupl: {threshold: 80}
    gocognit: {min-complexity: 20}
    funlen: {lines: 70, statements: 45}
  exclusions:
    rules:
      - {path: _test\.go, linters: [dupl, gocognit, funlen, goconst]}
EOF
golangci-lint run -c "$SCRATCH/golangci.yml" ./...

# Files over the limit (~300 lines and its 15% margin), Go and admin interface
git ls-files -co --exclude-standard '*.go' '*.ts' '*.vue' | grep -vE '_test\.go$|__tests__|\.gen\.ts$' \
  | xargs wc -l | awk '$1 > 345 && $2 != "total"'
```

`dupl` misses copies whose identifiers were renamed: compare the homologous files by hand.

A hit that survives reading is fixed in the change, or recorded with the `audit` skill: a violation
of these rules is a `todo`.
