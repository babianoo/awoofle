<p align="center">
  <img src="logo/master-files/logo-optimized.svg" width="160">
</p>
<h1 align="center">Awoofle</h1>
<p align="center">For shelterless dogs.</p>

# Group Project for Introduction to Algorithms & Data Structures
**Awoofle is only a group project.** It won't become an actual service, and it's only meant for our class.

> **The project is finished, and the site is offline since December 2026.** Its database, with all accounts and dogs, and all photos and videos are deleted. The rest of this page describes how it worked while it was online. [PLAN.md](PLAN.md#bringing-it-back) says what it takes to run it again.

**Why it could help:** many street dogs in Georgia have no papers, so when one disappears, it's hard to show that it was ever there. Awoofle gives each dog a record that its neighbors keep together: photos, its ear tag, what it's like, and the last day someone saw it.

### Project Idea:
- Website where people publish **statistics**, **location**, **etc**. about **shelterless** dogs. Offering people to take them into their **care**. New problem, might include brawling with the government. I like this one.

# Awoofle: Expanded
Simple **user-driven** website with a couple or few pages.
People can create *posts* or edit existing ones with additional stuff.
Users can submit information such as:
- Nickname
- Dog breed (as much as the user can tell)
- Tendencies
- Rough location
- Photo/Video (uploaded straight from the device)
- Notes
- Comments

Every user must first sign-up to an account using an email/username.
The security doesn't really have to be anything **otherworldy**. This is a *hobby-ish* project, either way.

Every post's title will be nickname + area.

A nickname AND area are required when making a post.

The nickname the original poster picked keeps a "first" badge, so everyone can see it was the original name, even if another nickname becomes more popular.

### Moderation:
Having most edits/posts go through **human moderation** requires a sizeable team of mostly Discord moderators, maybe Redditors too. There are probably algorithms that **score** edits by *popularity* or something and update each post with the most *popular* stuff.

Using this approach means also offloading the "*moderation*" to the users.
The most ***liked*** posts will be the most ***visible*** ones.

### The Algorithms at a Glance:
$n$ is the number of dogs, or of votes, pins or things on a post.

| Algorithm or data structure | What Awoofle uses it for | Time | The simple way |
|---|---|---|---|
| **Wilson score** | Deciding what's best from likes and dislikes | $O(1)$ for each score | % liked, which is wrong with few votes |
| **Heap** | The best 20 dogs | $O(n \log k)$, with $k = 20$ | Sorting all of them: $O(n \log n)$ |
| **Grid + hash map** | Dogs within 300 m | 9 lookups | Measuring the distance to every dog: $O(n)$ |
| **Grid** | Hiding where a dog is exactly | $O(1)$ for each dog | Rounding, which gives areas of different sizes |
| **Grid + hash map** | Pins that would cover each other | $O(n)$ | Comparing every pin with every group: $O(n^2)$ |
| **Union-find** | Two posts about the same dog | $O(1)$ to follow an old link | Following a chain of links: $O(n)$ |
| **Hash map** | What both of those posts have | $O(n)$ | Comparing everything with everything: $O(n^2)$ |

### Ranking: The Wilson Score:
Posts and everything users add to them (nicknames, comments, photos, etc.) can be **liked** or **disliked**, and are sorted by their **Wilson score**.

Why not just sort by the percentage of likes? With few votes it's misleading: 1 like and 0 dislikes is 100%, but that's one person's opinion. The Wilson score asks a more careful question: *"Given these votes, what is the **lowest** share of people we can be 95% sure actually like this?"* With few votes it's cautious; with many votes it trusts the percentage.

```math
\text{score} = \frac{\hat{p} + \dfrac{z^2}{2n} - z\sqrt{\dfrac{\hat{p}(1-\hat{p})}{n} + \dfrac{z^2}{4n^2}}}{1 + \dfrac{z^2}{n}}
```

- $n$ is the total number of votes (likes + dislikes).
- $\hat{p}$ is the share of likes (likes ÷ $n$).
- $z = 1.96$ is the number for "95% sure".
- With no votes ($n = 0$) the score is $0$.

For example, three nicknames suggested for the same dog:

| Nickname | Likes | Dislikes | % liked | Wilson score |
|---|---|---|---|---|
| "Buddy" | 40 | 10 | 80% | **0.67** |
| "Rex" | 3 | 0 | 100% | **0.44** |
| "Max" | 1 | 0 | 100% | **0.21** |

Sorting by % liked would put "Max" (a single vote) first. The Wilson score puts "Buddy" first, because 40 out of 50 is much stronger evidence than 1 out of 1.

Where Awoofle uses it:
- **On a post:** the best-scored nickname, breed, location and notes are shown, and comments, tendencies and photos are sorted by score. Another nickname needs at least 3 likes to replace the first one, so that nobody can rename a dog alone. Everything else people suggested, with its votes, is in a side panel. Comments have their votes on the page.
- **In the feed and the map's list:** posts are sorted by the score of the dog itself under **Best**. A **Newest** tab sorts them by date instead, for recent sightings.

Two problems that the formula doesn't solve:
- **Ties:** 0 likes and 5 dislikes score exactly 0, the same as no votes at all. So with the same score, fewer dislikes come first. After that it's the oldest, or the newest for comments and dogs.
- **Hiding bad things:** something with more dislikes than likes disappears from the page once it's 3 days old, or right away with 3 dislikes. Our first idea was to also hide everything old without any likes. But while only a few people vote, that's almost everything, and good photos would disappear too.

Reddit uses the same formula for its "Best" comment sort. Further reading: [How Not To Sort By Average Rating](https://www.evanmiller.org/how-not-to-sort-by-average-rating.html) by Evan Miller.

### Finding the Best 20: A Heap:
The **Best** tab shows 20 dogs at a time. Sorting all $n$ dogs for that would be a waste, because the order of the ones that aren't shown doesn't matter. Instead, `pkg/rank/top.go` looks at every dog once and only remembers the $k$ best ones so far, in a **heap**: a tree where the worst of them is always at the top. Most dogs are worse than that one, and are done after a single comparison. A better one takes its place and sinks to where it belongs.

The tree is saved in a normal list, without any pointers: the children of item $i$ are items $2i+1$ and $2i+2$. We wrote it ourselves, and a test checks that it gives exactly the same answer as sorting everything.

This takes $O(n \log k)$ time and only $O(k)$ memory, and sorting takes $O(n \log n)$ time. Measured on a PC, finding the best 20:

| Dogs | With the heap | Sorting everything |
|---|---|---|
| 1,000 | 0.03 ms | 0.32 ms |
| 10,000 | 0.18 ms | 3.4 ms |
| 100,000 | 1.5 ms | 38 ms |

Measure it yourself with `go test ./pkg/rank -bench . -run XXX`.

### Map:
Every post has a **rough location**, picked by clicking on a map in the "New post" form. It's required, because the "Is this the same dog?" check needs it to find nearby posts.

The map uses **Leaflet** with **OpenStreetMap**, which is free and needs no API key. (The **Google Maps** JavaScript API was ruled out: it needs a key and a billing account.) The map runs in the visitor's browser, so the free Vercel plan doesn't restrict it.
- Each post is a pin on the map. Clicking a pin opens a small card, and clicking the card opens the post.
- Next to the map is a list of the dogs on the screen, which changes when you move the map. The map gets all dogs once, already with their place under **Best**. Leaving things out of a sorted list keeps it sorted, so moving the map takes $O(n)$ and never has to sort again or ask the server.
- The name in the title ("near Central Park") is what the poster calls the place, or else the nearest bigger street or neighborhood from OpenStreetMap's free lookup service (**Nominatim**). It's looked up once when the location is added and used in the post's title.
- Dogs move around, so anyone can add another place with **Seen somewhere else**. The pin, the title and the search for dogs nearby always use the location with the best score.

### Finding What's Near: Grids and Hash Maps:
Awoofle has to find things that are close together in two places. Both work the same way: divide the space into squares, and use a **hash map** from each square to what's in it. To find what's near a place, look in its own square and the 8 around it. That's always 9 lookups, however many dogs there are.

Looking in the 8 squares around it matters. Two dogs can be right next to each other, but on two sides of a square's edge.

**1. On the ground: "Is this the same dog?"** (`pkg/grid`) The world is divided into squares of about 500 m, and every post is saved with the key of its square, like `9270:37293`. The hash map is a hash index in the database. Rows of squares get shorter towards the poles, because the Earth is round, so each row has its own number of squares.

The 9 squares reach further than the 300 m we want, up to about 1.4 km. So the last step measures the real distance to the few dogs that are left, with the **haversine formula** for distances on a ball. Measured with a Postgres database on a PC, with the dogs spread out over an area as big as Tbilisi:

| Dogs | With the grid | Measuring every dog |
|---|---|---|
| 1,000 | 0.15 ms | 0.46 ms |
| 10,000 | 0.20 ms | 3.4 ms |
| 100,000 | 0.73 ms | 33 ms |

With 100,000 dogs, the grid leaves only about 440 to measure. Both ways always found the same dogs.

What can go wrong with squares on a round Earth:
- **Degrees aren't meters.** In Tbilisi, 0.001 degrees north is 111 m, but 0.001 degrees east is only 83 m.
- **The world has no edge.** In Fiji, two dogs can stand next to each other at longitude 180 and -180. The square after the last one is the first one.
- **The squares can't change later.** Every post is saved with its square's key, so another size would make all saved keys wrong. That's why we could go from 500 m to 300 m easily: only the last step changed.

A test tries 140,000 random places in 7 parts of the world, from Tbilisi to Norway and Fiji. Nothing within 500 m is ever missed.

**2. On the map: pins that are close together** (`js/groups.js`) The map picture is divided into squares of 50 pixels, and dogs within 50 pixels of each other share one round pin with a number. The hash map is a JavaScript `Map`. The dogs are looked at one by one: each one joins the nearest group, or starts a new one.

Each dog only looks at 9 squares, and only a few groups fit in a square, so grouping $n$ dogs takes $O(n)$ time. Comparing every dog with every group takes $O(n^2)$. Measured on a PC, with the dogs spread out over a big map:

| Dogs | With the grid | Comparing everything |
|---|---|---|
| 1,000 | 1.5 ms | 12 ms |
| 10,000 | 17 ms | 960 ms |
| 40,000 | 86 ms | 15,600 ms |

There is a ready-made library for grouping pins (Leaflet.markercluster), but ours is short and shows how it works.

### When a Dog Was Last Seen:
Everyone who sees a dog can tap **I saw this dog today** on its page. Posting a dog counts too, and so does adding a location. If that's 2 weeks ago, the dog goes on the **Not seen lately** list in the feed, with the ones that were gone the longest first (`pkg/posts/seen.go`).

- **Only the day is saved, and not the place.** "Seen near the bakery 5 minutes ago" is exactly what someone who wants to hurt the dog would like to know. Other people don't see who tapped it either.
- **Not seen doesn't mean that something happened.** Maybe the dog moved, or nobody opened its page. The page says so.
- One person counts once a day for each dog, and can see at most 30 dogs a day. Otherwise one person could take every dog off the list.
- A day starts at midnight in Tbilisi. The database's clock is 4 hours behind.

### Making One Post out of Two: Union-Find:
The same dog can still get two posts. Anyone can say so with **Same dog as…**, and once **Same dog** is 3 votes ahead of **Not the same dog**, the newer post is merged into the older one (`pkg/posts/merge.go`).

**The problem:** people may have shared a link to the newer post, and it still has to work. So a merged post leaves a note behind, like a shop that moved: *"We're at post A now."*

Now say it happens twice. Post C moves to B, and later B moves to A. Someone with the link to C reads *"go to B"*, and there *"go to A"*. After many merges, that could be a long walk.

**The solution:** when B moves to A, we also change every note that says B, so that it says A. Now every note leads straight to the right post:

```
Without changing the notes:    C → B → A
With changing the notes:       C → A,  B → A
```

That's all a **union-find** is. It keeps track of which things belong together, here all posts about one dog, and has two operations:

| Name | What it means here | In the code |
|---|---|---|
| **Find** | Which post does this link lead to? Read one note | `follow` |
| **Union** | Two posts are the same dog. Move everything, and change the notes | `merge` |

Changing the notes is called **path compression**. Because of it, find is always one step: $O(1)$. Usually a union-find changes the notes while finding, but we do it while merging, because people open links far more often than posts get merged. The note is the column `merged_into` in the database.

**What happens to everything on the newer post:**
- It moves to the older post, together with its votes.
- What both posts have, like the same breed, stays there once with the votes of both. A **hash map** finds those doubles in $O(n)$ time: put everything from the older post in it, then look up everything from the newer one.
- If someone voted on both, their vote on the older post stays. Votes that would now be on someone's own things are left out, because nobody can vote for themselves.
- Only the older post's nickname keeps the **first** badge.
- One merge can cause another one. If 2 people said that A is the same dog as C, and a third said that B is, then merging B into A makes 3 votes, and C moves too.

A merge can't be undone. That's why it takes 3 votes, and why it happens completely or not at all.

### When Two Things Happen at Once:
Many people can use the site at the same moment, which causes bugs that are hard to find. These are the ones we prevent:
- **Tapping Post twice**, or sending it again on a bad connection. Each form has a random id, and the database accepts every id only once.
- **Voting twice.** One vote per person is a rule in the database itself, so it holds even for two taps at the same moment. The page also sends what your vote *is*, and not "one more like", so sending it twice changes nothing.
- **New dogs while you scroll.** The Newest tab asks for "dogs older than this one" and not for "page 2". Otherwise every new post would push the others down, and you'd see some twice.
- **Commenting during a merge.** A comment could end up on the old post, where nobody would see it. So merging puts a **lock** on both posts: the comment waits a moment, and then goes to the older post.
- **Two merges at the same time.** B could move to A while C is moving to B. Merges wait for each other, so there's only one at a time.
- **Two votes on a dog's locations.** The pin is saved with the post, so that finding dogs nearby doesn't have to count votes. If two people vote at the same moment, the slower one could put the pin back to where it was before the other vote. So only one at a time can move a dog's pin, and it always counts all votes again.
- **A problem in the middle.** Posting and merging each happen in one database **transaction**: all of it is saved, or nothing.

We tested merging on a real Postgres, 12 times: each time with 2 merges and 8 comments and votes at the same moment. Nothing got lost or doubled. Then we took the locks out to see if the test notices, and it failed: two merges waited for each other (a **deadlock**), and Postgres had to stop one of them. The pin got the same test, with 3 votes right after each other, 80 times: always right with the lock, and wrong 8 times without it.

### Safety and Privacy:
Someone determined to do harm will go out of their way to do it. What we call "security" and "safety" here is just extra steps for them: it slows them down, but it won't stop them.

**For the dogs:**
- We only save a rough location, rounded to about 100 m. An exact one could help someone who wants to hurt the dog.
- Other people see even less: only the middle of the dog's square in the grid, which is about 500 m wide. All dogs in a square have the same pin, and the finer location never leaves the server. It's only for "Is this the same dog?". This isn't perfect: someone who asks "which dogs are near here?" from many places could still work it out, and the name of the place can say more than the pin.
- There is nothing on the site for reporting that a dog bit someone. Under the new law that can be a reason to put a dog down, so a made-up report could kill one.
- The [help page](help/index.html) explains what the law changes, what to write down if a dog disappears, and how to take one in.
- Only people who are logged in can see the dogs: the feed, the map and each dog's page. A link to a dog shows nothing about it in Discord or WhatsApp either.
- Phones hide the exact place in every photo. The browser draws each photo again before uploading it, and the drawing doesn't have that. It also makes a photo of 5 MB a few hundred KB.
- Phones do the same in videos, but those are too big to draw again. An MP4 or MOV is made of labelled boxes, with boxes inside boxes, so it's a **tree**. The browser walks through it and fills the boxes that can have the place with zeros (`js/video.js`). They keep their size, so nothing else in the file moves. This doesn't work for WebM, and a camera can hide the place somewhere else, so the form warns about it.
- We never say that an ear tag's color means a dog is friendly. Some travel blogs do, but we found no city, vet or charity that says so. What we do know, with sources, is on the [ear tags page](ear-tags/index.html).

**For the accounts:**
- **bcrypt** is slow on purpose. Logging in takes a fraction of a second, but guessing millions of passwords would take forever. It also mixes in random data (a **salt**), so two people with the same password have different hashes.
- A login with an unknown username takes just as long as one with a wrong password. Otherwise the time would tell a stranger which accounts exist.
- The database only has a hash of each session token. Someone who reads the database still can't log in as anyone.

**Against people who want to cause trouble:**
- What people write is only ever shown as text, so a "nickname" with code in it doesn't run in anyone's browser.
- Other websites can't vote or post for someone who is logged in here.
- An upload link only works for 10 minutes, and only for a file of the type and size it was made for. Photos go to a temporary folder first and are copied when they're posted. Unused ones are deleted after a day, and nobody can swap a photo later.
- Another nickname needs 3 likes for the title, and a merge needs 3 votes. This isn't perfect: someone with three accounts can do both, because we don't check emails yet.
### Database and Storing Information:
The free Vercel plan deletes any files the app saves, so everything is stored in outside services:
- **Neon** (free Postgres) for users, sessions, posts, contributions and votes. It connects through Vercel's storage marketplace.
- **Cloudflare R2** for photos and videos. The browser uploads them straight to R2 with a one-time upload link from the backend, because the free plan can't take big files through the server.

The backend is written in **Go** and runs as Vercel server functions. Sign-up and log in are our own code: passwords are hashed with **bcrypt**, and after logging in a random session token is saved in the database and in a browser cookie. So Awoofle can be a working app with real users, not just a presentation.

Nobody edits a post. Everything on it, like a nickname, a photo or a comment, is a **contribution**: one row in the same table, with who wrote it. So voting, sorting, deleting and merging only had to be written once, and work for all of them.

The pages are plain HTML, CSS and JavaScript without a framework. Only a dog's page is sent by Go, which first checks if you're logged in.

Street names come from Nominatim, which volunteers pay for. It allows one request per second for the whole site, so we ask at most once for each location, save the answer, and never ask while someone is typing.

# Restrictions Imposed By The Required Free Vercel Plan
A free Vercel account works great for some apps and badly for others:
- The server can't keep running in the background or do work on its own.
- No live connections. Chat apps, multiplayer games and anything that pushes updates instantly won't work without paying another service.
- It doesn't keep files. Anything the app saves gets deleted.
- You can't set up the server machine yourself, unlike a VPS.
- Each request has to finish quickly. Long tasks like processing a video will be cut off.
- You can't upload big files through it.
- No commercial use. The free plan is for personal, non-commercial projects. A school project is fine.

None of these restrictions stop the app from working with real users.
Posts, likes and comments only happen when someone makes a request, so nothing has to run in the background or update live.
Data lives in an outside database and file store (see **Database and Storing Information**), not on Vercel's server.

# The Logo: Ours and One by AI
We made the logo from a photo of a Georgian shepherd. Then we asked Claude Opus 5.6, at high effort, to draw the same dog from the photo and a detailed prompt:

| Our logo | Opus 5.6 |
|---|---|
| <img src="logo/master-files/logo-optimized.svg" width="200" alt="Our logo"> | <img src="logo/opus-5.6/logo-opus-5.6.svg" width="200" alt="The logo made by Opus 5.6"> |

We're keeping ours: its ears stand out more, so it's easier to recognize when it's small. Opus drew a better mouth. The whole comparison and the prompt are in [logo/opus-5.6](logo/opus-5.6/README.md).

# Other Ideas
- See [ideas.txt](ideas.txt) for some other rough outlines for the project that were not used.
