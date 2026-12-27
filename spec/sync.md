# Synchronisation — Specification

The offline protocol. `engine.md` is the main file and its rules hold here. Everything below is the
starting point of a work on demand (`ROADMAP.md`, Later), which begins only when a precise application must
work without a network.

## §S1 Connection

One WebSocket, `/ws`. The client opens with its protocol version, its schema version, its client id,
the epoch it knows and one cursor per scope:

```json
{"type":"hello","protocol":1,"schema":7,"client_id":"c_01","epoch":"e_9f","cursors":{"sp_1":1042}}
```

Since the cursor is per scope, joining a new scope downloads that one only. The server answers
`welcome`: the epoch, the schema version, the accessible scopes with the role in each. The client
erases the scopes missing from the list and takes a snapshot of the new ones. Rights are checked
again at every pull and before every signal.

## §S2 Journal

`_changes` holds one row per change: a sequence never reused, the transaction, the scope, the table,
the record, the operation, the version. It holds no business data: the content is read again in the
table at the time of the pull, so the journal stays small and an erasure request has nothing to
clean in it. Generated triggers feed it. `_clients` holds, per client, the last mutation handled and
the recent statuses, without business data.

A synchronised table also keeps, per field, the version and the author of its last change.

## §S3 Push

```json
{"type":"push","mutations":[
  {"seq":18,"group":"g_7","table":"notes","id":"0192…","op":"update",
   "base_version":5,"changes":{"title":"New title"}}
]}
```

- `seq` grows by one for each client. A mutation already handled answers its status without being
  replayed; for a conflict, the record is read again with the rights of the moment. A gap is refused.
- The mutations of one `group` apply all or none.
- A mutation and the update of `_clients` are in the same transaction.
- Each mutation is answered `applied`, `conflict` (with the server's record) or `rejected` (with a
  code).
- A push is bounded in count and size, without cutting a group.

## §S4 Conflicts

There is a conflict when the record's version is past `base_version` and another client stepped in. A
client that changes the same record several times offline never conflicts with itself.

| Policy        | Behaviour                                                                             |
| ------------- | ------------------------------------------------------------------------------------- |
| `reject`      | the mutation is refused, the application decides                                      |
| `client_wins` | the mutation overwrites the record                                                    |
| `field_merge` | accepted when the fields changed have not moved since `base_version`, else a conflict |

After a refusal the client undoes its local change and realigns on the server. Dependent mutations
share a group, otherwise the later ones may be accepted alone. A deletion wins: changing a deleted
record is a conflict. So is deleting from an outdated `base_version`, except under `client_wins`.

## §S5 Pull

```json
{"type":"pull","scope":"sp_1","since":1042,"limit":500}
```

The answer carries the records to write, those to delete, the next cursor and whether more remains.

- The server keeps only the last entry per record and reads each page in one transaction.
- It reads the record again with the scope as a filter: absent or moved, it leaves as a deletion.
  Without this filter a moved record would leak to its former scope.
- On the last page, the next cursor is the last global sequence, so that a quiet scope does not fall
  behind the compaction. The client then applies all the pages at once.
- After a commit the server sends only a signal naming the scope; the client pulls what it lacks. One
  code path serves live and catch-up.

## §S6 Snapshot

For the first synchronisation of a scope, and after `resync_required`. The server notes the last
sequence, sends the records of the scope table by table, then the client replaces its data and pulls
from that sequence to catch what changed meanwhile. Its pending mutations are kept and applied again
on top.

## §S7 Schema changes and offline clients

| Change                              | Handling                                                                                                                           |
| ----------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| A column added with a default       | compatible, older clients ignore it                                                                                                |
| A rename or a removal               | in two releases: add and copy, a hook carrying the writes of older clients, then remove. A rename also renames the per-field state |
| Data rewritten by the migration     | clients take a new snapshot                                                                                                        |
| A client older than the minimum     | `upgrade_required`; it keeps its queue, which its SDK converts before sending                                                      |

## §S8 Rights, compaction, restore

- **Access withdrawn**: `scope_revoked`; the client erases the scope and drops its pending mutations.
  Making a public scope private sends the same.
- **Record moved**: a deletion in the former scope, an addition in the new one.
- **Compaction**: replaced entries go, then the deletions older than 90 days.
- **`resync_required`** answers a cursor older than the compaction, or another epoch.
- **Restoring a backup** makes a new epoch. The client then takes a new client id and renumbers its
  queue. Writes confirmed after the backup are lost.

## §S9 Offline SDK

The TypeScript SDK holds the local copy and the queue. A file is queued with an identifier made by
the client and sent over HTTP, repeatable without a duplicate, before the mutation naming it.

## §S10 Tests

The convergence test is the most important of the project: the server and several clients simulated
in one process from a replayable random seed, with cuts, withdrawn rights, a restore and a schema
change.

## §S11 Questions to settle first

The server side. Reading offline and queueing a few entries asks far less than a full synchronisation, and three
conflict policies are three behaviours to test.

| Question                                           | At stake                                             | Proposal                                       |
| -------------------------------------------------- | ---------------------------------------------------- | ---------------------------------------------- |
| Read offline, or change too?                       | a plain cache against a true protocol                | change only if the field application needs it  |
| Do two people really change the same record?       | the effort to put on conflicts                       | `reject` first, `field_merge` next             |
| How long does a device stay offline?               | how long the journal is kept                         | 90 days                                        |
| What volume per scope?                             | the first synchronisation and the room on the device | a limit, measured and shown                    |

The SDK. IndexedDB is everywhere but poor in queries; SQLite in WebAssembly offers SQL at the price of weight.

| Question                                       | At stake                                    | Proposal                                               |
| ---------------------------------------------- | ------------------------------------------- | ------------------------------------------------------ |
| Browser only, or mobile and desktop too?       | storage and background tasks differ         | an installable browser application, then the rest      |
| IndexedDB or SQLite in WebAssembly?            | shapes the whole SDK                        | IndexedDB if the local filters stay simple             |
| What becomes of the local copy at sign-out?    | a lost or shared device keeps the data      | erased, after a warning if something waits to be sent  |
| What does the user see of a conflict?          | an invisible conflict is a lost entry       | both versions, with a choice                           |
