# Awoofle Roadmap

A short plan for getting Awoofle from a landing page to a working app on the free Vercel plan. Each phase builds on the one before it.

> **The project is finished, and the site is offline since December 2026.** What's still open below stays open. [PLAN.md](PLAN.md#bringing-it-back) says what was deleted and how to bring the site back.

> Built with Opus 5.5 Medium with the prompts:

> Can you build a small roadplan using @README.md
> Leave the undecided things, like the tech stack, marked.

> Later revised with Opus 5.5 High in a step-by-step conversation that went through and decided each undecided item.

Items marked ❓ **Undecided** still need a decision. Items marked ✅ **Decided** have one. Items marked ⏳ **Revisit later** will probably be needed; decide when we build that part. Items marked 💡 **Optional** are nice-to-haves.

## Phase 0: Landing page (done)
- [x] Logo and exported sizes
- [x] `index.html` with sticky header, Sign up / Log in buttons and a second section

## Phase 1: Project setup (done)
- [x] ✅ **Decided:** no framework. Plain HTML/CSS/JS pages (the landing page stays as it is) and a **Go** backend that runs as Vercel server functions in `/api`
- [x] Deploy to Vercel from the GitHub repo
- [x] ✅ **Decided:** database, **Neon** (free Postgres). Connect it through Vercel's storage marketplace; the Go code talks to it directly. A database file won't work, because Vercel deletes files the app writes
- [x] ✅ **Decided:** photo and video storage, **Cloudflare R2**. The Go backend makes one-time upload links with Go's S3 tools. Turn on CORS in R2 so the browser is allowed to upload to it
- [x] Write the database tables: `users`, `sessions`, `posts`, `contributions`, `votes` (likes and dislikes), `duplicate_votes`

## Phase 2: Accounts
- [x] ✅ **Decided:** our own login system in Go. Passwords hashed with bcrypt; after logging in, a random session token is saved in a `sessions` table and in a browser cookie
- [x] Sign up and log in with email/username. ✅ **Decided:** usernames ignore upper/lowercase, one box takes either the email or the username, and a login lasts 30 days
- [ ] ⏳ **Revisit later:** checking that emails are real, and "forgot password". Both need an email-sending service
- [x] Only logged-in users can post, add contributions or vote (`requireUser` in `pkg/router`)

## Phase 3: Posts
- [x] "New post" form: nickname and rough location (both required; the location is needed for the "Is this the same dog?" check), breed, tendencies, photo/video, notes
- [x] ✅ **Decided:** pick the rough location by clicking on a map (Leaflet) in the "New post" form. Moved here from Phase 4, because every post needs a location
- [x] ✅ **Decided:** post title is **nickname + area** ("Buddy near Central Park"). The area name comes from the map pin through OpenStreetMap's free lookup service (Nominatim), looked up once when the post is created. The nickname the poster picked is marked **"first"**
- [x] Upload photos/videos from the browser straight to R2, using a one-time upload link from the Go backend (the free plan can't take big files through the server). The page's code uses the link in the background; the user never sees it
- [x] Upload UX: show a preview and a progress bar, start uploading as soon as a file is picked, let phones open the camera directly, shrink photos in the browser first, and limit videos (e.g. 30 seconds / 50 MB) with a clear message
- [x] ✅ **Decided:** guard against accidental double-posts. Disable the Post button after the first tap, and give each "New post" form a random id (an idempotency key) so the server keeps only one post per id
- [x] Post page that shows all of a post's information
- [x] Feed page that lists posts
- [x] Videos (30 seconds / 50 MB). They came after Phase 6, because the ranking matters more

## Phase 4: Map (done)
- [x] Map with **Leaflet** + **OpenStreetMap** (free, no API key)
- [x] Pin for each post; clicking a pin opens a small card, and clicking the card opens the post. Pins that are close together share one round pin with a number

## Phase 5: Comments and likes (done)
- [x] Comments under each post (they act as its description)
- [x] Like or dislike posts and contributions, one vote per user (it can be changed or taken back)

## Phase 6: Ranking and user moderation
- [x] ✅ **Decided:** duplicate posts (different users posting the same dog) are handled the two ways below
- [x] "Is this the same dog?" step in the "New post" form: after the pin is placed, show the posts within 300 m. "Yes" adds the user's photo, notes and nickname to that post as contributions; "No" creates the post. Find nearby posts with a **grid + hash map** (Phase 3 already saves each post's square): split the map into ~500 m squares, give each post the key of its square, and only check the user's square and the 8 around it
- [x] "Same dog as…" votes: at 3 votes the newer post is merged into the older one (comments, photos and votes move over, one vote per user, and the old link redirects). A "Not the same dog" vote cancels one "same dog" vote
- [x] ✅ **Decided:** nobody edits a post. Users add **contributions** to it (comments, nicknames, location, breed, tendencies, photos, notes), and each contribution can be liked or disliked. For one-value parts (nickname, breed, location, notes) the post shows the best-scored one, even at 0 votes; list parts (comments, tendencies, photos) are sorted by score. A contribution is hidden once it has more dislikes than likes and is **older than 3 days** or has at least 3 dislikes, so new ones get a chance to be seen first; the side panel with all the votes still shows it
- [x] ✅ **Decided:** contributions are sorted by the **Wilson score**: from likes and dislikes, how sure we can be that most people like it. Ties go to the one with fewer dislikes, then to the earliest. The "first" nickname stays in the title until another one scores higher and has at least 3 likes
- [x] ✅ **Decided:** posts in the feed and the map's list are sorted by the **Wilson score** too (**Best**), with a **Newest** tab that sorts them by date for recent sightings
- [x] Rank posts and contributions by that score, so each post shows its best-rated contributions and the feed shows the best posts first
- [x] Sort the feed and the map's list by that score, with **Best** / **Newest** tabs

## Phase 7: Polish and presentation
- [ ] Works on phones
- [ ] ✅ **Decided:** no sample posts for the demo. The group posts real dogs, with photos we took ourselves during the week
- [ ] 💡 **Optional:** "Seen together" links between posts, so a group of dogs shows up as a group ("Usually with: Buddy, Rex, Luna")
- [x] Explain the data structures and the ranking algorithm in the presentation
