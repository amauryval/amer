# Administration — Specification

The interface served at `/_/`, the only one Amer has. `engine.md` is the main file and its rules hold
here. It configures what an instance stores and serves, then shows and edits its data.

## §A0 Rules

1. **Vue 3, TypeScript, Tailwind and DaisyUI** (ADR-0013), in `web/`, embedded in the binary. An
   existing component of the owner's is reused before a new one is written, and only what a screen uses
   is brought in.
2. The admin goes through the same API as any application: rules, versions, hooks and sync apply.
3. The administrator's role is apart from the scope roles. The administration asks everything as the administrator
   (`engine.md` §6.2).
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
  page is visible.

When the server no longer answers, the last values stay, marked as old.

## §A2 Tables and rules — step 2

- **Entering**: signed out, every page shows a button to sign in (`engine.md` §5.4) and nothing else; it comes back
  to the page asked for. An account that is not the administrator's is told so and may sign out. Under the
  simulated sign-in, a page offers its three accounts, and the account menu says so. A sign-in that failed says why and offers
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
- **Records**: until step 5, the records of a table listed by page, the latest first, and one created, changed or
  deleted in a plain form whose inputs follow the types.
  - An empty input is an empty value, and on a creation leaves the field to its default. An update sends the fields
    changed alone. An integer is shown and saved whole, however large: a browser rounds those beyond 2⁵³.
  - An instant is shown and typed in the time of the device.
  - A relation shows, and is chosen by, the first text field of its table, or its `id` when it has none. The choice lists
    the records in the order of that field, from what is typed on.
  - **A conflict** shows, field by field, the value in place and the one typed, or the one held before where
    nothing was typed: one keeps what was typed, over the version in place, or takes the record as it is. A record deleted meanwhile says so.
  - A record still pointed at says by which table and field.

## §A3 Channels — step 2, then one channel per step

One screen shows, table by table and function by function, what leaves Amer, by which channel and for whom.
Nothing is served until it is switched on there. A change is reviewed before it is saved, as one of a table is (§A2).

| Channel                              | Settings                                                    | Step |
| ------------------------------------ | ----------------------------------------------------------- | ---- |
| REST API                             | on or off, public fields, publication filter, public functions | 2 |
| Accounts                             | nothing, read all, or manage one's own by scope, with the fields they may write | 3 |
| Real time                            | on or off                                                   | 3    |
| Geographic layers                    | attributes, zoom levels, services                           | 7    |

- A preview shows the exact answer a visitor receives, before the settings are saved. Opening every record to
  the public, without a filter, is said in words beside it. A table switched on without public reading serves the
  administrator alone, which is said too.
- A function shows whether it is public, and whether this binary lacks it.
- The address of each channel is copied from this screen with an example of a call. These settings are
  saved with the schema.

- Giving a table to the scopes says before it is saved how many records have none, and that the administrator alone will
  read them, but for the published ones. It also says when a required field without a default is not among those the
  accounts may write.

### §A3.1 Accounts and scopes — step 3

Two pages, each an entry of the navigation, with a list at the left and what is chosen at the right, as in §A2:

- **Comptes**: each account, searched by name or e-mail, its last sign-in, whether it is disabled, its scopes and roles.
  One disables it, enables it, attaches it again or deletes it (`engine.md` §7). A deletion says that its published
  records go offline, and is confirmed by writing the name of the account.
- **Espaces**: the personal and the shared ones apart, those closed marked so, each with its members, their roles, its
  records counted by table and its pending invitations. One creates a shared scope, renames it, deletes it once empty,
  changes its members, and makes an invitation, whose link is copied when made and not shown again.
- **Records**: on a table with scopes, the list shows the scope of each record, is filtered by scope or by the records
  without one, and puts the records selected in a scope, all or none. The form chooses the scope of a record.

## §A4 Find and correct the data — step 5

- Columns and inputs made from the schema: text, number, boolean, date, relation, file.
- Full-text search, filter, sort and pagination on the server.
- CSV import with a preview and an error report, and export; GeoJSON at step 6.
- A cell is changed in place for a short text, a number, a boolean, a date or a choice; the rest is edited in the form.
- When the record changed meanwhile, both versions are shown.

Until step 5, the admin only lists the records of a table and edits one in a plain form. The table
and the form inputs are the owner's existing components.

## §A5 Data on a map — step 6

Points, lines and polygons drawn and edited, with snapping, undo and redo; the selection is shared
with the table and the attributes edited beside the map. Records are shown as tiles filtered by the
rights; only the one being edited is loaded whole. The map and its
drawing tools are the owner's existing components.
