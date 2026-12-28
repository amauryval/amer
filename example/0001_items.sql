CREATE TABLE sample_items (
  _rowid     INTEGER PRIMARY KEY,
  id         TEXT NOT NULL UNIQUE,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  _version   INTEGER NOT NULL,
  title      TEXT NOT NULL,
  owner      TEXT NOT NULL
);

CREATE INDEX sample_items_owner ON sample_items (owner, created_at);

/* amer {
  "tables": { "sample_items": { "fields": { "title": { "type": "text", "min": 1 } } } },
  "functions": { "items": { "users": true }, "item": { "users": true }, "add-item": { "users": true } }
} */
