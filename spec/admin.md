# Administration — Specification

The interface served at `/admin/`, under the prefix of the instance when it has one (`engine.md` §6), the only one Amer has. `engine.md` is the main file and its rules hold
here. It configures what an instance stores and serves, then shows and edits its data.

## §A0 Rules

1. **Vue 3, TypeScript, Tailwind and DaisyUI** (ADR-0013), in `web/`, embedded in the binary. An
   existing component of the owner's is reused before a new one is written, and only what a screen uses
   is brought in.
2. The admin goes through the same API as any application: rules, versions, hooks and sync apply.
3. The people and their roles are managed at the provider: the administration only says what a role may do.
4. Every text is in French, in one catalog, the documentation (§A11) and the changelog (§A13, in English) apart; the server sends codes (ADR-0003).
5. **What the engine can change, a screen changes**: no change of a table or of a rule asks for the API or for SQL. What the engine refuses is not offered, and why is said.
6. **The admin loads its own files alone**: it is served with a Content-Security-Policy refusing any script,
   style or address from elsewhere, and any page framing it. One exception: the origin of the background of the maps (§A5).
7. **What matters is named, what repeats is an icon.** The main action of a page, those of a window and those of an empty state carry
   their name beside their icon, but for saving, whose icon is enough. The actions repeated on a row or in a bar are icons, whose name shows on hover and is read by a
   screen reader. Two different actions of one screen never look the same.
8. **One light on a screen**: the beacon's yellow marks the main action, the one that creates, saves or confirms, and what is
   selected, nothing else. Red is what loses something, its confirmation included, a restore too. **The icons of the rest have a hue by family**, so that they are told
   apart at a glance (§A0.1); their button and their words stay neutral.
9. **Every screen is responsive**: it does all it does at the width of a phone (360 px), of a tablet and of a computer, with
   a finger as with a mouse. The page itself never scrolls sideways; what is wider, a table of records or the diagram,
   scrolls in its own frame.

### §A0.1 Identity

In French, an *amer* is a seamark: a fixed point of the shore, a tower or a beacon, by which one finds one's way at sea. The administration is drawn
after it (ADR-0032).

- **The mark** is a beacon that is also an A: a tower with its band, and its light, the one yellow point.
- **Night and paper.** The panel of the navigation and the sign-in are the sea at night, in both themes. The pages are a nautical chart: pale and cold by day,
  deep blue by night, with a thin graticule behind and, under the header, the graduated edge of a chart.
- **The shapes of the buoys say who may read.** A table or a function closed to all but the administrator is a red can, one opened to roles or to
  whoever is signed in a blue diamond, one opened to the public a green cone. The shape and the word say it, never the colour alone, and the same shape stands for it everywhere.
- **A type of field has its own icon**, and each shape of a geometry its own, the same in the columns of the records, the fields of a table, the filters and the diagram.
- **The icons have the colours of a chart**: a few hues, neither the yellow nor the red, each standing for one family everywhere. The types of field: texts, numbers, dates, geometries, keys, files. The entries of the navigation: each has one, never that of its neighbour. The actions: going and
  seeing, editing, taking back and reading again, copying and moving files, choosing what is shown, drawing. Closing, unfolding and moving up or down stay neutral. A hue is never alone to say something: the shape and the name do. Each has a contrast of 3 to 1 at least on its ground, in both themes; an action not available has none.
- **What the machine reads is in a fixed-width type**: the names of tables, fields, roles and functions, identifiers, addresses.
- **The light turns** where one waits: at the sign-in and while a page loads. On the watch of the state (§A1) it turns yellow when all is well, orange when something asks for attention, red when the server does not answer. A page that could not be loaded for that reason shows it red in its middle, with what to try again; the sign-in turns red too. It stands still for who asked their system for less motion.

## §A1 Shell and state of the instance — step 1

**The shell**, around every page:

- a **header**, at every width: the button of the panel, the title of the page and what is open in it, also in the title of the browser's tab, then at
  the right the **search** and the **account menu**, a round button opening a panel with who is signed in, the sign-out,
  « Ouvrir l’application » when the project declares a home path (ADR-0044), and the choice of the theme (light, dark,
  the system's), kept on the device. It closes on Escape, on a click outside, and when the focus leaves it;
- a **panel** at the left: the navigation, which gains an entry with each step, and at its foot the version,
  shown at all times. The header's button reduces it to its icons, each naming itself on hover, or widens it
  again; the choice is kept on the device, wide the first time. On a phone it is a drawer over the page, closed
  by default, and always wide. The state comes first, on its own, then two groups: the data (tables, diagram) and the instance (functions, jobs, archives, settings);
- the **search**, opened by its button or by Ctrl+K: a table, a function or a page found by a part of its name, chosen with the arrows and Enter.
  A matching table offers its data, structure and exposure.

**The state**, the admin's first page, only reads. It answers first, in one sentence, whether all is well:

- **the watch**: all is well, or what is not, each with a link to its page: the server not answering, a job whose last run failed, no archive or the last one
  failed, no copy of the archives away from the server. Then what is open: how many tables are served, how many the public reads;
- **storage**: the size of the database and of its journal, the writes since the start, the mean size of
  the groups and the commit latency (median and 99th percentile), refreshed every five seconds while the
  page is visible;
- **real time**: how many connections are open (step 4);
- **version**, last: Amer's, its commit and date, and SQLite's.

When the server no longer answers, the last values stay, marked as old.

## §A2 Tables and rules — step 2

- **Entering**: signed out, every page shows a button to sign in (`engine.md` §5.4) and nothing else; it comes back
  to the page asked for. A user who is not the administrator is told so and may sign out. Under the
  simulated sign-in, a page offers its users, and the account menu says so. A sign-in that failed says why and offers
  to try again; so does a provider that cannot be reached. A session that ends while a page is open brings back the
  button, over nothing else.
- **One table, three tabs**: its records, its structure, its exposure, reached from one entry of the navigation, which opens on the records. At the left, the list of the
  tables, searched by name, with the number of records, who may read each and, by an icon, whether it has geometries, so opens on a map; at the right the table chosen, its name, its number of records, its mark and
  its tabs, which the address names. Another table chosen in the list keeps the tab. The list is the same on the three: from any of them a table is created or imported from a file, and each line has its menu of actions. Under the list, a legend that stays in sight names the three shapes of who may read. On a phone, one side at a time. Leaving a
  form changed and not saved asks first. The bar holding the name and the save of a form stays in sight while it scrolls, and saving is offered once something changed.
- **Tables**: a table's page creates, changes and deletes its fields, their type, their constraints and its
  indexes. In production too, on a table already served. A field renamed is renamed in the indexes and the public rules; one
  deleted leaves the public fields, and takes with it the indexes naming it. It never leaves the publication filter by
  itself, which would open more records: the change is refused, and says to change the filter first.
- **A list of choices** is offered among the types: a text whose allowed values are written one by one, added, removed and put in order, at least one. It is
  shown so wherever a type is, with an icon of its own. Made a plain text again, it loses its values allowed, never those of the records. A whole number may have
  allowed values too, in its settings, with the same editor.
- **The keys** are said in the words of databases: the primary key `id` is shown, and the foreign keys are apart from the
  fields: the table referenced and the name of the key on one line, the rest (N → 1 or N → N, `ON DELETE`, `NOT NULL`,
  unique) folded under it. A key is drawn as what it is, `table.field → other.id`: at the left the field that holds it, a new one or one of the table, at the right the table it points at and its `id`; its settings are asked as questions, the word of databases beside. The name proposed for a new field is that of the table chosen followed by `_id`, or `_ids` when it holds several,
  and the keys of other tables referencing this one are listed. A key is made of a new field or of one of the table, whose values
  that are the `id` of no record are lost, and a key is made a plain field again, keeping its `id` as a text: both are a change of type, counted and confirmed as such.
- **The diagram**, an entry of the navigation: one card per table with its primary key and its
  fields, and one line per foreign key, from the key to the `id` it references, `N` or `1` at each end. A table
  referencing itself has a loop. While no card was moved, they place themselves, a table before those it references, and no line passes under a card.
  - **A card is moved** by its head, by mouse or finger, or by the arrows from its name. The place of every card is then kept in the instance (`engine.md` §6.3), the same
    on every device; a table made since goes below the others, and « Ranger » lets the cards place themselves again. A place that could not be kept is said, and nothing
    is moved while the places could not be read.
  - **The view** is zoomed, from 25 % to 150 %, by buttons or the wheel held with Ctrl, and fitted to all the cards; the zoom is kept by the browser. The empty ground is dragged with the mouse to go about.
  - **A table is created and changed beside the diagram**, in a panel, the whole screen on a phone: the form of its structure, with the same confirmations and the same warning
    before what is typed is left. A card has a button for it, but not that of a component's table.
  - The name of a card opens the table, where a key is changed or deleted; the table has a link back, which brings its card into view.
  - A key is drawn by pulling the handle of a card onto another card: the settings of the key then open, the table
    referenced already chosen, and saving them creates the key. A handle pressed without being pulled, or
    released on its own card, opens them with no table chosen, so that a keyboard or a finger does as much. Released
    elsewhere, nothing happens.
  - The card of a component's table has no handle, and may be referenced.
- **The lists of tables** say under each name the tables it references.
- **A table is renamed, duplicated and deleted from everywhere it is shown**: a menu of actions, on its line in the list of the tables and in its head on
  each of its tabs, names the three. Renaming opens a small dialog holding the name; the change is then reviewed and confirmed like one of the form. A table of a component offers only its copy; one a
  copy is filling, or that a function names, says why it is refused. From the list, the tab stays, and so does another table opened, with what is typed in it.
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
- **Records**: the records of a table listed by page, the latest first, each value shown after its type (an image in small, a yes or no by its mark, a number aligned at the
  right, a record pointed at by its name), the titles and the first column staying in sight, and one created, changed or
  deleted in a plain form whose inputs follow the types.
  - A column is made wider or narrower by its edge, with a mouse, a finger or the keyboard, and shown or hidden from a list of the columns;
    both are kept on the device, table by table, following a rename and forgotten with the table, and put back at once. The first column is always shown.
  - An empty input is an empty value, and on a creation leaves the field to its default. An update sends the fields
    changed alone. An integer is shown and saved whole, however large: a browser rounds those beyond 2⁵³.
  - An instant is shown and typed in the time of the device.
  - A relation shows, and is chosen by, the first text field of its table, or its `id` when it has none. The choice lists
    the records in the order of that field, those that contain what is typed.
  - **A conflict** shows, field by field, the value in place and the one typed, or the one held before where
    nothing was typed: one keeps what was typed, over the version in place, or takes the record as it is. A record deleted meanwhile says so.
  - A record still pointed at says by which table and field.
  - **A file** is shown by its name, its size and, for an image, a small view of it. The field holds one small button, which
    adds a file; it opens one window with every way to: from the device, dropped there, by a link, or among those already sent, searched by a part of the
    name and shown only when one could go in the field. The window says the kinds and the size taken. What is sent shows its progress in the field, where a file may also be dropped. Replacing the one held opens the same window. Where a link is the only way, its form opens at once. A list of files is put in order as a list
    of relations is. One held is opened, and downloaded, from its name. A file is marked private there, which says that no visitor will open it, whatever holds it (step 4).
    Where the field takes them, a link is added by its address, and shown by its name, its site and what it is, page or video; nothing of it is
    loaded in the admin. The settings of the field say what it takes: files, links, or both, and of which kind.

## §A3 Channels — step 2, then one channel per step

The exposure of a table is its third tab; the functions, which are code of the project and belong to no table, have a page of their own, listing them alone and saying what they are when there is none. A description supplied by the project appears in the list and the detail, and is searchable in the list. Each shows what leaves Amer, by which channel and for whom, and opens on the
answer in words, with its mark: closed, opened to roles, or public.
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
  removed by a button. The screen says that a role is given to a person at the provider.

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

A search in all the texts, CSV and a cell changed in place come on demand (`ROADMAP.md`, Later).

## §A5 Data on a map — step 6

A help to see and change the geometries of a table (`engine-geometry.md` §14), not a map application: no style to choose, legend, layer, measuring tool
nor import. MapLibre does the whole map, and the editor written over it is the owner's existing component; both are loaded only when a map
opens.

- **The records of a table with a geometry** are shown as a list or on a map, by a button; the address keeps the choice, and the filters are the same. With several geometry fields,
  one is chosen. In a list, a geometry is the start of its WKT, whatever its shape. The map opens on the records and shows them all, at every zoom, by the tiles (`engine-geometry.md` §14.6), with the number of records that have a geometry under the filters asked. Seen from afar a polygon
  stays an area and a line a line, their outline thinner so that the fill shows; points merged into one say how many they are. A click on what was merged zooms in on it. A record created, changed or deleted is seen so at once on coming back to the map. A record clicked shows its first fields and opens its form, from which one comes back to the same place of the map.
- **In the form of a record**, a geometry is drawn and changed on a map: vertices added, moved and removed, parts and holes, undo and redo, following the
  `shape` of the field. A collection takes the tools of the three shapes, and what is drawn joins it as one more geometry. The other records around are shown, and the drawing snaps to their vertices and edges, read exactly by rectangle (§14.3), never from a tile: when more than 2 000 are in view, it says to zoom in to snap. The value is also shown as GeoJSON, which may be typed or
  pasted: all a map does can be done without one.
- **The map of the form** opens by a button of the field, one at a time, is closed from the line of its tools, and opens by itself on the field the map of the records was showing. It opens on the geometry; without one, on the place that map showed, else on the records of the table.
  It is enlarged over the whole page and put back, the drawing and its steps kept. Enlarged, it has all it takes to work there: the tools, the save and the dropping of the changes of the form, how many other records change, and what a save refused,
  on any field. A save, or the changes dropped, leaves it enlarged, at the same place. A drawing not ended blocks the save of the form, enlarged or not, which says to end it or to give it up.
  Outside a collection, a shape drawn beside one already there makes a multiple form. A vertex is chosen by a click or a finger, then removed by a button, with its part when too few are left; a drawing is ended by a button too. What is typed as text
  afterwards is a new start: the undo and the changes of the records around are forgotten.
- **Coordinates** opens the text field under the geometry summary. Errors open it so they can be corrected. **WKT** is taken by the same input, recognised by itself and turned into GeoJSON, which alone is sent; a button copies the geometry, as GeoJSON or as WKT. One that names its projection,
  `SRID=2154;POINT (…)`, is taken when the code is that of the field, and refused otherwise, saying both. Its altitudes, `POINT Z`, are kept; measures, `M`, are refused.
- **What a geometry measures** opens in a small panel, by a button beside the copy and by the same one on the record clicked on the map: longitude and latitude of a point, length of a line,
  area and perimeter of a polygon, then the numbers of vertices, parts and holes, and for a collection of its objects by type. It is that of the geometry as typed or drawn, saved or not, on the ground (`engine-geometry.md` §14.7), in metres or kilometres, square metres, hectares or square
  kilometres. Nothing is asked of the server while the panel is closed, and doing anything else closes it. When the server cannot measure, the panel says so and keeps the numbers. In the form it also says how the text is written: the GeoJSON expected, the projection, the order of the coordinates, that WKT is taken.
- **A polygon drawn** turns as GeoJSON asks: its outer ring counterclockwise, its holes clockwise. One that came turning otherwise is taken, and is not turned until it is changed.
- **Altitudes** are not shown on the map: a vertex moved keeps its own, one added has none, one snapped to another takes only its place.
- **Topological editing**, off until switched on: a vertex shared with the records around, or by several parts of the geometry, moves, is added or is removed in all of them; one that a shape needs to stand is not removed from it. The shared vertices are marked and counted. The form says how
  many other records change, and saves them all with it or none, each by its version. When one of them changed meanwhile, nothing is saved and the form says so. More than 99 others is refused before saving.
- **The projection**: the records on the map are converted by the server, whatever their projection. The administration draws in WGS 84, Web Mercator, Lambert-93, the nine conformal conics of France (CC42 to CC50) and
  the UTM zones, those of the overseas departments included. In another one, the form has the GeoJSON alone, and says why. A vertex that was not moved keeps
  its coordinates exactly; one snapped to another takes the other's.
- **The background** is chosen in the settings: OpenFreeMap (the default), the plan or the photographs of IGN, none, or an `https` address of one's own,
  that of a MapLibre style or of image tiles (`{z}/{x}/{y}`). The setting says that its provider sees the address of the device and the place looked at. The administration may reach the
  origin of that address and no other, for its images, its fonts and its data, never for a script, from the next loading of the page. Without a background, or when it does not answer, the geometries are shown over a plain one.
- **The structure of a table** asks for the shape and the projection of a geometry field, WGS 84 being proposed; changing the projection says that the coordinates are not converted.

## §A6 Jobs — step 4

The jobs the project declares (`engine.md` §9), an entry of the navigation. Without any, the page says that a job is
declared in the project's Go code.

- **Each job** shows its name, when it runs and its next time, in the time of the device, and how its last run ended. One
  that runs shows its step and its progress: a bar when it tells how much there is, its count alone otherwise. They are
  read again every two seconds, at rest too so that a run started by the project or by its time shows at once, and only
  while the page is visible.
- It is **started** by a button, and **stopped** by another after a confirmation; a stop asked is said until the job ends.
- **Its last runs** open under it: when, how long, by whom, how each ended, the final step and progress, the project’s summary when supplied, and the error of one that failed. The latest result is also visible on the job card.
- What the server refuses, a job already running for instance, is said in words and the list is read again.

## §A7 Archives — step 4

The archives (`engine-archives.md`), an entry of the navigation.

- **The page says first whether the data is safe**: when the last archive was made, when the next one is, and whether copies leave for a
  storage. Without a storage it says that everything is lost with the server; a last archive that failed, or a storage that cannot be read, shows as a warning with its cause.
- **Each archive** shows when it was made, why in words, its size, where it is (this server, the storage) and its label when pinned. They are
  listed latest first, and read again every two seconds while one is made or restored, every fifteen otherwise, only while the page is visible.
- **One is asked** by a button; its progress shows on the page until it ends, as that of a restore.
- One is **pinned** with a label, which can be changed, unpinned, **downloaded**, and **removed** after a confirmation; one pinned is not removed.
- **A restore** is confirmed in a window saying what will happen: everything written since that archive is lost, an archive of what is in place is made first, the
  service is cut a moment. The word shown there is typed to confirm. While the server is gone the page says so and waits; once it is back
  it says whether the restore was done, and the page is loaded again.
- In the page of the jobs, `_archive` and `_restore` are named in words, without a button to start them.

## §A8 Settings — step 4

The settings of `engine.md` §10, an entry of the navigation, last. One form: each setting with its unit, what it does in a line and its default; a problem shows under its
field. Saving brings the first invalid field into view and focuses it. The archives are said as a sentence, every so many days at an hour.
The general request limit is a switch and a number, the switch off meaning none. Independent quotas are shown under « Limites par adresse ». Switching it off and back on in the same draft
keeps the custom number. Saving is offered once something changed, and applies without a restart, which the page says.
It also says that what is secret or needed to start stays in the configuration of the server.
The form shows the server time zone by the schedule and the disk reserve and known free space under files.
Before reducing archive retention, it previews the affected copies by destination and asks for confirmation. The preview reflects the current inventory, including whether the remote list was available.
An administrator can save the current camera from a data map and reset it to the world view in settings. An explicit camera and the bounds of the data take precedence over this default.

## §A9 Migrations — step 4 bis

The migrations of `engine-migrations.md`, an entry of the navigation between the archives and the settings.

- **Without any given**, the page says in two sentences what they are for and how the application gives them; nothing else is shown.
- **The list**, latest first: what each did, read from its name, its time, whether it came from the application or was made here, and what it opened to the public. Its text
  is read in a window and downloaded.
- **What waits comes first**: those made here and missing from what the application gives. The page says that the next update will stop without them, and each is downloaded to be put in the
  repository. The state of the instance (§A1) says it too.
- **Gathering**, where they are written alone: from a migration to the latest, after a confirmation saying how many become one and that no other instance may have applied them.

## §A10 The APIs and their versions — steps 4 ter and 4 quater

The APIs of `engine-versions.md`, an entry of the navigation after the functions, "API".

- **The list** gives the main API first, then the named ones, each with its address to copy, its current version, the number of tables it serves and of its former versions, and its last use. An API chosen shows its
  former versions on its page. What follows is said of one API and holds for each.
- **The overview** groups the same information into one card per API. The switch beside the list is kept in the address. The main API appears first, with its versions visible. Named APIs and the tables inside each version open on demand. A table shows its served name, the operations allowed, and who may read it (§A0.1). Last-use dates are in the detail pages.
  Warnings name a deprecated version used in the last 30 days, a version or named API never used, or a served table that nobody may read. The current version of the main API can be called without its number, so it is excluded from unused warnings. Each warning count opens the first concerned item. Tables served nowhere are grouped separately.
- **Its addresses**: each API, and each of its versions, gives every address it answers to, table by table, those it allows alone: the method and the address under the names it serves. Labels identify special calls such as tiles and the API description. Each is
  copied whole, with the domain. The current main API also lists inactive operation rows so they can be enabled. The batch, the real time and the description come after the tables, apart. They hold the number of the version, the current one's too, so that what copies them is not moved by the next.
  A table that can be read and serves files, or relations to tables that can be read there, has one more: its list with `include` and all of these, by the names served, said to give the files, their address in it, and the records linked.
- **What is copied** is always the whole address, whatever is shown.
- **A new API** asks for a name, showing the address it will have as it is typed, then the tables and fields it serves, none chosen at first, and what is allowed on each: read, create, change, delete, read alone at first. It says that the rights stay those of the tables.
- **A named API opened** shows and edits what its current version serves, as a frozen one is; it is deleted there, its versions with it, which is confirmed with their last uses.
- **It is renamed** there too, in a dialog that shows the new address as it is typed, and says that the former ones stop answering at once, its versions' too, with the last use. The main API has no such action.

- **The current version** of the main API follows the tables, which the page says. Its address list lets one select the four operations per table, all enabled at first. The list checkbox controls all reads for that table. Changes are marked until saved, and only live addresses can be copied. The rest of it is not edited, switched off nor deleted: its tables are changed on their own page. The administration itself keeps everything, which is said.
- **Going to the next one** is the main action, "Passer à v2". A confirmation says that `v1` will keep the tables and fields of today under their names, and that what is changed next goes to `v2`.
- **The former versions**, frozen, are below, the latest first: each with its address to copy, whether it is on, the number of its tables and its last use in words. Without any, the page says in two sentences when to go
  to the next one.
- **A version chosen** shows its tables, each with the name it gives; opened, a table shows its fields: served or not, and under which name, the real one beside it when they differ. A table is added and
  removed. What exists in the tables and is not served is said, so that a new field is seen.
- It is said beside a table that the version cannot create in it, when a required field without a default is left out.
- **A change that breaks who reads it** is confirmed with what it takes away: a field or a table no longer served, or given another name, an operation no longer allowed. Switching off and deleting are confirmed too, with the last use.
- **Changing a table** served by versions: a refusal (`served`) names them, with a link to each.
- **Retiring the former ones**, once there are two or more frozen: the oldest version to keep is chosen, and those before it are listed with their last use. They are deprecated, still answering, or
  deleted. Deleting says which of them were used in the last 30 days, and that whoever still reads them stops working. A deprecated version is marked in the list, and can be so, or no longer, on its own page.

## §A11 Documentation — step 6

How the administration is used, read beside what it explains.

- **The panel.** A button of the header, at every page, opens the documentation at the right, on the chapter of the page shown. It stays open while one works and follows the page: another page, its chapter. On a wide
  screen it takes its place beside the page; on a smaller one it goes over it, and on a phone it fills the screen. It closes by its button or by Escape, and does not open by itself.
- **A small button beside a title** opens the panel at the very paragraph, where a word of the screen needs one: the rules, a relation, a geometry and its projection, topological editing, a version of an API, an archive, a migration. It is discreet and names itself, « Aide : … ».
- **The page « Documentation »**, last entry of the navigation, gathers the same chapters: a table of contents, and a search in the titles and the texts, whatever the case and the accents. Each chapter and each paragraph has its address. The panel leads to it.
- **One text, one place**: the panel and the page show the same chapters. They are loaded when first opened, from the instance alone.
- **What a chapter holds**: what the page is for, in one or two sentences; how to do each usual thing, in steps; what is worth knowing, limits and what cannot be undone. The names are those of the screen, word for word.
- **The tone** is professional and plain: short sentences, facts, no praise, no slogan, no joke. A technical word is explained the first time, and database words stay those of databases.
- **Kept true**: a change of a screen changes its chapter in the same change; a page without a chapter, or a button naming a paragraph that does not exist, fails the tests.
- Left out: a guided tour, videos, another language, and the documentation of the applications an instance serves, whose API has its own (§A10).

## §A12 Data files — step 7

- **A file that can be read as a table** (`engine-files.md` §8.7) has one button more wherever a record shows it: « Voir les données ». It opens the file on a page of its own, which has an address, with the way back to the record.
- **The page** gives the name of the file, its size, its number of rows, and its rows in the same table as the records: columns chosen and widened, sorted on, filtered, page by page. Nothing in it is changed, and the page says so.
- **Each column shows its type** by its icon. For a CSV, whoever may correct it changes it there; the number of values that would be given empty is said before it is saved, and a type corrected is told from one found, with a way back to it.
- **On a map** when the file holds geometries, by the same switch as a table. The whole file is shown, by its tiles (`engine-files.md` §8.7), under the filters of the list, and a row clicked opens as from the list. When its projection is not known, the map says so.
- **A file that cannot be read** says why, and is still downloaded. One too long to answer proposes a filter, or a Parquet.
- **« Convertir en table »** (`engine-files.md` §8.8), on the page of a data file, for the administrator. It opens a page of its own:
  - the name of the table and one line by column: taken or not, the name of its field, its type by its icon, required, unique, and for a geometry its shape, the most frequent proposed, with its projection when the file tells none. The names are proposed from those of the file, in the letters a field takes, never twice the same.
  - **what the copy would do**, asked again at each change, the screen saying that the file is being read meanwhile: how many rows would be copied and how many refused, then each reason in words, its number of rows and its examples. With rows refused, one chooses to leave them out, or goes back to the file. This and the button that creates the table stand at the top, above the columns.
  - **the copy** shows its progress, a bar with the rows done out of all of them, and is canceled there; the page may be left, the jobs showing it too. Once done, it says how many records were made and how many rows were left out, and leads to the table, saying that nobody reads it yet.
- **« Importer un fichier »**, above the list of the tables, beside the button that creates one, and on its empty state: a CSV or a Parquet chosen or dropped there is sent with its progress, then the page « Convertir en table » opens on it, no record being needed. The way back leads to the tables. A file of another kind is refused before it is sent. The dialog says that the file serves the import alone: no record holds it, so it is removed after a day (`engine-files.md` §8).
- **« Importer un fichier » takes the other geographic formats** too (`engine-files.md` §8.9, part 6): GeoJSON, GeoPackage, KML, and a Shapefile in a `.zip`. With several layers, one is chosen before the columns, each with its number of rows; once the table is made, « Importer une autre couche » goes back to the choice.
  A KML says before the copy that only the name, the description and the geometry are taken.
- **« Exporter »**, on the list of the records and in the menu of the table (`engine-files.md` §8.10, part 6): the format, for a CSV its separator, the fields, for a table with geometries the projection by its EPSG code (that of the field proposed, WGS 84 for GeoJSON), and whether the filters in force apply, with the number of records. The fields are chosen in the window from a searchable list, checked by default, with their types, a count of the chosen fields and a button that selects all selectable fields or deselects them all. The geometry chosen for a GeoJSON cannot be left out. GeoJSON is proposed only with a geometry.
- **The documentation** has a chapter « Fichiers de données »: where the data are (the file on the disk, read by DuckDB, never copied into the selected database), what differs from a table (read only, replaced as a whole, no rules by row, nothing in real time), and which of the two to choose, step by step.

## §A13 What is new — step 7

- **The page « Changelog »**, opened by the version written at the bottom of the panel, by hand or by finger, the panel reduced or not. It has an address, `changelog`, and no entry of the
  navigation; the chapter « Prise en main » of the documentation leads to it.
- It lists the versions of Amer, the latest first, each with its number, its date and what it brings, in three groups, an empty one left out:
  « Added », « Changed », « Fixed ». What no published version has yet comes first, under « Unreleased », left out when there is nothing.
- The version in service is marked « Installed »; a development build is none of them and marks nothing.
- The page is in English, its headings and its lines, and marked so for the browser: one text for the project and for the administration.
- A line says what the user of the administration or of the API can now do, or no longer suffers, in one sentence without the name of a file, a commit or a step. A change they
  cannot notice has no line.
- The texts are in the binary, a chunk of their own loaded at the first opening, as the documentation: nothing is asked of the network. A failed loading says so and is tried again.
- A change noticed by the user adds its line under « Unreleased » in the same commit; publishing a version gives that group its number and its date.
- Left out: a sign of what was not read yet, a search, and the versions of the applications an instance serves.
