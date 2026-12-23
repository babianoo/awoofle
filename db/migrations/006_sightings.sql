-- 006_sightings.sql: remembers on which days people saw a dog.
--
-- How to run: paste this whole file into Neon's SQL Editor and run it once,
-- after 005_locations.sql and BEFORE the new version of the site is online:
-- the new version asks for this table on almost every page. Never edit this
-- file after it has been run; later changes go in a new numbered file.
--
-- Everything is inside one transaction: if any statement fails, nothing
-- changes.

BEGIN;

-- One row means "this person saw this dog on this day". There is no place and
-- no time on purpose: where a dog was just now is exactly what someone who
-- wants to hurt it would like to know.
--
-- The PRIMARY KEY makes tapping twice count once. It starts with the post, so
-- it also finds a dog's last day quickly.
CREATE TABLE sightings (
  post_id bigint NOT NULL REFERENCES posts(id) ON DELETE CASCADE,
  user_id bigint NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  day     date NOT NULL,                     -- in Tbilisi
  PRIMARY KEY (post_id, day, user_id)
);
-- For counting how many dogs someone saw today.
CREATE INDEX sightings_user_idx ON sightings (user_id, day);

COMMIT;
