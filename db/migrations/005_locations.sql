-- 005_locations.sql: lets people add other places where they saw a dog.
--
-- How to run: paste this whole file into Neon's SQL Editor and run it, after
-- 004_ear_tags.sql. Never edit this file after it has been run; later changes
-- go in a new numbered file.
--
-- Running this one twice is fine. If someone posts a dog after you ran it and
-- before the new version of the site is online, run it again: that dog's
-- location is the only thing it changes then.
--
-- Everything is inside one transaction: if any statement fails, nothing
-- changes.

BEGIN;

-- Until now a dog had one location, and only the post knew what people call
-- that place. With more than one, each location needs its own name. It goes in
-- the body, like the text of a nickname.
--
-- A location was always saved together with its post, so it has the same user
-- and the same created_at. That finds the right name also for a location that
-- came from a merged post: the old post still knows it.
--
-- is_first is what the poster's own nickname has too. It means that this
-- location came with the post and can't be deleted. One that came from a
-- merged post isn't the first one anymore.
UPDATE contributions
SET body = posts.area, is_first = (contributions.post_id = posts.id)
FROM posts
WHERE contributions.kind = 'location' AND contributions.body IS NULL
  AND contributions.user_id = posts.user_id AND contributions.created_at = posts.created_at;

-- For finding what people say about one dog on "Same dog as…". A dog can be on
-- either side of a pair, so both sides need one. The PRIMARY KEY from 001
-- starts with the user, so it can't help here.
CREATE INDEX IF NOT EXISTS duplicate_votes_post_idx ON duplicate_votes (post_id);
CREATE INDEX IF NOT EXISTS duplicate_votes_of_idx ON duplicate_votes (duplicate_of);

COMMIT;
