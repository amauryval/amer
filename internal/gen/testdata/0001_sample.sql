CREATE TABLE tags (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, _version INTEGER NOT NULL, label TEXT NOT NULL);
CREATE TABLE private (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, _version INTEGER NOT NULL, x TEXT);
CREATE TABLE notes (_rowid INTEGER PRIMARY KEY, id TEXT NOT NULL UNIQUE, created_at TEXT NOT NULL, updated_at TEXT NOT NULL, _version INTEGER NOT NULL,
 title TEXT NOT NULL, status TEXT, n INTEGER, score REAL, done INTEGER, day TEXT, at TEXT, data TEXT, main TEXT REFERENCES tags(id), owner TEXT REFERENCES private(id), secret TEXT, raw BLOB);
/* amer
{"tables": {
  "tags": {"fields": {}, "api": true, "public": {"fields": ["label"], "where": {}}},
  "private": {"api": true},
  "notes": {"fields": {
      "title": {"type": "text", "min": 1, "max": 80, "pattern": "[a-z ]+"},
      "status": {"type": "text", "values": ["draft", "published"]},
      "n": {"type": "integer", "min": 0, "max": 10, "values": [1, 2, 3]},
      "score": {"type": "decimal"},
      "done": {"type": "boolean"},
      "day": {"type": "date"},
      "at": {"type": "instant"},
      "data": {"type": "json"},
      "main": {"type": "relation", "table": "tags"},
      "owner": {"type": "relation", "table": "private"},
      "tags": {"type": "relations", "table": "tags"},
      "secret": {"type": "text"}
    }, "api": true,
    "public": {"fields": ["title","status","n","score","done","day","at","data","main","owner","tags","created_at"], "where": {"done": true}}}
}, "functions": {"contact": {"public": true}}}
*/
