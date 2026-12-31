# Pilot — Specification

The first application on Amer: a notes application, some notes being published. It is
step 5 of `ROADMAP.md`, taken up again at step 8 for what Amer has gained since; the column Step says when the engine offers what a screen needs. It is an
application like any other: nothing of it enters the engine.

## §N1 Screens

| Screen           | For           | Shows                                                                     | Step |
| ---------------- | ------------- | ------------------------------------------------------------------------- | ---- |
| Published notes  | anyone        | the published notes, the latest first; one note at its own address        | 2    |
| My notes         | the owner     | every note, drafts included, filtered by tag, live                        | 3    |
| A note           | the owner     | its title, its text, its tags; publish or withdraw it, delete it          | 3    |
| Attachments      | the owner     | the files of a note, visible to all once it is published                  | 4    |
| Search           | the owner     | the notes holding every word typed                                        | 5         |

Every screen of this table exists, in `../notes`. Its tables, and what it takes up of Amer at step 8 with how to try each, are
in that repository, `FEATURES.md`.

## §N3 What it leaves out

OGC API Features, MCP, offline use, writing by several people, sharing with someone, notifications. Offline use may
come later and would then be its first case.

## §N4 Success

The owner uses it daily, in production, and a complete restore on a blank machine has succeeded.
