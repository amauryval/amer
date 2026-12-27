---
name: model-council
description:
    Run a Model Council, a review of changes, a plan, or a roadmap by independent subagents. Use
    when the user asks for a council, a council review, or a roadmap council.
---

# Model Council

Independent subagents review a roadmap or a set of changes; the session synthesizes their findings.
A council is run only when the user asks for one.

## Members

- **Size.** Default: 1 member applying the three lenses below as a checklist. 3 members, one lens
  each, launched in parallel in one message: for a large or risky task (security, migration, public
  API) or on user request.
- **Agent call.** `subagent_type: general-purpose`, `effort: medium` unless the user names another,
  `model` from the level:

    | Level              | `model` | When                                      |
    | ------------------ | ------- | ----------------------------------------- |
    | Standard (default) | `opus`  | always, unless the user asks for Premium  |
    | Premium            | `fable` | only on explicit user request (high cost) |

    Never the model of an agent that wrote what is reviewed (the `model` of the project's developer
    and test agents): a member would share the author's blind spots.

- **Independence.** A member is a fresh subagent: never the agent that wrote the code, never one of
  the project's developer or test agents. Members do not see each other's output, nor the author's
  rationale.
- **Read-only.** Every brief states: change no file, run no state-changing Git command, return only
  the findings in the format below.

## Lenses

1. **Correctness:** bugs, logic errors, edge cases, regressions, test coverage.
2. **Design:** architecture, maintainability, readability, consistency with the codebase and with
   the conventions the project's CLAUDE.md names (the member reads them).
3. **Risk:** security, performance, error handling, anything that could fail in production.

## Brief

Give each member only what its lens needs, by path or range, never pasted whole:

- **Roadmap council:** the task, the spec passages and the conventions it touches, the draft
  roadmap. No build or test run: there is no code yet.
- **Review council:** the commit range (`git diff <base>...HEAD`), the spec passages it implements,
  and the output of the project's lint and test tasks, run by the session just before. A council is
  never launched on a red lint or test run: fix it first.

## Finding format

Each member returns a list, most severe first, nothing else:

```text
- [blocking|non-blocking] <lens> — <file:line or roadmap section>
  Problem: <one or two sentences>
  Evidence: <failing test, reproducible command, or the exact code reference and why it fails>
  Fix: <the change proposed>
```

## Synthesis

- **Verify.** The session checks every blocking claim against the code or the spec. A claim is
  blocking only if its evidence holds. Without evidence it is non-blocking, unless 2 of 3 members
  raise it: then the session looks for the evidence itself and classifies it on what it finds.
- **Report to the user**, in the user's language: one list, **Blocking** (each one verified) then
  **Non-blocking** (each one adopted or dismissed, with the reason in a few words).
- **Iterate.** After the blocking points are addressed, run a new council of fresh members on the
  revision, with the list of the addressed points to re-verify. Stop when no blocking point remains,
  or when only nitpicks, preferences or churn remain.
- **Unavailable council.** If the models or subagents are unavailable, say so and stop. Propose an
  alternative and proceed only with the user's approval; never present it as a council.
