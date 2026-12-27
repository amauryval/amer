# Pilot — Specification

The first application on Amer: a notes application, some notes being published. It proves the engine
in production at step 4 and decides what each step builds. It is an application like any other:
nothing of it enters the engine.

## §N1 Screens

| Screen           | For           | Shows                                                                     | Step |
| ---------------- | ------------- | ------------------------------------------------------------------------- | ---- |
| Published notes  | anyone        | the published notes, the latest first; one note at its own address        | 2    |
| My notes         | the owner     | every note, drafts included, filtered by tag                              | 3    |
| A note           | the owner     | its title, its text, its tags; publish or withdraw it, delete it          | 3    |
| Attachments      | the owner     | the files of a note, visible to all once it is published                  | 4    |
| Search           | the owner     | full-text search in the notes                                             | 5    |

Before step 3, notes are written in Amer's admin and the pilot only displays them.

## §N2 Tables

| Table   | Fields                                                                                            |
| ------- | ------------------------------------------------------------------------------------------------- |
| `notes` | `title` (required), `body` (Markdown), `status` (`draft` or `published`), `published_at`, `tags`   |
| `tags`  | `label` (required, unique)                                                                        |

`tags` in a note is an ordered list of relations. A note is a draft when created. A visitor receives
the title, the text, the date and the tags of the published ones, and nothing else.

## §N3 What it does not need

Maps, MCP, offline use, writing by several people, sharing with an account, notifications, image
resizing, import. Offline use may come later and would then be the case of steps 9 and 10.

## §N4 Success

The owner uses it daily, in production, and a complete restore on a blank machine has succeeded.
