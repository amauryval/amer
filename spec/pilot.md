# Pilot — Specification

The first application on Amer: a notes application, some notes being published. It is built once
the steps of `ROADMAP.md` are done; the column Step says when the engine offers what a screen needs. It is an application like any other:
nothing of it enters the engine.

## §N1 Screens

| Screen           | For           | Shows                                                                     | Step |
| ---------------- | ------------- | ------------------------------------------------------------------------- | ---- |
| Published notes  | anyone        | the published notes, the latest first; one note at its own address        | 2    |
| My notes         | an account    | the notes of one of its scopes, drafts included, filtered by tag, live    | 3    |
| A note           | an account    | its title, its text, its tags; publish or withdraw it, move it, delete it | 3    |
| A shared space   | its members   | its notes, by role; its owner invites and withdraws                       | 3    |
| An invitation    | who has the link | the sign-in, then the entry in the space                               | 3    |
| Attachments      | the owner     | the files of a note, visible to all once it is published                  | 4    |
| Search           | the owner     | full-text search in the notes                                             | 5    |

Its published notes exist since step 2; the rest is not begun.

## §N2 Tables

| Table   | Fields                                                                                            |
| ------- | ------------------------------------------------------------------------------------------------- |
| `notes` | `title` (required), `body` (Markdown), `status` (`draft` or `published`), `published_at`, `tags`   |
| `tags`  | `label` (required, unique in a scope)                                                                   |

`tags` in a note is an ordered list of relations. A note is a draft when created. A visitor receives
the title, the text, the date and the tags of the published ones, and nothing else.
Both tables are given to the accounts by scope.

## §N3 What it does not need

Maps, MCP, offline use, a text written by several people at once, notifications, image
resizing, import. Offline use may come later and would then be its first case.

## §N4 Success

The owner uses it daily, in production, and a complete restore on a blank machine has succeeded.
