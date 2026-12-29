---
name: specs
description:
    How the specifications under spec/ are laid out and written — the engine and its companion files,
    ROADMAP.md, project.md, findings.md, adr/, the index README.md — and how a spec, a part of a split
    spec or a decision record is written. Use before writing, splitting, moving or reviewing anything
    under spec/, and before recording a decision.
---

## When to Use This Skill

- Writing or changing a specification, closing the questions of a roadmap step
- A spec grows past what one reader holds and has to be split
- A choice is made, or changed, whose reason must be kept

# Specs Skill

The specifications are the authority on behaviour: the code implements what they say. They describe
the target state only. Why a choice was made lives in a decision record, never in a spec.

## Layout

```
spec/
  README.md             the index: every file of spec/ with what it specifies, the table of the ADRs
  ROADMAP.md            the order of the steps, their questions, the journal of decisions
  engine.md             the core, the main file: its §0 rules hold in all the others
  admin.md, sync.md, modules.md
                        the administration, the offline protocol, the optional modules
  pilot.md, portfolio.md
                        what the engine is measured against: the pilot, MyPortfolio's needs
  project.md            everything around the code: identity, layout, toolchain, deployment, CI, docs
  findings.md           the audit findings (the `audit` skill)
  adr/NNNN-<title>.md   one decision each
```

`README.md` lists every file; a file it does not list does not exist for the reader. A module whose
section of `modules.md` grows gets a file of its own.

**Settled or not.** A section names the step of `ROADMAP.md` that settles it. Before that step's
questions are answered it is a starting point and nothing is built from it. Closing them, in one commit:
the section is corrected to what was decided, a proposal that was not kept disappears, the journal gets
its lines, a choice hard to undo its record, and the step's state changes in the table.

## Writing a spec

- **English**, whatever language the conversation is in. The texts the product shows are quoted in
  its own language.
- **What, never how** (ADR-0010). A spec holds what the code does not show: what the user gets, in
  the application's words; the business rules (formulas, thresholds, durations, bounds, what is left
  out, what a failure does); the contracts between two sides (a route, its body, its errors, the
  tables); a trap whose cause does not show. Its files, signatures, props, classes, message and
  storage keys stay in the code, its cases in the tests. A refactor changes no spec.
- **Short enough to be read.** A sentence whose removal would mislead nobody goes. `check-specs`
  refuses a file over 700 lines or holding a block of Go, TypeScript or SQL.
- **The target state only**: no history, no abandoned option, no "previously". A spec that disagrees
  with deliberate, correct code is fixed as a change of its own.
- **§0 Rules** opens the file. Those of `engine.md` hold everywhere: another file's §0 names only what
  it adds.
- **Sections are numbered** `§N`, `§N.M`. A file whose numbers would clash with a sibling's takes a
  prefix (`§S` in `sync.md`, `§A` in `admin.md`). A reference names the file the first time in a
  paragraph: `` `engine.md` §3 ``; a bare
  `§N` names a section of the file it is written in. Never a line number.
- **One source per fact**: a rule, a contract or a table is written once and referenced elsewhere.

## Splitting a spec

A spec near 700 lines first loses what the code already says. One still too long is split along its
sections, never through one:

- the main file keeps §0, the overview and every section that is not moved;
- each part is a sibling file named after its topic (`engine-files.md`), opening with its title and one line naming its main file;
- a part keeps the section numbers it had in the main file, so a number stays unique across the
  parts and a bare `§N` in any of them names that section wherever it lives;
- the main file keeps the heading of each moved top section, followed by `In` and the part's path;
- every reference elsewhere to a moved section names the part;
- `README.md` lists the part.

## Decision records

`adr/NNNN-<title>.md`, `NNNN` the next free number, never reused nor renumbered:

```markdown
# ADR-NNNN — <the decision, as a sentence>

Status: Accepted

## Context

What forced a choice: the constraints, the needs, what was at stake.

## Decision

What was chosen, stated as the rule the code follows.

## Consequences

What follows from it, good and bad, and where the specs carry it.
```

- **A record is for a choice hard to undo, or one a reader would undo by mistake**: a storage, a
  contract, a formula, a dependency, a rule the user set. A look, a label, a default or a threshold
  easily changed is written in the spec, alone.
- One decision per record, a page at most. It holds the reason; the spec holds what to implement.
- A spec may cite a record for its reason (`ADR-0002`); a record never replaces a spec passage.
- A decision that changes gets a new record; the old one's status becomes `Superseded by ADR-NNNN`
  and its text stays as it was. A decision that held only for a while (a migration) is deleted once
  that while is over, with every mention of it. These records are the one place of the repository
  where history is kept.
- `README.md` lists every record with its decision.
