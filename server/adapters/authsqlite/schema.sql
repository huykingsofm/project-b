-- The accounts of the auth service (plan/en/accounts.md). The id of an account is the ID of its
-- player, never given twice (AUTOINCREMENT), for both kinds.
CREATE TABLE accounts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  kind TEXT NOT NULL CHECK (kind IN ('guest', 'temporary')),
  name TEXT NOT NULL DEFAULT '',
  -- the SHA-256 of the token of a guest; none for a temporary account
  token_hash BLOB UNIQUE,
  created_at_unix_milliseconds INTEGER NOT NULL
);

-- The character that each account plays, written once the game made it.
CREATE TABLE account_characters (
  account_id INTEGER PRIMARY KEY REFERENCES accounts (id) ON DELETE CASCADE,
  character_id INTEGER NOT NULL UNIQUE
);
