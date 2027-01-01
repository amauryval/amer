# MyPortfolio's needs — Specification

What Amer must be able to do for MyPortfolio's backend to be replaced one day (ADR-0012). The
replacement itself is a later piece of work (`ROADMAP.md`, Later), and MyPortfolio is not changed
until then. This list is read at the questions of each step it names, so that no choice closes the
door; it adds nothing to build to a step by itself.

It is drawn from MyPortfolio's own specifications, its modules `portfolio` and `letters`.

## §P1 What the engine must offer

| Need                                                                                                         | Generic capability                                                              | Step |
| ------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------- | ---- |
| A dozen kinds of documents, each listed, read, written and deleted by the administrator                      | tables and rules created in the admin                                           | 2    |
| Pointers to one document, and ordered lists of pointers                                                      | relation fields, single or ordered list                                         | 2    |
| An activity's roles: an ordered list inside the document, each with its own pointers                         | several writes that apply all or none, or a structured field                    | 2    |
| A pointer to an unknown document refused, a document still pointed at not deleted, a letter's links deleted with it | what a relation does on delete, declared per relation                    | 2    |
| Who points at a document, and what a document reaches                                                        | reading the relations in both directions                                        | 2    |
| Every problem of a write reported at once, by path: pattern, allowed values, unique, reserved value, bounds  | field constraints with codes                                                    | 2    |
| Rules between fields (an end after its start, a private photo that is not the public one)                    | a hook in Go, or a constraint between fields                                    | 2    |
| A published profile served whole with everything it reaches, private files left out                          | a read composed over relations, whose visibility follows from the root record   | 2    |
| Fields never public (birth date, phone, label), and a value computed for the public (the age)                | `public_fields`; the computed value in Go                                       | 2    |
| Data moved by a migration, and moved again after an old backup is restored                                   | a component's files, replayed from any version                                  | 1    |
| An administrator alone, visitors without an account                                                          | identity, public reads                                                          | 3    |
| A public page told of the changes that concern it, a private change telling no one                           | signals filtered by what the subscriber may read                                | 3    |
| Private links: a token opening one record, published or not, until it expires, its openings counted          | share links                                                                     | —    |
| Files public or private as their record, replaced in place, cached for good, read by ranges                  | files under the rules of their record                                           | 4    |
| A private photo (`privateAvatarId`) a published profile points at, never served through it                   | a private file or record stays private whatever points at it (§P1.1)            | 2, 4 |
| That field takes private images alone, and an image it holds cannot be made public                           | a hook in Go, on both tables                                                    | 2    |
| Images served at three widths, thumbnails                                                                    | image sizes, if the pilot or this replacement needs them                        | 4    |
| A webhook to the owner when a link is opened                                                                 | tasks and webhooks                                                              | 4    |
| Backup and restore from the administration                                                                   | backup, files included                                                          | 4    |
| Page titles, previews and a sitemap for the public pages                                                     | the project's front served by Amer, with a hook for the page's head             | 4    |

### §P1.1 Private whatever points at it

A guarantee of the engine, never left to a project:

- hiding a field from the visitors (`public_fields`) hides the pointer, not what it points at: the record and
  its file are refused by their own address too;
- a record reached by a public one is not made public by it when it is marked private. This bounds the
  visibility by reach of §P3, whatever form that takes;
- a private file, its reduced sizes and its thumbnail are never kept by a shared cache.

The project's profile share function can serve an otherwise closed upload that the share
reaches. Amer checks the upload's private flag and serves the bytes, reduced images and
tiles. The project validates the token and checks reachability before each request
(`engine-files.md` §8.3).

## §P2 What stays the project's own code

Too particular to enter the engine, written in Go over Amer imported as a package (ADR-0014): checking and
previewing a remote URL, reading a video's title, listing a GitHub account's repositories, making a
thumbnail from a remote page, the demo profiles. The engine only offers them a function route
(`engine.md` §6) and the tasks (§9).

## §P3 Not covered by the roadmap today

Three needs above have no place yet in the roadmap. The first two wait for a real application, decided at step 3; the
questions of its step decide the third:

- **visibility by reach**: a skill is public because a published profile reaches it, not by a
  column of its own. A filter on a column does not express it;
- **share links**: both modules have them, which makes them generic;
- **the head of a page** (step 4): needed once Amer serves a public front.
