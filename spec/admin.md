# Administration — Specification

The interface served at `/_/`, the only one Amer has. `engine.md` is the main file and its rules hold
here. It configures what an instance stores and serves, then shows and edits its data.

## §A0 Rules

1. **Vue 3, TypeScript, Tailwind and DaisyUI** (ADR-0013), in `web/`, embedded in the binary. An
   existing component of the owner's is reused before a new one is written, and only what a screen uses
   is brought in.
2. The admin goes through the same API as any application: rules, versions, hooks and sync apply.
3. The people and their roles are managed at the provider: the administration only says what a role may do.
4. Every text is in French, in one catalog; the server sends codes (ADR-0003).
5. **The admin loads its own files alone**: it is served with a Content-Security-Policy refusing any script,
   style or address from elsewhere, and any page framing it.
6. **An action is an icon, never a text**: its name shows on hover and is read by a screen reader. An entry
   of the navigation, which names a place, keeps its text beside its icon, and so does the sign-in, alone on its screen.
7. **The colour of an action says what it does**, the same on every screen, and every one has a colour: green creates,
   the main colour saves or confirms, red deletes, blue opens, shows or reads again, turquoise folds, moves, copies, goes
   back, closes or cancels. The confirmation of a deletion or of a loss is red.
8. **Every screen is responsive**: it does all it does at the width of a phone (360 px), of a tablet and of a computer, with
   a finger as with a mouse. The page itself never scrolls sideways; what is wider, a table of records or the diagram,
   scrolls in its own frame.

## §A1 Shell and state of the instance — step 1

**The shell**, around every page:

- a **header**, at every width: the button of the panel, the title of the page, then at the right the **account
  menu**, a round button opening a panel: who is signed in, the sign-out, and the choice of the theme (light, dark,
  the system's), kept on the device. It closes on Escape, on a click outside, and when the focus leaves it;
- a **panel** at the left: the navigation, which gains an entry with each step, and at its foot the version,
  shown at all times. The header's button reduces it to its icons, each naming itself on hover, or widens it
  again; the choice is kept on the device, wide the first time. On a phone it is a drawer over the page, closed
  by default, and always wide.

**The state**, the admin's first page, only reads:

- **version**: Amer's, its commit and date, and SQLite's;
- **storage**: the size of the database and of its journal, the writes since the start, the mean size of
  the groups and the commit latency (median and 99th percentile), refreshed every five seconds while the
  page is visible;
- **real time**: how many connections are open (step 4).

When the server no longer answers, the last values stay, marked as old.

## §A2 Tables and rules — step 2

- **Entering**: signed out, every page shows a button to sign in (`engine.md` §5.4) and nothing else; it comes back
  to the page asked for. A user who is not the administrator is told so and may sign out. Under the
  simulated sign-in, a page offers its users, and the account menu says so. A sign-in that failed says why and offers
  to try again; so does a provider that cannot be reached. A session that ends while a page is open brings back the
  button, over nothing else.
- **Three pages**, each an entry of the navigation: Tables, Records, Channels. Each has at its left the list of the
  tables, searched by name, with the number of records and whether each is served; at its right what is chosen, which
  the address names. On a phone, one side at a time. Leaving a form changed and not saved asks first.
- **Tables**: a table's page creates, changes and deletes its fields, their type, their constraints and its
  indexes. In production too, on a table already served. A field renamed is renamed in the indexes and the public rules; one
  deleted leaves the public fields, and takes with it the indexes naming it. It never leaves the publication filter by
  itself, which would open more records: the change is refused, and says to change the filter first.
- **The keys** are said in the words of databases: the primary key `id` is shown, and the foreign keys are apart from the
  fields: the table referenced and the name of the key on one line, the rest (N → 1 or N → N, `ON DELETE`, `NOT NULL`,
  unique) folded under it. The name of a key follows the table chosen,
  and the keys of other tables referencing this one are listed. A field is not made a foreign key, nor the reverse.
- **The diagram**, the second tab of the page Tables, beside the list: one card per table with its primary key and its
  fields, and one line per foreign key, from the key to the `id` it references, `N` or `1` at each end. A table
  referencing itself has a loop. The cards place themselves, a table before those it references, and their place is not kept.
  No line passes under a card.
  - The name of a card opens the table, where a key is changed or deleted.
  - A key is drawn by pulling the handle of a card onto another card: the settings of the key then open, the table
    referenced already chosen, and saving them creates the key. A handle pressed without being pulled, or
    released on its own card, opens them with no table chosen, so that a keyboard or a finger does as much. Released
    elsewhere, nothing happens.
  - The card of a component's table has no handle, and may be referenced.
- **The lists of tables** say under each name the tables it references.
- **Renaming a table** is done in its form, as for a field, and the page then shows it under its new name. When it is
  served, the screen first gives its former address in the API and the new one, says that what reads the former stops
  working, and asks to confirm.
- **Duplicating a table** opens the form of a new one filled from the table as it is saved: its fields, their
  constraints, its indexes and its foreign keys, one to itself becoming one to the copy. Its name is that of the table
  followed by `_copie`, without the prefix of its component, and by a number when it is taken. Nothing is created
  before it is saved. The copy holds no record, is not served, belongs to the project, and no other table references it.
- **An error** goes once what caused it is typed again.
- **Saving** makes the change at once when it takes nothing away. Otherwise the screen first says what goes and asks to
  confirm: the values lost with their number, the table dropped, and, on a table served, the fields the API would no
  longer give. A change that loses values, or drops a table that holds records, is confirmed by writing the name of the
  table. The records that break a new constraint refuse it.
- **A change refused** shows its error beside what caused it; the table is unchanged and the form keeps what was
  typed. When the schema changed meanwhile, the page says so and offers to read it again, which drops what was typed.
- **The table of a component** is shown without any editing control, but for what is served of it.
- **Records**: the records of a table listed by page, the latest first, and one created, changed or
  deleted in a plain form whose inputs follow the types.
  - An empty input is an empty value, and on a creation leaves the field to its default. An update sends the fields
    changed alone. An integer is shown and saved whole, however large: a browser rounds those beyond 2⁵³.
  - An instant is shown and typed in the time of the device.
  - A relation shows, and is chosen by, the first text field of its table, or its `id` when it has none. The choice lists
    the records in the order of that field, those that contain what is typed.
  - **A conflict** shows, field by field, the value in place and the one typed, or the one held before where
    nothing was typed: one keeps what was typed, over the version in place, or takes the record as it is. A record deleted meanwhile says so.
  - A record still pointed at says by which table and field.
  - **A file** is shown by its name, its size and, for an image, a small view of it. It is chosen among those already sent, searched by a part of the
    name, or sent there, from the device or dropped on the field, with its progress. Choosing is offered only when a file already sent could go in the field. A list of files is put in order as a list
    of relations is. One held is opened, and downloaded, from its name. A file is marked private there, which says that no visitor will open it, whatever holds it (step 4).
    Where the field takes them, a link is added by its address, and shown by its name, its site and what it is, page or video; nothing of it is
    loaded in the admin. The settings of the field say what it takes: files, links, or both, and of which kind.

## §A3 Channels — step 2, then one channel per step

One screen shows, table by table and function by function, what leaves Amer, by which channel and for whom.
Nothing is served until it is switched on there. A change is reviewed before it is saved, as one of a table is (§A2).

| Channel                              | Settings                                                    | Step |
| ------------------------------------ | ----------------------------------------------------------- | ---- |
| REST API                             | on or off, public fields, publication filter, public functions | 2 |
| Functions                            | who may call each: the administrator, roles, users, anyone  | 3    |
| Roles                                | by the role's name at the provider: read, or read and write | 3    |
| Real time                            | on or off                                                   | 3    |
| Geographic services                  | for a table with a geometry field: services, zoom levels    | 7    |

- A preview shows the exact answer a visitor receives, before the settings are saved. Opening every record to
  the public, without a filter, is said in words beside it. A table switched on without public reading serves
  the administrator and the roles it names alone, which is said too.
- A function shows its address, who may call it, and whether this binary lacks it. Its access is a choice: the
  administrator alone, some roles, whoever is signed in, anyone (`engine.md` §5.5). Roles are chosen as those of a table
  are, without a right to give. An access withdrawn is shown before the change is confirmed.
- The address of each channel is copied from this screen with an example of a call. These settings are
  saved with the schema.

- A role is added by typing its name, those other tables already name being offered. Its right is a choice, and it is
  removed by a red button. The screen says that a role is given to a person at the provider.

## §A4 Filter and sort the records — step 4

The list of the records of a table is sorted by a column, and filtered by one or several fields, with the operators of
the API (`engine.md` §6.2) and an input following the type. What is chosen is in the address, so that it survives a
reload; it is kept while a record is opened and left, and dropped with the table.

- **Sorted** by the title of a column: ascending, then descending, then as at first, the latest first. A foreign key, a
  file, a list and a structured value have no order one can read: their columns are not sorted on.
- **Filtered** by conditions that apply together, each a field, what is asked of it in words, and a value. The dates of
  creation and of change are fields too. A text is asked by default what it contains; a foreign key or a list of them, the
  record pointed at, chosen as in a form; a file or a structured value, whether it is empty. A condition without its value
  asks nothing yet; one whose value is wrong says so, and the list stays.
- When nothing matches, the list says so and offers to remove the conditions.

Full-text search, CSV and a cell changed in place come on demand (`ROADMAP.md`, Later).

## §A5 Data on a map — step 6

Points, lines and polygons drawn and edited, with snapping, undo and redo; the selection is shared
with the table and the attributes edited beside the map. Records are shown as tiles filtered by the
rights; only the one being edited is loaded whole. The map and its
drawing tools are the owner's existing components.

## §A6 Jobs — step 4

The jobs the project declares (`engine.md` §9), an entry of the navigation. Without any, the page says that a job is
declared in the project's Go code.

- **Each job** shows its name, when it runs and its next time, in the time of the device, and how its last run ended. One
  that runs shows its step and its progress: a bar when it tells how much there is, its count alone otherwise. They are
  read again every two seconds while one runs, every fifteen otherwise, and only while the page is visible.
- It is **started** by a button, and **stopped** by another after a confirmation; a stop asked is said until the job ends.
- **Its last runs** open under it: when, how long, by whom, how each ended, and the error of one that failed.
- What the server refuses, a job already running for instance, is said in words and the list is read again.

## §A7 Archives — step 4

The archives (`engine-archives.md`), an entry of the navigation.

- **The page says first whether the data is safe**: when the last archive was made, when the next one is, and whether copies leave for a
  storage. Without a storage it says that everything is lost with the server; a last archive that failed, or a storage that cannot be read, shows as a warning with its cause.
- **Each archive** shows when it was made, why in words, its size, where it is (this server, the storage) and its label when pinned. They are
  listed latest first, and read again as the jobs are (§A6).
- **One is asked** by a button; its progress shows on the page until it ends, as that of a restore.
- One is **pinned** with a label, which can be changed, unpinned, **downloaded**, and **removed** after a confirmation; one pinned is not removed.
- **A restore** is confirmed in a window saying what will happen: everything written since that archive is lost, an archive of what is in place is made first, the
  service is cut a moment. The word shown there is typed to confirm. While the server is gone the page says so and waits; once it is back
  it says whether the restore was done, and the page is loaded again.
- In the page of the jobs, `_archive` and `_restore` are named in words, without a button to start them.

## §A8 Settings — step 4

The settings of `engine.md` §10, an entry of the navigation, last. One form: each setting with its unit, what it does in a line and its default; a problem shows under its
field. The limit of requests is a switch and a number, the switch off meaning none. Saving is offered once something changed, and applies at once, which the page says. It also
says that what is secret or needed to start stays in the configuration of the server.
