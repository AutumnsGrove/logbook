-- The tables of internal/store/store.go as they stand, as one first migration. Append only: never
-- edit a file that has shipped. internal/invariants compares the two schemas.

CREATE TABLE meta (key TEXT PRIMARY KEY, value TEXT NOT NULL) STRICT;

CREATE TABLE todos (
  id         TEXT PRIMARY KEY,
  title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  done_at    TEXT,
  deleted_at TEXT,
  due_on TEXT NOT NULL DEFAULT '',
  weight INTEGER NOT NULL DEFAULT 0 CHECK (weight BETWEEN 0 AND 3),
  weight_suggested INTEGER NOT NULL DEFAULT 0,
  pinned INTEGER NOT NULL DEFAULT 0,
  notes TEXT NOT NULL DEFAULT '',
  first_step TEXT NOT NULL DEFAULT ''
) STRICT;

CREATE TABLE push_subscriptions (
  endpoint   TEXT PRIMARY KEY,
  p256dh     TEXT NOT NULL,
  auth       TEXT NOT NULL,
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
) STRICT;

CREATE TABLE habits (
  id         TEXT PRIMARY KEY,
  title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
  per_week   INTEGER NOT NULL CHECK (per_week BETWEEN 1 AND 7),
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
) STRICT;

CREATE TABLE habit_checks (
  habit_id TEXT NOT NULL REFERENCES habits(id),
  day      TEXT NOT NULL,
  origin   TEXT NOT NULL,
  created_at TEXT NOT NULL,
  PRIMARY KEY (habit_id, day)
) STRICT;

CREATE TABLE last_dones (
  id           TEXT PRIMARY KEY,
  title        TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
  usual_days   INTEGER NOT NULL DEFAULT 0 CHECK (usual_days BETWEEN 0 AND 3650),
  origin       TEXT NOT NULL,
  created_at   TEXT NOT NULL,
  updated_at   TEXT NOT NULL,
  deleted_at   TEXT
) STRICT;

CREATE TABLE last_done_events (
  id         TEXT PRIMARY KEY,
  item_id    TEXT NOT NULL REFERENCES last_dones(id),
  done_on    TEXT NOT NULL,
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  UNIQUE (item_id, done_on)
) STRICT;

CREATE TABLE moods (
  id         TEXT PRIMARY KEY,
  day        TEXT NOT NULL,
  halves     INTEGER NOT NULL CHECK (halves BETWEEN 2 AND 10),
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL
) STRICT;

CREATE TABLE goals (
  id         TEXT PRIMARY KEY,
  kind       TEXT NOT NULL CHECK (kind IN ('yearly', 'project')),
  title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
  year       INTEGER NOT NULL DEFAULT 0,
  note       TEXT NOT NULL DEFAULT '',
  loop       TEXT NOT NULL DEFAULT '[]',
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  deleted_at TEXT
) STRICT;

CREATE TABLE goal_steps (
  id         TEXT PRIMARY KEY,
  goal_id    TEXT NOT NULL REFERENCES goals(id),
  title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL,
  done_at    TEXT,
  deleted_at TEXT
) STRICT;

CREATE TABLE goal_entries (
  id         TEXT PRIMARY KEY,
  goal_id    TEXT NOT NULL REFERENCES goals(id),
  title      TEXT NOT NULL CHECK (length(title) BETWEEN 1 AND 500),
  day        TEXT NOT NULL,
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  deleted_at TEXT
) STRICT;

CREATE TABLE checkins (
  month      TEXT PRIMARY KEY,
  note       TEXT NOT NULL,
  origin     TEXT NOT NULL,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
) STRICT;

CREATE TABLE model_calls (
  id                TEXT PRIMARY KEY,
  purpose           TEXT NOT NULL,
  model             TEXT NOT NULL,
  cost_usd          REAL NOT NULL,
  prompt_tokens     INTEGER NOT NULL,
  completion_tokens INTEGER NOT NULL,
  origin            TEXT NOT NULL,
  created_at        TEXT NOT NULL
) STRICT;

CREATE INDEX moods_day ON moods (day);
CREATE INDEX model_calls_at ON model_calls (created_at);
