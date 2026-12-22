# Awoofle Plan: Phase 5 (Comments, votes and additions)

The step-by-step plan for Phase 5 of [ROADMAP.md](ROADMAP.md). At the end of Phase 5, logged-in people can like and dislike dogs and everything written about them, comment, and add things to a dog that someone else posted, like a photo or another nickname.

Not in this phase: sorting by those votes, hiding bad additions and "Is this the same dog?" (Phase 6). Until then, comments show the newest first and everything else the oldest first.

Phases 1 to 4 are done, except for a few small things in [Left over from earlier phases](#left-over-from-earlier-phases). Their steps are in this file's git history.

## What we decided

| Question | Decision |
|---|---|
| What you can vote on | Dogs, and everything people wrote or added: nicknames, breeds, ear tags, tendencies, notes, photos and comments |
| Changing your mind | Tapping the other button changes your vote, tapping the same one again takes it back |
| Voting on your own things | Not possible. The Wilson score counts one like as real evidence, so liking your own nickname would put it above a new one from someone else |
| Who sees the votes | Everyone sees how many likes and dislikes there are. Nobody sees who voted |
| Visitors | They see everything. Tapping a vote or a comment button brings them to log in, and then back to the dog |
| Comments | Up to 1000 characters, the newest first. No replies to comments, so it stays simple |
| What you can add to someone's dog | A nickname, breed, ear tag, tendency, notes or photos. Not a location yet: that has an open question at the bottom of this file |
| Adding what's already there | "Mixed" and "mixed" are the same. Instead of adding it twice, say that it's already there and can be liked |
| Deleting | You can delete what you added yourself, like a comment with a mistake or a photo with a person on it. The poster's own nickname and location stay, because the title and the map need them |
| Several nicknames or breeds | All of them show, the poster's first. In Phase 6 the best one wins |
| How much one person can add | 100 things a day, comments included, and 6 photos per dog |

Deleting a **whole post** isn't in this plan, because the "Deleting posts" session is about that. Whichever comes second has to look at the first: both delete photos from R2.

There's **no database change** in this phase. The `votes` table from Phase 1 already makes sure that nobody votes twice: `UNIQUE (user_id, contribution_id)` is a rule in the database, and not just something the Go code has to remember.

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
| Photos | 6 per person and dog, shrunk to 1600 pixels |

## The routes

| Route | Who | What it does |
|---|---|---|
| `PUT /api/posts/{id}/vote` | logged in | Votes on a dog: `1` likes, `-1` dislikes, `0` takes the vote back. Answers with the new counts |
| `PUT /api/contributions/{id}/vote` | logged in | The same for one addition or comment |
| `POST /api/posts/{id}/contributions` | logged in | Adds something to a dog, or comments on it |
| `DELETE /api/contributions/{id}` | who added it | Deletes it, with its votes and its photo |
| `GET /api/posts/{id}` | everyone | Already exists. New: the counts, your own votes, and which things are yours |

`PUT` and not `POST` for votes, because the request says what your vote **is** and not "one more like". Sending it twice on a bad connection changes nothing.

## Step 1: Votes in the backend

- [x] The two vote routes, in a new package, `pkg/votes`. One SQL statement saves a new vote or changes the old one (`ON CONFLICT ... DO UPDATE`), so two fast taps can't make two votes.
- [x] Refuse votes on your own things, with a clear message.
- [x] `GET /api/posts/{id}` sends the counts, and your own votes if you're logged in. The answer is then different for everyone, so tell Vercel and browsers not to keep it (`Cache-Control: private, no-store`).
- [x] The feed's posts get their counts too.
- [x] Tests on a throwaway database: like, change, take back, vote twice, vote on your own, on something that doesn't exist, and without logging in.

**Done when:** a vote sent twice counts once.

## Step 2: Vote buttons

- [x] A like and a dislike button with their counts, under the title and next to everything people added. Your own vote is filled in.
- [x] Show a tap right away and send it after that. If sending fails, change it back and say so.
- [x] The buttons work with the keyboard, and screen readers say what they are and whether they're on.
- [x] The number of likes on the feed's cards. Voting is only on the dog's page.

**Done when:** you can like Leonard's nickname on your phone, reload, and it's still liked.

## Step 3: Comments

- [x] `POST /api/posts/{id}/contributions`, for comments first. It checks the same way as the "New post" form: the length, no invisible text, the daily limit.
- [x] The exact same comment by the same person on the same dog is saved once. That catches double taps and bad connections.
- [x] A box for comments at the bottom of the dog's page, and the comments under it. The text stays in the box if sending fails.
- [x] Put comments on the page only with `textContent`, never `innerHTML`.

**Done when:** two accounts can comment on the same dog.

## Step 4: Add something to a dog

- [x] The same route for nicknames, breeds, ear tags, tendencies, notes and photos.
- [x] One **Add something** button on the dog's page. It asks what you want to add and shows the right field. That's less crowded than a button at every part of the page.
- [x] Photos use the same tiles as the "New post" form: move that code to its own file, `js/photo-picker.js`, so both pages use it.
- [x] Next to what others added, show their username.
- [x] The card for shared links (`pkg/pages`) only uses what the poster wrote. Otherwise anyone could put their own text or photo on the card of someone else's dog.

**Done when:** a second account can add a photo and a nickname to Leonard, and the title still says Leonard.

## Step 5: Delete your own additions

- [ ] `DELETE /api/contributions/{id}`: only for who added it, and never for the poster's own nickname and location. The votes on it go too; the database does that by itself.
- [ ] Delete a photo's file from R2 as well, after the database is done. The other way around, a failed request would leave a dog with a broken photo.
- [ ] A small **Delete** button that asks once more before deleting.
- [ ] Test adding a photo with the real bucket, and delete it again. Step 4 only tested that with a pretend bucket, because nothing could clean up the test photos yet.

**Done when:** a deleted photo can't be opened anymore, not even with its old link.

## Step 6: Put it online

- [ ] Push to `main`, then vote and comment from your phone.
- [ ] Ask someone else to do the same, because you can't vote on your own dogs.

**Done when:** Leonard has a like that isn't yours.

## Left over from earlier phases

- [ ] **Map:** try it on your phone. Dragging with one finger, opening a dog and going back, and the menu.
- [ ] **Uploads:** check in Cloudflare that `tmp/` empties itself after a day.
- [ ] **Link previews:** share a dog's link in Discord and check the card. Discord remembers old cards for a while; adding `&v=2` to the link makes it look again.
- [ ] **Videos,** up to 30 seconds and 50 MB. They come after Phase 6, because they're a lot of work and the ranking matters more for this course.
  - Check the length and size before uploading, with a clear message.
  - Allow MP4, WebM and MOV. Some iPhone videos don't play in every browser; show a download link when that happens.
  - Say in the form that a video can contain the place where it was recorded. Unlike photos, we can't remove that in the browser.

## Waiting for the group's answers

The design brief asks the group about these. Until there are answers, we use the simplest thing that's easy to change later:

| Question in the brief | For now |
|---|---|
| 1 and 3. Getting around, and the header when logged in | A menu that drops down from three bars, with **Feed**, **Map**, **Ear tags** and **Log in**, or your username and **Log out**. Visitors also get a **Sign up** button in the header. **New post** is a big button on the feed |
| 2. Feed and map together or separate | Separate pages |
| 4. A post without a photo | A plain cream box that says "No photo yet" |
| 5. The font for long text | The device's normal font for notes and comments, Sniglet for everything else |

## Good to know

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

These live in Cloudflare, not in our code, so they're written down here in case the bucket ever has to be made again:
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
- **Location contributions:** when a different `location` contribution becomes the best-scored one, should the post's `lat`, `lng`, `cell` and `area` follow it? Then the pin and title move too. Decide in Phase 6.
- **Vote counts:** to start, count likes and dislikes with a query each time. If pages get slow, keep running totals on `posts` and `contributions` instead.
