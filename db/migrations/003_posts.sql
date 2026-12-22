-- 003_posts.sql: what making a post needs.
--
-- How to run: paste this whole file into Neon's SQL Editor and run it once,
-- after 002_accounts.sql. Never edit this file after it has been run; later
-- changes go in a new numbered file.
--
-- Everything is inside one transaction: if any statement fails, nothing
-- changes.

BEGIN;

-- The random id of the "New post" form that made this post. The page makes
-- one id per form, so sending the same form twice (a double tap, or trying
-- again on a bad connection) can't make two posts.
--
-- NOT NULL only works because there are no posts yet: old ones would have
-- nothing to put here.
ALTER TABLE posts ADD COLUMN form_id uuid NOT NULL;
ALTER TABLE posts ADD CONSTRAINT posts_form_id_key UNIQUE (user_id, form_id);

-- For counting how many posts a user made today, without reading them all.
CREATE INDEX posts_user_idx ON posts (user_id, created_at);

COMMIT;
