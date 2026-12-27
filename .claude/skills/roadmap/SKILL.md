---
name: roadmap
description:
    Write or update the temporary roadmap file of a coding task, with its planned commits and ADR
    decisions. Use at the roadmap step, or when the user asks for a roadmap or a commit plan.
---

# Roadmap

The roadmap is the single output a Model Council agrees on. It is a temporary Markdown file, at the
path the project defines, which Git ignores. If the project defines none, ask the user.

It is written in the user's language, except the commit messages, which follow the commit message
format (English).

## Format

````markdown
## Roadmap: <task name>

**Goal:** <one sentence describing the expected end result>

**ADRs:**

- <create or update>: <ADR title>, <reason in one sentence>
- or "None"

### Commit 1/N

**Message:**

```text
<type>(<scope>): <subject>
```

**Summary:**

- <what is done, and why>
- <what is done, and why>

**Scope:** <files or modules touched>

### Commit 2/N

...

### Open points

- <unresolved disagreement or question for the user, if any>
````

## Rules

- **One commit, one intent.** Order the commits so that each one builds and passes the tests on its
  own.
- **Message:** follow the commit message format. Add a body only when the motivation is not obvious.
  It may be refined at the commit step if the implementation differs.
- **Summary:** 2 to 4 bullets, in plain terms: what changes and why. Do not narrate the diff.
- **Scope:** only the files or modules the commit touches, so that implementation stays within it.
- **Open points:** only when the council did not converge or a decision belongs to the user.
- **ADRs:** the council decides whether a decision deserves a new ADR or an update, and lists it.
  Follow the repository's ADR conventions (location, numbering, template); if there are none, ask
  the user before creating any. Never rewrite an accepted ADR to change its decision: create a new
  one that supersedes it. Plan each ADR change as its own commit or inside the commit that
  implements the decision.
- **File lifecycle:** never stage or commit the roadmap file. Delete it once the task is finished,
  after the user confirms. Deleting it is a file operation, not a Git operation.
