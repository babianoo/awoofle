-- 002_accounts.sql: database rules for signing up and logging in.
--
-- How to run: paste this whole file into Neon's SQL Editor and run it once,
-- after 001_init.sql. Never edit this file after it has been run; later
-- changes go in a new numbered file.
--
-- Everything is inside one transaction: if any statement fails, nothing
-- changes.

BEGIN;

-- "Saba" and "saba" are the same username, so nobody can pose as someone
-- else by changing a letter's case. The name is still stored the way it was
-- typed; only the comparison is in lowercase. Looking a user up must use
-- lower(username) too, or Postgres can't use this index.
CREATE UNIQUE INDEX users_username_lower_idx ON users (lower(username));

-- The old rule from 001, which saw "Saba" and "saba" as different names.
-- The index above covers everything it did.
ALTER TABLE users DROP CONSTRAINT users_username_key;

-- 001 says emails are stored lowercased. Make that a database rule, so a
-- mistake in the Go code can't create two accounts for one email.
ALTER TABLE users ADD CONSTRAINT users_email_lower CHECK (email = lower(email));

-- Logging in deletes that user's expired sessions, because the free plan
-- has no background jobs to do it. This finds them without reading the
-- whole table.
CREATE INDEX sessions_user_idx ON sessions (user_id);

COMMIT;
