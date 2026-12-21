-- 001_init.sql: the first tables for Awoofle.
--
-- How to run: paste this whole file into Neon's SQL Editor and run it once.
-- Never edit this file after it has been run. Later changes go in a new
-- numbered file (002_...sql), so the database can always be rebuilt from
-- scratch by running the files in order.
--
-- Everything is inside one transaction: if any statement fails, nothing is
-- created, so a half-finished run never leaves some tables behind.

BEGIN;

-- Accounts
CREATE TABLE users (
  id            bigserial PRIMARY KEY,
  email         text NOT NULL UNIQUE,        -- stored lowercased, so "A@x.com" and "a@x.com" are one account
  username      text NOT NULL UNIQUE,
  password_hash text NOT NULL,               -- bcrypt, never the password itself
  created_at    timestamptz NOT NULL DEFAULT now()
);

-- Logged-in sessions. We store a SHA-256 hash of the cookie's token, never
-- the token itself: if someone reads the database, they still can't log in.
CREATE TABLE sessions (
  token_hash bytea PRIMARY KEY,
  user_id    bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  created_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL
);

-- Posts: one row per dog. Nobody edits a post; everything people add to it
-- goes in contributions below.
CREATE TABLE posts (
  id          bigserial PRIMARY KEY,
  user_id     bigint NOT NULL REFERENCES users(id),
  lat         double precision NOT NULL,     -- current location
  lng         double precision NOT NULL,
  cell        text NOT NULL,                 -- grid square key, for "Is this the same dog?"
  area        text NOT NULL,                 -- "near Central Park", from Nominatim
  merged_into bigint REFERENCES posts(id),   -- set when this post was merged as a duplicate
  created_at  timestamptz NOT NULL DEFAULT now()
);
-- A hash index, because we only ever look up exact cell keys ("which posts
-- are in this square?"), never ranges. This is the hash map from the
-- README, kept in the database because Vercel forgets everything between
-- requests.
CREATE INDEX posts_cell_idx ON posts USING hash (cell);

-- Everything users add to a post
CREATE TABLE contributions (
  id         bigserial PRIMARY KEY,
  post_id    bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  user_id    bigint NOT NULL REFERENCES users(id),
  kind       text NOT NULL CHECK (kind IN
               ('nickname', 'breed', 'location', 'notes', 'tendency', 'comment', 'photo', 'video')),
  body       text,                           -- the text (nickname, comment, ...)
  lat        double precision,               -- only for 'location'
  lng        double precision,
  media_key  text,                           -- R2 file name, only for 'photo' / 'video'
  is_first   boolean NOT NULL DEFAULT false, -- the poster's original nickname
  created_at timestamptz NOT NULL DEFAULT now()
);
-- A post page loads one post's contributions, grouped by kind.
CREATE INDEX contributions_post_idx ON contributions (post_id, kind);

-- Likes (+1) and dislikes (-1), on a post or on a contribution.
-- The UNIQUE rules make "one vote per user" a database rule, not just
-- something the Go code has to remember. They also help when merging
-- duplicate posts: moving a vote that would give someone two votes on the
-- same post fails, so the merge keeps just one.
CREATE TABLE votes (
  user_id         bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  post_id         bigint REFERENCES posts(id) ON DELETE CASCADE,
  contribution_id bigint REFERENCES contributions(id) ON DELETE CASCADE,
  value           smallint NOT NULL CHECK (value IN (-1, 1)),
  created_at      timestamptz NOT NULL DEFAULT now(),
  CHECK (num_nonnulls(post_id, contribution_id) = 1),  -- exactly one target
  UNIQUE (user_id, post_id),                           -- one vote per user per post
  UNIQUE (user_id, contribution_id)                    -- one vote per user per contribution
);
CREATE INDEX votes_post_idx ON votes (post_id);
CREATE INDEX votes_contribution_idx ON votes (contribution_id);

-- "Same dog as..." / "Not the same dog" votes
CREATE TABLE duplicate_votes (
  user_id      bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  post_id      bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,  -- the newer post
  duplicate_of bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,  -- the older post
  same         boolean NOT NULL,              -- true = "Same dog", false = "Not the same dog"
  created_at   timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, post_id, duplicate_of)
);

COMMIT;
