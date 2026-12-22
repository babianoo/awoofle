-- 004_ear_tags.sql: lets a post say which color of ear tag the dog has.
--
-- How to run: paste this whole file into Neon's SQL Editor and run it once,
-- after 003_posts.sql. Never edit this file after it has been run; later
-- changes go in a new numbered file.
--
-- Everything is inside one transaction: if any statement fails, nothing
-- changes.

BEGIN;

-- The ear tag is a contribution like the breed, so it can be voted on too.
-- Its body is a color, like 'yellow', or 'none' for a dog without a tag. The
-- list of colors is in pkg/posts/form.go and not here, so that adding a color
-- doesn't need another migration.
--
-- A rule can't be changed, only replaced. Postgres named the old one itself.
ALTER TABLE contributions DROP CONSTRAINT contributions_kind_check;
ALTER TABLE contributions ADD CONSTRAINT contributions_kind_check CHECK (kind IN
  ('nickname', 'breed', 'ear_tag', 'location', 'notes', 'tendency', 'comment', 'photo', 'video'));

COMMIT;
