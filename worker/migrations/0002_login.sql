-- The hosted copy's one-password login (decision 63). The board has none of this.

-- Only a digest of each token is kept, so a copy of the database signs nobody in.
CREATE TABLE sessions (
  token_hash TEXT PRIMARY KEY,
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL
) STRICT;

-- Tries at the password, counted per address and for everyone together.
CREATE TABLE login_attempts (
  key        TEXT PRIMARY KEY,
  started_at TEXT NOT NULL,
  tries      INTEGER NOT NULL
) STRICT;
