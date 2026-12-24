# Awoofle Plan: Phase 6 (Ranking and duplicate dogs)

> **The project is finished, and the site is offline since December 2026.** Steps that are still open below stay open: nobody is working on them anymore.

## Bringing it back

| Service | Now |
|---|---|
| Vercel | The project is **paused**, not deleted. The site answers with a 503 error, and pushes don't deploy |
| Neon | The database is deleted, with all accounts, dogs, comments and votes |
| Cloudflare R2 | The bucket is deleted, with all photos and videos, and so is its API token |

Resuming the Vercel project alone only brings back the pages that need no data, like the landing page and `/help/`. For everything else:

1. Make a new Neon database, and run all files in `db/migrations/` in its SQL editor, in the order of their numbers.
2. Make a new R2 bucket and API token, with [the settings below](#the-r2-buckets-settings).
3. Put the new values in Vercel and in `.env.local`, see [Settings](#settings-environment-variables). The old ones don't work anymore.
4. In Vercel, open **Settings → General → Pause Project** and click **Resume Project**, then deploy again, so that it uses the new values.
5. Check the facts on `/help/` again, because the law changes in steps in early 2027.

## About this plan

The step-by-step plan for Phase 6 of [ROADMAP.md](ROADMAP.md). At the end of Phase 6, the votes decide what everyone sees first, and the same dog posted twice becomes one post. This is the phase with the algorithms, so it's the one to show in the presentation.

Phases 1 to 5 are done, except for a few small things in [Left over from earlier phases](#left-over-from-earlier-phases). Their steps are in this file's git history.

Every step works on its own and can go online by itself, so it's fine to stop after any of them.

## What we decided

### Ranking

| Question | Decision |
|---|---|
| The score | The **Wilson score**, as explained in the README |
| Same score | Fewer dislikes first, then the oldest. Without the first rule, 0 likes and 5 dislikes would count the same as no votes at all: both score exactly 0 |
| Where the votes are | In a side panel, not on the dog's page itself. It opens with the votes on the dog and a list of categories, like **Photos**. Each category lists everything people suggested, with the votes and what's current. A back arrow returns to the list. Comments aren't in the panel: they keep their like and dislike buttons on the page |
| On the dog's page | Only the total of all votes on the dog and everything about it. Tapping it opens the panel. The feed shows the same total of likes |
| Nickname, breed, ear tag, notes | The page shows the best one. The others are in the panel |
| Tendencies, photos, comments | All of them, the best first. Comments with the same score show the newest first |
| The title | Uses the best nickname, but another one needs at least **3 likes** to replace the poster's. Otherwise one person with a second account could rename any dog. The poster's own one keeps its **first** badge |
| Cards for shared links | Keep using only what the poster wrote, the nickname too. Otherwise others could put a rude name on them |
| Hiding | ⚠️ **Changes the roadmap.** Hidden is what has more dislikes than likes, once it's older than 3 days or has at least 3 dislikes. The panel still shows it, at the bottom and with the reason. Hidden comments are behind a button under the other comments |
| The feed | Two tabs, **Best** and **Newest**. It opens on Best. Dogs with the same score show the newest first, so without votes the two look the same |

Why the hiding rule changes: the roadmap also hides everything that's older than 3 days and has **no likes**. While only a few people vote, that's almost everything, and Leonard would lose his photo and his ear tag after three days. The new rule only hides what people actually dislike. With 3 dislikes it's quick too, which helps against awful photos.

### Duplicate dogs

| Question | Decision |
|---|---|
| When posting | After placing the pin, the form shows the dogs within 300 m: "Is it one of these?" |
| If it is | What you typed is added to that dog, and you land on its page. What's already there is skipped |
| Later | On a dog's page, **Same dog as…** suggests one of the dogs within 300 m. Everyone then sees the suggestion on both pages and can vote **Same dog** or **Not the same dog**. With 3 more votes against it, it disappears |
| Merging | As soon as there are 3 more votes for "same" than for "not the same". The newer post is merged into the older one |
| What moves over | Photos, comments, nicknames and everything else, with their votes. If both have the same breed or nickname, their votes are added together. Nobody ends up with two votes on one thing |
| Old links | Lead to the older post, in the browser and in shared links |
| Someone voted on both | Their vote on the older post stays. Votes that would then be on their own dog, or on something they wrote, are left out |
| Undoing it | Not possible. That's why it takes 3 votes, and why a merge happens completely or not at all |

### Locations

| Question | Decision |
|---|---|
| Can others add a location | Yes: **Seen somewhere else**, with a map, like in the "New post" form |
| Does the pin move | Yes, to the best-scored location. The title, the big map and the search for dogs nearby follow. This answers the open question from Phase 3 |
| Which location can't be the pin | One with more dislikes than likes, right away and not after 3 days. The pin only moves when someone does something, so it would miss the moment when the 3 days are over. The poster's own one is always allowed, and can't be deleted |
| Cards for shared links | Keep the name of the poster's own place, like the nickname |

## The algorithms in this phase

| Algorithm | Where | How fast |
|---|---|---|
| **Wilson score** | Sorting everything on a dog's page, and the Best tab | O(1) for one score |
| **Heap** for the best 20 | The Best tab. Sorting all $n$ dogs to show 20 of them would be a waste. A heap that never holds more than $k$ dogs only throws out the worst one, again and again | O(n log k) and not O(n log n) |
| **Grid + hash map** | Finding dogs within 300 m. The square, about 500 m wide, was saved with every post since Phase 3 | 9 lookups, however many dogs there are |
| **Union-find** | Merging. If A is merged into B, and later B into C, then A has to lead to C. Each merge points everything straight to the last one (path compression), so an old link is always one step away | O(1) to follow a link |

## Step 1: The score

- [x] A new package, `pkg/rank`: the Wilson score, and which of two things comes first.
- [x] Tests with the README's table: 40 and 10 is 0.67, 3 and 0 is 0.44, 1 and 0 is 0.21. Also that 5 dislikes come after no votes.
- [x] `GET /api/posts/{id}` sends everything sorted, and says what's hidden.
- [x] The best nickname is used in the title, the feed and on the big map. Not in the cards for shared links.

**Done when:** a nickname with more votes takes over the title, and the old one keeps its **first** badge.

## Step 2: The dog's page

- [x] The side panel with the categories. The phone's Back button works in it too: from a category to the list, and from the list to the page.
- [x] The page shows the best nickname, breed, ear tag and notes, and all tendencies, photos and comments, sorted by score. The first photo you see is the best one.
- [x] After voting, the page changes when you close the panel, and not while you're still reading in it.
- [x] What you add yourself always shows right away, or has a **See it** button that opens its category.

**Done when:** a tendency with 3 dislikes is only in the panel, with the reason why.

## Step 3: Best and Newest

- [x] Only the votes on the dog itself count for Best, and not the total that the cards show. Otherwise a dog with many popular comments would beat one that people like more.
- [x] `GET /api/posts?sort=best`, with the heap. `&skip=20` gets the next 20.
- [x] The two tabs in the feed. The address says which one is open, so the Back button and shared links keep it.
- [x] Votes can change the order while someone is scrolling, so the page skips dogs that it already shows.
- [x] Measure it: the heap against sorting everything, with 1,000 and 100,000 made-up dogs. Put the numbers in the README.

**Done when:** a liked dog is above a newer one in Best, and below it in Newest.

## Step 4: Is this the same dog?

- [x] `GET /api/posts/near?lat=&lng=`: looks up the 9 squares, then keeps only what's really within 300 m, the nearest first. At most 12.
- [x] In the "New post" form, the dogs nearby show up under the map as soon as the pin is placed, with their photos.
- [x] **Yes, that's the dog** turns the form into adding: the nickname isn't required anymore, and the button says "Add to Leonard".
- [x] The backend adds all of it in one go and skips what's already there. The new location came with Step 6.

**Done when:** posting Leonard again adds a photo to the old Leonard, and there's still one Leonard on the map.

## Step 5: Merging

- [x] **Same dog as…** on a dog's page, with the dogs nearby to choose from.
- [x] The suggestion on both pages, with its two buttons and counts. One vote per person, which can be changed. The `duplicate_votes` table from Phase 1 is ready for it.
- [x] The merge, in **one transaction**, so a problem halfway leaves both posts as they were.
- [x] Old links lead to the older post, also for a post that was merged twice.
- [x] Tests on a throwaway database: the votes add up, nobody votes twice, only one nickname is "first", chains of merges, and two merges at the same moment.

**Done when:** three accounts can merge two Leonards, and every photo, comment and vote is still there once.

## Step 6: Locations

- [x] A small migration, `005_locations.sql`, that you run in Neon: each location also remembers the name of its place. Until now only the post knows it. For a location that came from a merged post, the name is on that old post: it has the same user and the same `created_at`. Also add an index on `duplicate_votes`, for finding the suggestions of one dog.
- [x] **Seen somewhere else** in the **Add something** form, with a map and the name of the place.
- [x] When the best location changes, the post's pin, square and place name change with it. That happens when someone votes, adds or deletes, so finding dogs nearby stays as fast as it is.
- [x] **Yes, that's the dog** in the "New post" form adds the location too, unless that spot is already there.
- [x] Run `005_locations.sql` in Neon, then push. If someone posted a dog in between, run it once more.

**Done when:** a location with a like moves Leonard's pin on the big map.

## Step 7: A list next to the map

- [x] A list of the dogs that are on the screen, with the same **Best** and **Newest** tabs. On phones it slides up from the bottom.
- [x] `GET /api/pins` also sends each dog's place under Best, so the page never has to sort or know the score.
- [x] Pointing at a dog in the list lights up its pin.

**Done when:** dragging the map changes the list.

## Step 8: Useful for the dogs

The site was mostly a social network for dogs. This makes it a record of each dog, so that people notice when one is gone.

- [x] **I saw this dog today** on a dog's page, and a **Not seen lately** tab in the feed for dogs that nobody saw for 14 days. Only the day is saved, never the place.
- [x] Other people only see the middle of a dog's grid square, about 500 m wide. The database keeps the 100 m, because "Is this the same dog?" needs it.
- [x] The page `/help/`: the law, what to do if a dog disappears, and how to take one in. Check its facts again when the law changes, and change the date at the bottom.
- [x] Run `006_sightings.sql` in Neon **before** pushing. The new version asks for that table on almost every page.

**Decided:** no reports of bites. A made-up one could kill a dog.

**Done when:** a dog that nobody saw for 2 weeks is on the list, and one tap takes it off.

## Step 9: Put it online

- [ ] Push to `main` after every step that's finished, and try it on your phone.
- [ ] Tell the people who helped with voting what changed.

**Done when:** the best nickname, the Best tab and "Is this the same dog?" work with real people.

## Left over from earlier phases

- [ ] **Votes and comments:** ask someone with their own account to like Leonard, comment on him and suggest a nickname. You can't vote on your own dog.
- [x] **Map:** try it on your phone. Dragging with one finger, opening a dog and going back, and the menu.
- [ ] **Uploads:** check in Cloudflare that `tmp/` empties itself after a day.
- [ ] **Link previews:** share a dog's link in Discord and check that the card says nothing about the dog, because only logged-in users can see dogs. Discord remembers old cards for a while; adding `&v=2` to the link makes it look again.
- [x] **Videos,** up to 30 seconds and 50 MB.
  - Check the length and size before uploading, with a clear message.
  - Allow MP4, WebM and MOV. Some iPhone videos don't play in every browser; a download link shows when that happens.
  - Phones save the exact place in a video. We thought we couldn't remove that in the browser, but for MP4 and MOV we can (`js/video.js`). WebM stays as it is, and a camera can put the place somewhere unusual, so the form still warns about it.
  - One video per person and dog, because one can be as big as a hundred photos and R2 has 10 GB for free.
- [x] **Videos on real phones:** one from an iPhone and one from a Samsung Note 9 both upload, and play on the Note 9 and in Firefox on Windows.
- [x] A dog without a photo shows the first frame of its best video in the feed, on the map and in "Is it one of these?".

## Waiting for the group's answers

The design brief asks the group about these. Until there are answers, we use the simplest thing that's easy to change later:

| Question in the brief | For now |
|---|---|
| 1 and 3. Getting around, and the header when logged in | A menu that drops down from three bars, with **Dogs**, **Map**, **Ear tags** and **Log in**, or your username and **Log out**. Visitors also get a **Sign up** button in the header. **New post** is a big button on the feed |
| 2. Feed and map together or separate | Separate pages |
| 4. A post without a photo | A plain cream box that says "No photo yet" |
| 5. The font for long text | The device's normal font for notes and comments, Sniglet for everything else |

## Good to know

The limits on what people can type and add:

| Field | Limit |
|---|---|
| Nickname | 1–40 characters, any alphabet |
| Name of the place | 60 characters |
| Breed | 60 characters |
| Ear tag | one of 7 colors, or no tag |
| Tendencies | 80 characters each, up to 10 in the "New post" form |
| Notes | 2000 characters |
| Comments | 1000 characters |
| Photos and videos | 6 per person and dog. Photos are shrunk to 1600 pixels |
| Videos | 1 of those 6, up to 30 seconds and 50 MB |

One person can post 20 dogs and add 100 other things a day.

> ⚠️ If `.env.local` has the same `DATABASE_URL` as Vercel, your computer and the live site share **one database**: posts, comments and votes made while testing show up on the live site.

> ⚠️ Don't call the folder for other people's code `vendor/`. Go gives that name a special meaning and would stop building.

- **Ear tag colors** are in `pkg/posts/form.go`, `js/ear-tags.js` and `css/ear-tags.css`. To add one, add it in all three. What we know about them, with sources, is on the page `/ear-tags/`. Never show a color as a sign of a friendly dog.
- **Photos** upload to `tmp/<user id>/` first, and are copied to `media/` when they become part of a dog. So photos that are never used delete themselves, nobody can use someone else's upload, and nobody can swap a photo later with an old upload link.

### The map services' rules

The map pictures and Nominatim are free because volunteers pay for them, and they block sites that break their rules. Read them before changing this code: [Nominatim's usage policy](https://operations.osmfoundation.org/policies/nominatim/) and the [tile usage policy](https://operations.osmfoundation.org/policies/tiles/).

- **Nominatim:** at most **1 request per second for the whole site**, not per visitor. Say who we are in the `User-Agent` (`Awoofle (+https://awoofle.vercel.app)`). Save the results. Never use it for suggestions while someone types.
- **Both:** show "© OpenStreetMap contributors" on the map where everyone can see it, and be able to switch to another service quickly. So Nominatim's address is a setting, `GEOCODER_URL`.
- **Map pictures:** only load what the visitor is looking at, never in advance.

## Settings (environment variables)

Real values go in Vercel's **Settings → Environment Variables** and in your own `.env.local`. Never commit them. `.env.example` lists just the names:

```
DATABASE_URL=            # added by the Neon integration (use the pooled one)
R2_ACCOUNT_ID=
R2_ACCESS_KEY_ID=
R2_SECRET_ACCESS_KEY=
R2_BUCKET=awoofle
R2_PUBLIC_URL=           # the bucket's r2.dev address
GEOCODER_URL=            # can stay empty: the public Nominatim is used then
```

## The R2 bucket's settings

The bucket is deleted. Its settings were in Cloudflare and not in our code, so they're written down here in case it ever has to be made again:
- **Name:** `awoofle`, with its public **r2.dev** address turned on. Cloudflare limits how fast that address serves files; a custom domain can replace it later.
- **API token:** *Object Read & Write*, on that bucket only.
- **Lifecycle rule**: delete everything under `tmp/` after 1 day.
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
- **⏳ Bad photos:** once anyone can upload, someone can upload something awful, and hiding by votes only comes in Phase 6. Until then, deleting it by hand is the only way: the post in Neon, and its photos in Cloudflare.
- **Deleting an account:** the database refuses to delete a user who has posts or contributions. Decide what should happen to those first.
- **Vote counts:** to start, count likes and dislikes with a query each time. If pages get slow, keep running totals on `posts` and `contributions` instead.
