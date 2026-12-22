# Awoofle Plan: Phase 3 (Posts)

The step-by-step plan for Phase 3 of [ROADMAP.md](ROADMAP.md). At the end of Phase 3, logged-in people can post a dog with a nickname, a place on the map, photos, videos and notes, and everyone can see it in the feed and on its own page.

Not in this phase: the big map with all the pins (Phase 4), comments, votes and adding things to someone's post (Phase 5), and "Is this the same dog?" and the **Best** tab (Phase 6). The feed is sorted by newest until then.

Phases 1 (project setup) and 2 (accounts) are done. Their steps are in this file's git history. Only videos are left in Phase 3, so the plan for [Phase 4, the map](#phase-4-the-map), is here too.

## What we decided

| Question | Decision |
|---|---|
| Picking the location | On a map in the "New post" form. This part of Phase 4 moves here, because every post needs a location |
| How exact it is | Rounded to about 100 m before it's saved. The location is meant to be rough, and an exact spot could help someone who wants to hurt the dog |
| Where the map opens | Tbilisi, with a **Use my location** button |
| What the poster writes | Everything is saved as **contributions**, the nickname and location too, so all of it can be voted on later. The nickname gets `is_first` |
| Posting twice by accident | The form has a random id, and the database keeps one post per id |
| How much one person can post | 20 posts a day |

The limits on what people can type and add:

| Field | Limit |
|---|---|
| Nickname (required) | 1–40 characters, any alphabet |
| Name of the place | 60 characters |
| Breed | 60 characters |
| Ear tag | one of 7 colors, or no tag |
| Tendencies | up to 10, 80 characters each |
| Notes | 2000 characters |
| Photos and videos | 6 files together. Photos are shrunk to 1600 pixels; videos up to 30 seconds and 50 MB |

### Waiting for the group's answers

The design brief asks the group about these. Until there are answers, we use the simplest thing that's easy to change later:

| Question in the brief | For now |
|---|---|
| 1 and 3. Getting around, and the header when logged in | A menu that drops down from three bars, with **Feed**, **Map**, **Ear tags** and **Log in**, or your username and **Log out**. Visitors also get a **Sign up** button in the header. **New post** is a big button on the feed |
| 2. Feed and map together or separate | Separate pages |
| 4. A post without a photo | A plain cream box that says "No photo yet" |
| 5. The font for long text | The device's normal font for notes, Sniglet for everything else |

## New files

```
├── db/migrations/
│   └── 003_posts.sql         the form id, and an index for the daily limit
├── pkg/
│   ├── grid/                 which ~500 m square a place is in, and the 8 around it
│   ├── geocode/              turns a place into an area name ("Vake")
│   ├── posts/                creating and reading posts
│   ├── pages/post.html       one dog's page, at /post/?id=12
│   └── router/
│       ├── uploads.go        hands out upload links
│       ├── posts.go          the post routes
│       └── pages.go          sends the dog's page
├── new/index.html            the "New post" form, at /new/
├── feed/index.html           the list of posts, at /feed/
├── css/, js/                 their styles and scripts
└── lib/leaflet/              the map library, version 1.9.4
```

> ⚠️ Don't call the folder for other people's code `vendor/`. Go gives that name a special meaning and would stop building.

## Step 1: Database and grid

- [x] Write `db/migrations/003_posts.sql` and run it in Neon:

  ```sql
  BEGIN;

  -- The random id of the "New post" form that made this post. Sending the
  -- same form twice (a double tap, a bad connection) can't make two posts.
  ALTER TABLE posts ADD COLUMN form_id uuid NOT NULL;
  ALTER TABLE posts ADD CONSTRAINT posts_form_id_key UNIQUE (user_id, form_id);

  -- For counting how much a user posted today.
  CREATE INDEX posts_user_idx ON posts (user_id, created_at);

  COMMIT;
  ```

- [x] `pkg/grid`: turns a latitude and longitude into the key of its square, like `"9270:37293"`, and lists the keys of the 8 squares around it. Phase 6 uses it for "Is this the same dog?", but every post has to be saved with its key from the start.
- [x] Tests: nearby places share a square or are neighbors, places 2 km apart never are, and squares are about 500 m wide in Tbilisi, on the equator and in Norway.

**Done when:** the tests pass and the new column shows up in Neon.

How the squares work: a row is 0.0045° of latitude, which is 500 m everywhere. A degree of **longitude** gets shorter towards the poles (about 111 km on the equator, 83 km in Tbilisi), so each row has its own column width. That's why the squares above and below can't be found by adding 1 to the key: the column has to be worked out again for each row.

## Step 2: Photo uploads

- [x] `POST /api/uploads` (logged in only): takes the file's type and size, checks the limits, and answers with an upload link. The exact size is part of the link, so nobody can ask for 1 MB and send 1 GB. (Checked: R2 refuses a different size or type.)
- [x] New files go to `tmp/<user id>/<random name>`. Making the post copies them to `media/` (Step 3). This solves three things:
  - Files that were picked but never posted don't pile up.
  - Nobody can attach someone else's upload.
  - An upload link works for 10 minutes and can be used again, so without the copy people could swap a photo after posting it.
- [x] In Cloudflare: add a **lifecycle rule** to the bucket that deletes everything under `tmp/` after 1 day.
- [x] `js/upload.js`: shrinks the photo to 1600 pixels, saves it as JPEG and uploads it with a progress bar. Saving it again also removes the hidden GPS location that phones put in photos.
- [x] Remove the old test route (`cmd/dev/uploadtest.go`).

**Done when:** a phone photo with GPS data uploads, and the file in R2 has none.

## Step 3: Creating and reading posts

| Route | Who | What it does |
|---|---|---|
| `POST /api/posts` | logged in | Makes a post and answers with its id |
| `GET /api/posts` | everyone | The 20 newest posts. `?before=<id>` gets the next 20 |
| `GET /api/posts/{id}` | everyone | One post with everything in it |

- [x] `pkg/posts`: checks the limits above, then saves the post and its contributions in **one transaction**, so there's never half a post.
- [x] Before saving, check that each file is there and belongs to the poster, then have R2 copy it from `tmp/` to `media/<random name>`.
- [x] The same `form_id` a second time answers with the post that already exists.
- [x] `pkg/geocode`: gets the name of the nearest bigger street from Nominatim, or of the neighborhood if there is none, once, when the post is made. Posters can write the name of the place themselves, because the map doesn't know everything: it has no name for the path around Turtle Lake. Then Nominatim isn't asked at all. If it doesn't answer in 5 seconds, say "try again"; the form keeps what was typed.
- [x] Posts that were merged into another one (`merged_into`) don't show up in the list.

**Done when:** a post made with `curl.exe` comes back from both `GET` routes with the right title, like "Buddy near Vake".

### The map services' rules

The map pictures and Nominatim are free because volunteers pay for them, and they block sites that break their rules. Read them before changing this code: [Nominatim's usage policy](https://operations.osmfoundation.org/policies/nominatim/) and the [tile usage policy](https://operations.osmfoundation.org/policies/tiles/).

- **Nominatim:** at most **1 request per second for the whole site**, not per visitor. Say who we are in the `User-Agent` (`Awoofle (+https://awoofle.vercel.app)`). Save the results. Never use it for suggestions while someone types.
- **Both:** show "© OpenStreetMap contributors" on the map where everyone can see it, and be able to switch to another service quickly. So Nominatim's address is a setting, `GEOCODER_URL`.
- **Map pictures:** only load what the visitor is looking at, never in advance.

## Step 4: The "New post" page

- [x] `/new/`: the nickname and the map come first because they're required, then photos, breed, tendencies and notes.
- [x] The map: tap to place the pin, tap again to move it. **Use my location** asks the browser and moves the map there.
- [x] Two buttons for photos: **Take a photo**, which opens the camera on a phone, and **Choose files**. Uploading starts right away, with a preview, a progress bar and a way to remove the photo.
- [x] The **Post** button waits until the uploads are done, and turns off after the first tap.
- [x] Visitors who aren't logged in go to `/login/`, and come back here afterwards.

**Done when:** you can post a dog with a photo from a phone-sized window.

## Step 5: The post page and the feed

- [x] `/post/?id=12`: the title, photos, nickname with its **first** badge, breed, tendencies, notes, a small map, who posted it and when.
- [x] After posting, go to the new post's page.
- [x] `/feed/`: cards with a photo and the title, newest first, with a **Show more** button.
- [x] A **Feed** link in the header's menu, and a big **New post** button on the feed.
- [x] A clear message for a post that doesn't exist, and for a feed with no posts yet.
- [x] Put what people wrote on the page only with `textContent`, never `innerHTML`. Otherwise a "nickname" with code in it would run in every visitor's browser.

**Done when:** everything works by clicking, on a computer and on a phone-sized window.

## Extra: ear tags

Street dogs in Georgia get a colored tag in their ear when they're vaccinated and neutered. A post can say which color the dog has, or that it has none.

- [x] Write `db/migrations/004_ear_tags.sql` and run it in Neon, **before** pushing the code that needs it.
- [x] The colors are in `pkg/posts/form.go`, `js/ear-tags.js` and `css/ear-tags.css`. To add one, add it in all three.
- [x] A choice in the "New post" form, and a part on the dog's page.
- [x] `/ear-tags/` explains the tags, with sources, and says what we don't know. The menu, the form and the dog's page link to it.

There is no official list of what the colors mean. Yellow is the city's usual one. Green with `MG` and a number is from the charity [Mayhew Georgia](https://georgia.themayhew.org/how-we-help/): those dogs are also vaccinated against four common dog diseases, including distemper and parvo. People also say that green means friendly and red means careful, but others say the color only shows who tagged the dog and when. So the site shows the color without a meaning.

## Extra: link previews

When someone shares a link to a dog, apps like Discord and WhatsApp show a card with its name, details and photo.

- [x] Go sends the page at `/post/` and fills in the tags that those apps read. Vercel keeps each page for 5 minutes, so a card can be that much behind.
- [x] The landing page, the feed and `/ear-tags/` have the same tags with a fixed text and the logo.
- [ ] After pushing, share a dog's link in Discord and check the card. Discord remembers old cards for a while; adding `&v=2` to the link makes it look again.

## Step 6: Videos

Videos come last, because they're the hardest part and the phase is useful without them.

- [ ] Check the length (30 seconds) and size (50 MB) before uploading, with a clear message.
- [ ] Allow MP4, WebM and MOV. Some iPhone videos don't play in every browser; show a download link when that happens.
- [ ] Say in the form that a video can contain the place where it was recorded. Unlike photos, we can't remove that in the browser.

**Done when:** a short video from a phone plays on the post page.

## Step 7: Put it online

- [x] Push to `main` and post a real dog from your phone.
- [ ] Check that `tmp/` empties itself after a day.

**Done when:** the dog is in the feed on https://awoofle.vercel.app.

> ⚠️ If `.env.local` has the same `DATABASE_URL` as Vercel, your computer and the live site share **one database**: posts made while testing show up on the live site.

## Phase 4: The map

At the end of Phase 4, everyone can see all the dogs on one big map and open a dog by its pin. Videos (Step 6 above) can come later; the map doesn't need them.

| Question | Decision |
|---|---|
| Where it is | Its own page, `/map/`, with **Map** in the menu under **Feed** |
| What it shows first | Tbilisi, like the "New post" form, with a **Use my location** button |
| Tapping a pin | Opens a small card with the photo and the title. Tapping the card opens the dog's page. Going there right away would be annoying on phones, where it's easy to tap the wrong pin |
| Pins close together | One round pin with a number, like "5". Tapping it zooms in |
| Several dogs at the same spot | One card that lists all of them. This will happen: locations are rounded to about 100 m, so two dogs in one street often get exactly the same place, and one pin would hide the other |
| How many dogs | The newest 1000 |
| A list next to the map | Not yet. It comes with the **Best** and **Newest** tabs in Phase 6 |

There's no database change in this phase, and no new library.

### How the grouping works

This is a **grid + hash map** again, like the one for "Is this the same dog?", but with squares on the **map picture** and not on the ground. The code is in `js/groups.js`:

1. Divide the map picture into squares of 50 pixels. A hash map, a JavaScript `Map`, remembers which groups are in which square.
2. Go through the dogs one by one. Look for a group within 50 pixels, in the dog's own square and the 8 around it.
3. If there is one, the dog joins it. If not, it starts a new group at its own place.

Looking in the 8 squares around it matters: two dogs can be right next to each other, but on two sides of a square's edge. It also means that two pins are never closer than 50 pixels, so no pin hides another.

Each dog only looks at 9 squares, and only a few groups fit in a square, so this takes **O(n)** time. Comparing every dog with every group would be O(n²). Measured on the PC, with dogs spread out over a big map:

| Dogs | With the grid | Comparing everything |
|---|---|---|
| 1,000 | 1.5 ms | 12 ms |
| 10,000 | 17 ms | 960 ms |
| 40,000 | 86 ms | 15,600 ms |

It runs again after zooming, because the dogs are then further apart in the picture, so the groups split up. The squares are fixed to the map and not to the edge of the screen. Otherwise the groups would change while you drag the map.

There is a ready-made library for this (Leaflet.markercluster), but ours is short, and it's good to show in the presentation.

### Step 1: Send the pins

- [x] `GET /api/pins`, for everyone: the id, title, place, first photo and date of the newest 1000 dogs. Merged posts are left out, like in the feed.
- [x] It sends all of them at once, not only the ones on the screen. 1000 dogs are about 250 KB before compression, and then dragging the map never has to wait. The ground grid from Phase 3 doesn't help here: a map of the whole city covers thousands of its squares.
- [x] Tests: the newest come first, there are never more than 1000, and merged posts are missing.

**Done when:** `/api/pins` shows Leonard with his place.

### Step 2: The map page

- [x] `/map/`: the map fills the screen under the header. It uses `js/map.js`, so it has the same pictures and credits as the other maps.
- [x] A pin for every dog, and the card. The photo in a card only loads when the card opens.
- [x] Put what people wrote on the page only with `textContent`, never `innerHTML`. Leaflet's cards take HTML by default, so give them an element and not a text.
- [x] Clear messages for no dogs yet and for no internet.

**Done when:** you can open Leonard from the map, on a computer and on a phone-sized window.

### Step 3: Groups

- [x] Group the pins as described above, in its own file, `js/groups.js`.
- [x] Tapping a group zooms in on it. If its dogs are at the same spot, or the map can't zoom in any further, show the list instead.
- [x] Try it with 1000 made-up dogs on a throwaway database: dragging and zooming have to stay smooth.
- [x] Only show the pins on the screen and a bit around it. With 1000 dogs on a slow phone, zooming in paused for up to 350 ms before that, and 42 ms after.

**Done when:** 1000 dogs are easy to look through, and no dog is hidden behind another.

### Step 4: Connect it to the other pages

- [x] **Map** in the menu of every page. Do this after the link previews are pushed, because both change the same pages.
- [x] Keep the place and zoom in the address, like `/map/#15/41.711/44.8`. Then the Back button returns to where you were, and you can share a part of the map.
- [x] **See it on the big map** under the small map on a dog's page.
- [x] Vercel's visitor counter gets the address without the place. After **Use my location**, the place is where the visitor is.

**Done when:** you can go from the map to a dog and back without losing your place.

### Step 5: Put it online

- [ ] Push to `main` and try it on your phone.
- [ ] Check that dragging the map with one finger works, and that you can still reach the menu.

## Settings (environment variables)

Real values go in Vercel's **Settings → Environment Variables** and in your own `.env.local`. Never commit them. `.env.example` lists just the names:

```
DATABASE_URL=            # added by the Neon integration (use the pooled one)
R2_ACCOUNT_ID=
R2_ACCESS_KEY_ID=
R2_SECRET_ACCESS_KEY=
R2_BUCKET=awoofle
R2_PUBLIC_URL=           # the bucket's r2.dev address
GEOCODER_URL=            # new, and can stay empty: the public Nominatim is used then
```

## The R2 bucket's settings

These live in Cloudflare, not in our code, so they're written down here in case the bucket ever has to be made again:
- **Name:** `awoofle`, with its public **r2.dev** address turned on. Cloudflare limits how fast that address serves files; a custom domain can replace it later.
- **API token:** *Object Read & Write*, on that bucket only.
- **Lifecycle rule** (new in Step 2): delete everything under `tmp/` after 1 day.
- **CORS policy**, so browsers on our site may upload to it:

  ```json
  [
    {
      "AllowedOrigins": ["http://localhost:3000", "https://awoofle.vercel.app"],
      "AllowedMethods": ["PUT"],
      "AllowedHeaders": ["Content-Type"],
      "MaxAgeSeconds": 3600
    }
  ]
  ```

## Vercel Hobby limits that matter

- **Deploys:** at most 100 per day, 100 per hour and 60 per 5 minutes, one building at a time. A build can take at most 45 minutes.
- **Request size:** 4.5 MB per request and per response. That's why uploads go straight to R2.
- **Function time:** up to 300 seconds per request, but our router gives up after 10.
- **Logs:** runtime logs (what the Go code prints) are kept for **1 hour** only, so check them soon after something breaks.

## Open questions for later phases

- **⏳ Forgotten passwords and real emails:** both need an email-sending service. Until then, a forgotten password means a new account, or changing the hash by hand in Neon.
- **⏳ Password guessing:** nothing stops someone from trying many passwords on one account, except that bcrypt makes each try slow. Before sharing the site widely, limit the tries, either in Vercel's firewall (check what the free plan allows) or by counting them in the database.
- **⏳ Bad photos:** once anyone can upload, someone can upload something awful, and hiding by votes only comes in Phase 6. Until then, deleting a post by hand in Neon is the only way.
- **Deleting an account:** the database refuses to delete a user who has posts or contributions. Decide what should happen to those first.
- **Location contributions:** when a different `location` contribution becomes the best-scored one, should the post's `lat`, `lng`, `cell` and `area` follow it? Then the pin and title move too. Decide in Phase 6.
- **Vote counts:** to start, count likes and dislikes with a query each time. If pages get slow, keep running totals on `posts` and `contributions` instead.
